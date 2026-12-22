package smitebrain

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// RetryPolicy says when and how often the client sends a failed request
// again. Make one with [NewRetryPolicy] and hand it to [WithRetry]. The zero
// RetryPolicy never retries.
//
// # What is retried
//
//   - An [*APIError] that is rate limiting (HTTP 429) or that the API flagged
//     Retryable, and one without the API's problem body (for example a
//     gateway's HTML page) with status 429, 502, 503 or 504.
//   - A [*TransportError] where no complete answer arrived: the connection
//     could not be made or was dropped, the request timed out, or the body
//     broke off. Every request that is retried is a GET that changes nothing.
//
// Nothing else is: not other API errors, not a [*DecodeError], not a URL that
// cannot be used or a redirect loop, and never after the context is done.
//
// # How long it waits
//
// If the failed response carried a Retry-After header, the client waits
// exactly that long. Otherwise it waits for the backoff, which doubles before
// each later attempt, with no random jitter.
//
// No single wait is longer than the maximum wait. A backoff is shortened to
// it. A longer Retry-After is not waited for at all, because asking sooner
// would only be refused again: the error is returned instead.
//
// After the last attempt the caller gets that attempt's error, as if retry
// were off.
type RetryPolicy struct {
	maxAttempts int
	maxWait     time.Duration
	backoff     time.Duration
}

// NewRetryPolicy makes a policy that sends each request at most maxAttempts
// times: the first attempt plus up to maxAttempts-1 retries. Anything below 2
// means no retries.
//
// The maximum wait starts at 60 seconds and the backoff at 500 milliseconds.
func NewRetryPolicy(maxAttempts int) RetryPolicy {
	return RetryPolicy{
		maxAttempts: maxAttempts,
		maxWait:     60 * time.Second,
		backoff:     500 * time.Millisecond,
	}
}

// WithMaxWait returns a copy of the policy with a different longest wait
// before any one retry. The default is 60 seconds, the length of the API's
// rate-limit window.
func (p RetryPolicy) WithMaxWait(maxWait time.Duration) RetryPolicy {
	p.maxWait = max(maxWait, 0)
	return p
}

// WithBackoff returns a copy of the policy with a different wait before the
// first retry of a failure that came without a Retry-After header. The
// default is 500 milliseconds.
func (p RetryPolicy) WithBackoff(backoff time.Duration) RetryPolicy {
	p.backoff = max(backoff, 0)
	return p
}

// waitAfter says how long to wait before sending again after err, when
// retries have already been made. ok is false if err is not to be retried.
func (p RetryPolicy) waitAfter(err error, retries int) (wait time.Duration, ok bool) {
	if transport, isTransport := errors.AsType[*TransportError](err); isTransport {
		if !transport.retryable {
			return 0, false
		}
	} else if problem, isAPI := errors.AsType[*APIError](err); isAPI {
		if !problem.Retryable && problem.Code != ErrorCodeRateLimited {
			return 0, false
		}
		if problem.RetryAfter != nil {
			return *problem.RetryAfter, *problem.RetryAfter <= p.maxWait
		}
	} else {
		return 0, false
	}
	wait = min(p.backoff, p.maxWait)
	for ; retries > 0 && wait > 0 && wait < p.maxWait; retries-- {
		if wait > p.maxWait/2 {
			return p.maxWait, true
		}
		wait *= 2
	}
	return wait, true
}

// withRetry runs attempt until it succeeds, fails with an error the policy
// does not retry, or has run the policy's maximum number of times.
func withRetry[T any](ctx context.Context, policy RetryPolicy, attempt func() (T, error)) (T, error) {
	for retries := 0; ; retries++ {
		result, err := attempt()
		if err == nil || retries+1 >= policy.maxAttempts {
			return result, err
		}
		wait, ok := policy.waitAfter(err, retries)
		if !ok {
			return result, err
		}
		if stopped := sleep(ctx, wait); stopped != nil {
			return result, &TransportError{
				Err: fmt.Errorf("%w while waiting to retry after: %v", stopped, err),
			}
		}
	}
}

// sleep waits, or returns ctx.Err() as soon as ctx is done.
func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
	return ctx.Err()
}

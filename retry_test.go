package smitebrain_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

// script is a transport that gives one scripted answer after another, and the
// last one from then on. It records when each request arrived.
type script struct {
	answers []func(*http.Request) (*http.Response, error)
	start   time.Time
	at      []time.Duration
	seen    []*http.Request
}

func newScript(answers ...func(*http.Request) (*http.Response, error)) *script {
	return &script{answers: answers, start: time.Now()}
}

func (s *script) RoundTrip(r *http.Request) (*http.Response, error) {
	next := s.answers[min(len(s.seen), len(s.answers)-1)]
	s.at = append(s.at, time.Since(s.start))
	s.seen = append(s.seen, r)
	return next(r)
}

func (s *script) client(options ...smitebrain.Option) *smitebrain.Client {
	return smitebrain.New(append(options, smitebrain.WithHTTPClient(&http.Client{Transport: s}))...)
}

func says(status int, body string, headers ...string) func(*http.Request) (*http.Response, error) {
	return func(*http.Request) (*http.Response, error) { return reply(status, body, headers...), nil }
}

func breaks(err error) func(*http.Request) (*http.Response, error) {
	return func(*http.Request) (*http.Response, error) { return nil, err }
}

// TestRetryTiming checks what is retried and exactly when, on a fake clock.
func TestRetryTiming(t *testing.T) {
	const s, ms = time.Second, time.Millisecond
	ok := says(200, fixture(t, "manifest.json"))
	notFound := says(404, fixture(t, "error.not-found.json"))
	pending := says(503, statsPending)
	three := smitebrain.NewRetryPolicy(3)
	for _, test := range []struct {
		name    string
		policy  *smitebrain.RetryPolicy
		answers []func(*http.Request) (*http.Response, error)
		at      []time.Duration
		status  int // of the final error; 0 for success, -1 for a transport error, -2 for a decode error
	}{
		{"off by default", nil, []func(*http.Request) (*http.Response, error){says(429, rateLimited, "Retry-After", "1"), ok}, []time.Duration{0}, 429},
		{"Retry-After is waited exactly", &three, []func(*http.Request) (*http.Response, error){says(429, rateLimited, "Retry-After", "7"), ok}, []time.Duration{0, 7 * s}, 0},
		{"the last error comes back", &three, []func(*http.Request) (*http.Response, error){says(429, rateLimited, "Retry-After", "2")}, []time.Duration{0, 2 * s, 4 * s}, 429},
		{"flagged retryable", &three, []func(*http.Request) (*http.Response, error){pending, ok}, []time.Duration{0, 500 * ms}, 0},
		{"rate limited but not flagged", &three, []func(*http.Request) (*http.Response, error){says(429, `{"code":"rate_limited"}`), ok}, []time.Duration{0, 500 * ms}, 0},
		{"backoff doubles", new(smitebrain.NewRetryPolicy(5).WithBackoff(s)), []func(*http.Request) (*http.Response, error){pending}, []time.Duration{0, 1 * s, 3 * s, 7 * s, 15 * s}, 503},
		{"backoff is capped", new(smitebrain.NewRetryPolicy(5).WithBackoff(2 * s).WithMaxWait(5 * s)), []func(*http.Request) (*http.Response, error){pending}, []time.Duration{0, 2 * s, 6 * s, 11 * s, 16 * s}, 503},
		{"first backoff is capped", new(smitebrain.NewRetryPolicy(2).WithBackoff(9 * s).WithMaxWait(s)), []func(*http.Request) (*http.Response, error){pending}, []time.Duration{0, 1 * s}, 503},
		{"no backoff", new(smitebrain.NewRetryPolicy(3).WithBackoff(0)), []func(*http.Request) (*http.Response, error){pending}, []time.Duration{0, 0, 0}, 503},
		{"Retry-After over the maximum", new(three.WithMaxWait(5 * s)), []func(*http.Request) (*http.Response, error){says(429, rateLimited, "Retry-After", "6"), ok}, []time.Duration{0}, 429},
		{"Retry-After at the maximum", new(three.WithMaxWait(5 * s)), []func(*http.Request) (*http.Response, error){says(429, rateLimited, "Retry-After", "5"), ok}, []time.Duration{0, 5 * s}, 0},
		{"one attempt", new(smitebrain.NewRetryPolicy(1)), []func(*http.Request) (*http.Response, error){pending, ok}, []time.Duration{0}, 503},
		{"no attempts", new(smitebrain.NewRetryPolicy(0)), []func(*http.Request) (*http.Response, error){pending, ok}, []time.Duration{0}, 503},
		{"not found", &three, []func(*http.Request) (*http.Response, error){notFound, ok}, []time.Duration{0}, 404},
		{"internal, flagged not retryable", &three, []func(*http.Request) (*http.Response, error){says(500, internalError), ok}, []time.Duration{0}, 500},
		{"bare 500", &three, []func(*http.Request) (*http.Response, error){says(500, ""), ok}, []time.Duration{0}, 500},
		{"bare 429, 502, 503, 504", new(smitebrain.NewRetryPolicy(5).WithBackoff(0)), []func(*http.Request) (*http.Response, error){says(429, ""), says(502, "<html>"), says(503, ""), says(504, ""), ok}, []time.Duration{0, 0, 0, 0, 0}, 0},
		{"connection failure", &three, []func(*http.Request) (*http.Response, error){breaks(io.ErrUnexpectedEOF), ok}, []time.Duration{0, 500 * ms}, 0},
		{"a complete but malformed body", &three, []func(*http.Request) (*http.Response, error){says(200, `{"data":`), ok}, []time.Duration{0}, -2},
		{"a complete body of the wrong shape", &three, []func(*http.Request) (*http.Response, error){says(200, `{"data":[],"meta":{"release":"r"}}`), ok}, []time.Duration{0}, -2},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				script := newScript(test.answers...)
				var options []smitebrain.Option
				if test.policy != nil {
					options = append(options, smitebrain.WithRetry(*test.policy))
				}
				_, err := script.client(options...).Manifest().Do(t.Context())
				equal(t, "request times", script.at, test.at)
				equal(t, "outcome", outcome(err), test.status)
			})
		})
	}
}

// outcome sums an error up: 0 for none, the status of an API error, -1 for a
// transport error, -2 for a decode error.
func outcome(err error) int {
	if err == nil {
		return 0
	}
	if problem, ok := errors.AsType[*smitebrain.APIError](err); ok {
		return problem.Status
	}
	if _, ok := errors.AsType[*smitebrain.TransportError](err); ok {
		return -1
	}
	if _, ok := errors.AsType[*smitebrain.DecodeError](err); ok {
		return -2
	}
	return -3
}

func TestConditionalRequestsAreRetriedWithTheirETag(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		script := newScript(says(503, statsPending), says(304, "", "ETag", `"a"`))
		result, err := script.client(smitebrain.WithRetry(smitebrain.NewRetryPolicy(2))).Gods(nil).IfNoneMatch(`"a"`).Do(t.Context())
		if err != nil || result.NotModified == nil {
			t.Fatalf("got %v, %v", result, err)
		}
		equal(t, "requests", len(script.seen), 2)
		for _, r := range script.seen {
			equal(t, "If-None-Match", r.Header.Get("If-None-Match"), `"a"`)
			equal(t, "User-Agent", r.Header.Get("User-Agent"), smitebrain.DefaultUserAgent)
		}
	})
}

// TestInterruptedBodies cuts real responses off in transit: the server
// promises more bytes than it sends, or drops the connection in the middle of
// a chunked body. That is a transport error, whatever the body was going to
// be, and is retried. TestRetryTiming has the counterpart: a complete body
// that makes no sense is a decode error and is not.
func TestInterruptedBodies(t *testing.T) {
	image := fixture(t, "media-icon.synthetic.png")
	manifest := fixture(t, "manifest.json")
	promise := func(w http.ResponseWriter, body string) {
		w.Header().Set("Content-Length", "100000")
		io.WriteString(w, body[:len(body)/2])
	}
	drop := func(w http.ResponseWriter, body string) {
		io.WriteString(w, body[:len(body)/2])
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}
	for name, cut := range map[string]func(http.ResponseWriter, string){"short of its length": promise, "dropped while chunked": drop} {
		for kind, test := range map[string]struct {
			body string
			do   func(*mockAPI, *smitebrain.Client, context.Context) error
		}{
			"JSON": {manifest, func(_ *mockAPI, c *smitebrain.Client, ctx context.Context) error {
				_, err := c.Manifest().Do(ctx)
				return err
			}},
			"catalogue": {fixture(t, "api-catalog.json"), func(_ *mockAPI, c *smitebrain.Client, ctx context.Context) error {
				_, err := c.APICatalog().Do(ctx)
				return err
			}},
			"media": {image, func(api *mockAPI, c *smitebrain.Client, ctx context.Context) error {
				media, err := c.Media(api.URL + "/icon.png").Do(ctx)
				if err == nil && string(media.Bytes) != image {
					t.Error("the retried image is not the whole image")
				}
				return err
			}},
			"conditional media": {image, func(api *mockAPI, c *smitebrain.Client, ctx context.Context) error {
				_, err := c.Media(api.URL + "/icon.png").IfNoneMatch(`"a"`).Do(ctx)
				return err
			}},
		} {
			t.Run(kind+" "+name, func(t *testing.T) {
				var failures atomic.Int32
				serve := func(broken int32) *mockAPI {
					failures.Store(broken)
					return newMockAPI(t, func(w http.ResponseWriter, _ *http.Request) {
						if failures.Add(-1) >= 0 {
							cut(w, test.body)
							return
						}
						io.WriteString(w, test.body)
					})
				}
				retry := smitebrain.WithRetry(smitebrain.NewRetryPolicy(3).WithBackoff(time.Millisecond))

				api := serve(1)
				err := test.do(api, api.client(), t.Context())
				if _, ok := errors.AsType[*smitebrain.TransportError](err); !ok || !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Errorf("without a policy: %T %v, want a TransportError for an unexpected EOF", err, err)
				}
				equal(t, "requests without a policy", len(api.received()), 1)

				api = serve(2)
				if err := test.do(api, api.client(retry), t.Context()); err != nil {
					t.Errorf("with a policy: %v", err)
				}
				equal(t, "requests until it worked", len(api.received()), 3)

				api = serve(9)
				err = test.do(api, api.client(retry), t.Context())
				equal(t, "outcome when it never works", outcome(err), -1)
				equal(t, "requests when it never works", len(api.received()), 3)
			})
		}
	}
}

func TestDroppedAndRefusedConnections(t *testing.T) {
	retry := smitebrain.WithRetry(smitebrain.NewRetryPolicy(3).WithBackoff(time.Millisecond))
	api := newMockAPI(t, func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	equal(t, "outcome", outcome(failure(t, api.client(retry).Manifest())), -1)
	if got := len(api.received()); got != 3 {
		t.Errorf("a dropped connection was tried %d times, want 3", got)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	var dials atomic.Int32
	transport := &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		dials.Add(1)
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}}
	client := smitebrain.New(retry, smitebrain.WithBaseURL("http://"+address), smitebrain.WithHTTPClient(&http.Client{Transport: transport}))
	err = failure(t, client.Manifest())
	equal(t, "outcome", outcome(err), -1)
	if _, ok := errors.AsType[*net.OpError](err); !ok {
		t.Errorf("%v does not unwrap to the network error", err)
	}
	equal(t, "dials", dials.Load(), 3)
}

func TestFailuresThatWouldRepeatAreNotRetried(t *testing.T) {
	retry := smitebrain.WithRetry(smitebrain.NewRetryPolicy(3).WithBackoff(5 * time.Second))
	for _, base := range []string{"not a url", "", "ftp://example.test", "http://", "http://bad host", "/relative", "http://[::1"} {
		client := smitebrain.New(retry, smitebrain.WithBaseURL(base))
		equal(t, "base URL "+base, outcome(failure(t, client.Manifest())), -1)
		equal(t, "media URL "+base, outcome(failure(t, smitebrain.New(retry).Media(base+"/icon.png"))), -1)
	}

	loops := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loops++
		http.Redirect(w, r, "/again", http.StatusFound)
	}))
	defer server.Close()
	client := smitebrain.New(retry, smitebrain.WithBaseURL(server.URL))
	equal(t, "redirect loop", outcome(failure(t, client.Manifest())), -1)
	equal(t, "redirects followed once", loops, 10)
}

func TestTimeouts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hang := func(r *http.Request) (*http.Response, error) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		}
		// The HTTP client's own timeout ends an attempt, and the next one runs.
		script := newScript(hang, says(200, fixture(t, "manifest.json")))
		client := smitebrain.New(smitebrain.WithRetry(smitebrain.NewRetryPolicy(2)),
			smitebrain.WithHTTPClient(&http.Client{Transport: script, Timeout: 3 * time.Second}))
		if _, err := client.Manifest().Do(t.Context()); err != nil {
			t.Error(err)
		}
		equal(t, "request times", script.at, []time.Duration{0, 3500 * time.Millisecond})

		// The context's deadline ends the call.
		script = newScript(hang)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		_, err := script.client(smitebrain.WithRetry(smitebrain.NewRetryPolicy(5))).Manifest().Do(ctx)
		if outcome(err) != -1 || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("an expired deadline gave %v", err)
		}
		equal(t, "requests", len(script.seen), 1)
	})
}

func TestCancellation(t *testing.T) {
	policy := smitebrain.WithRetry(smitebrain.NewRetryPolicy(5))
	check := func(t *testing.T, err error, script *script, requests int) {
		t.Helper()
		if outcome(err) != -1 || !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want a TransportError for a cancelled context", err)
		}
		equal(t, "requests", len(script.seen), requests)
	}
	t.Run("during the wait", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			script := newScript(says(429, rateLimited, "Retry-After", "60"))
			ctx, cancel := context.WithCancel(t.Context())
			time.AfterFunc(10*time.Second, cancel)
			started := time.Now()
			_, err := script.client(policy).Manifest().Do(ctx)
			check(t, err, script, 1)
			equal(t, "returned after", time.Since(started), 10*time.Second)
			if !strings.Contains(err.Error(), "Rate limit reached") {
				t.Errorf("%v does not say what it was waiting for", err)
			}
		})
	})
	t.Run("with no backoff", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		script := newScript(func(*http.Request) (*http.Response, error) { cancel(); return reply(503, ""), nil })
		_, err := script.client(smitebrain.WithRetry(smitebrain.NewRetryPolicy(5).WithBackoff(0))).Manifest().Do(ctx)
		check(t, err, script, 1)
	})
	t.Run("during a request, with a cause", func(t *testing.T) {
		cause := errors.New("the user went away")
		ctx, cancel := context.WithCancelCause(t.Context())
		script := newScript(func(r *http.Request) (*http.Response, error) {
			cancel(cause)
			return nil, context.Cause(r.Context())
		})
		_, err := script.client(policy).Manifest().Do(ctx)
		check(t, err, script, 1)
		if !errors.Is(err, cause) {
			t.Errorf("%v lost the cause", err)
		}
	})
	for name, status := range map[string]int{"success": 200, "error": 503} {
		t.Run("while reading a body of "+name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			script := newScript(func(r *http.Request) (*http.Response, error) {
				resp := reply(status, "")
				resp.Body.(*trackedBody).Reader = readFunc(func([]byte) (int, error) { cancel(); return 0, r.Context().Err() })
				return resp, nil
			})
			_, err := script.client(policy).Manifest().Do(ctx)
			check(t, err, script, 1)
		})
	}
	t.Run("before the request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		api := newMockAPI(t, answer(200, fixture(t, "manifest.json")))
		_, err := api.client(policy).Manifest().Do(ctx)
		check(t, err, newScript(), 0)
		equal(t, "requests", len(api.received()), 0)
	})
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

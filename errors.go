package smitebrain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// TransportError says that no complete answer arrived: the request could not
// be sent, or the response could not be read.
type TransportError struct {
	// Err is what went wrong, usually a *url.Error from net/http.
	Err error

	retryable bool
}

// newTransportError reports a failure to send a request or read its response.
// retryable says whether the same request could succeed later.
func newTransportError(ctx context.Context, err error, retryable bool) *TransportError {
	if done := ctx.Err(); done != nil {
		retryable = false
		// net/http reports the context's cause, which need not wrap Err.
		if !errors.Is(err, done) {
			err = fmt.Errorf("%w: %w", done, err)
		}
	}
	return &TransportError{Err: err, retryable: retryable && !errors.Is(err, context.Canceled)}
}

// Error describes the failure.
func (e *TransportError) Error() string {
	return "smitebrain: request to the SmiteBrain API failed: " + e.Err.Error()
}

// Unwrap returns the underlying error, so that errors.Is finds
// context.Canceled and context.DeadlineExceeded.
func (e *TransportError) Unwrap() error { return e.Err }

// DecodeError says that a success response arrived but was not the JSON this
// package expects.
type DecodeError struct {
	// Err says what is wrong and where in the document.
	Err error
}

// Error describes the failure.
func (e *DecodeError) Error() string {
	return "smitebrain: could not decode the SmiteBrain API response: " + e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *DecodeError) Unwrap() error { return e.Err }

// APIError is a non-success answer from the API. Branch on Code and show
// Detail, which says what went wrong and what to try next.
//
// A non-success response without the API's problem body, for example an HTML
// page from a gateway in front of it, is reported too. Status and RetryAfter
// are then set from the response, Title is the standard name of the status,
// ProblemType is nil and Code is empty, except that a 429 is always
// [ErrorCodeRateLimited]. Retryable is then true for 429, 502, 503 and 504
// only.
type APIError struct {
	// Code says which problem this is. Branch on this.
	Code ErrorCode
	// Title is a short title for the problem, such as "Invalid parameter".
	Title string
	// Status is the HTTP status of the response, such as 400.
	Status int
	// Detail says what went wrong and what to try next, in a sentence or two.
	Detail string
	// Retryable says whether waiting and sending the same request again can
	// help.
	Retryable bool
	// InvalidParams lists the request parameters the API rejected, if the
	// problem was with parameters. A stats-pending error can name window
	// here, with the windows that are ready in Allowed.
	InvalidParams []InvalidParam
	// Suggestions lists catalogue records with names close to one that
	// matched nothing.
	Suggestions []Suggestion
	// ProblemType is the URI identifying the kind of problem, which links to
	// its documentation, or nil if the response had no problem body.
	ProblemType *string
	// RetryAfter is how long the API asked the caller to wait before trying
	// again. It is nil if the Retry-After header was absent or was not a
	// whole number of seconds (the HTTP-date form is not read).
	RetryAfter *time.Duration
}

// Error describes the problem in the API's own words.
func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "smitebrain: the SmiteBrain API answered with an error: %s (HTTP %d", e.Title, e.Status)
	if e.Code != "" {
		b.WriteString(", " + string(e.Code))
	}
	b.WriteString(")")
	if e.Detail != "" {
		b.WriteString(": " + e.Detail)
	}
	return b.String()
}

// problem is the API's application/problem+json body. Code is what marks a
// body as one; the HTTP status is read from the response, not from here.
type problem struct {
	Code          ErrorCode      `json:"code"`
	Title         string         `json:"title" api:"optional"`
	Detail        string         `json:"detail" api:"optional"`
	Retryable     bool           `json:"retryable" api:"optional"`
	InvalidParams []InvalidParam `json:"invalidParams" api:"optional"`
	Suggestions   []Suggestion   `json:"suggestions" api:"optional"`
	Type          *string        `json:"type"`
}

// readAPIError turns a non-success response into an [*APIError].
func readAPIError(ctx context.Context, resp *http.Response) error {
	status := resp.StatusCode
	retryAfter := wholeSeconds(strings.TrimSpace(resp.Header.Get("Retry-After")))
	body, err := readBody(ctx, resp)
	if ctx.Err() != nil && err != nil {
		return err
	}
	var p problem
	if err == nil {
		err = decodeJSON(body, &p)
	}
	if err == nil {
		return &APIError{
			Code:          p.Code,
			Title:         p.Title,
			Status:        status,
			Detail:        p.Detail,
			Retryable:     p.Retryable,
			InvalidParams: p.InvalidParams,
			Suggestions:   p.Suggestions,
			ProblemType:   p.Type,
			RetryAfter:    retryAfter,
		}
	}
	// A body that cannot be read or is not the API's problem shape still
	// leaves the status.
	e := &APIError{Title: http.StatusText(status), Status: status, RetryAfter: retryAfter}
	if e.Title == "" {
		e.Title = "HTTP error"
	}
	switch status {
	case http.StatusTooManyRequests:
		e.Code = ErrorCodeRateLimited
		e.Retryable = true
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		e.Retryable = true
	}
	return e
}

// ErrorCode is the stable code the API gives each kind of problem. A code
// this version does not know is kept as the API sent it. It is empty when the
// response had no problem body.
type ErrorCode string

// The error codes the API documents.
const (
	// ErrorCodeMissingParameter (400): a required parameter was not sent.
	ErrorCodeMissingParameter ErrorCode = "missing_parameter"
	// ErrorCodeInvalidParameter (400): a parameter had a value the API does
	// not accept, or was sent more than once. A malformed release ID is
	// reported this way too.
	ErrorCodeInvalidParameter ErrorCode = "invalid_parameter"
	// ErrorCodeUnknownParameter (400): the route does not take a parameter
	// that was sent.
	ErrorCodeUnknownParameter ErrorCode = "unknown_parameter"
	// ErrorCodeNotFound (404): no matching route, record, document or image.
	ErrorCodeNotFound ErrorCode = "not_found"
	// ErrorCodeUnknownRelease (404): the pinned release ID is newer than the
	// current release. Read the manifest for the current one.
	ErrorCodeUnknownRelease ErrorCode = "unknown_release"
	// ErrorCodeMethodNotAllowed (405): the route exists but does not accept
	// the HTTP method.
	ErrorCodeMethodNotAllowed ErrorCode = "method_not_allowed"
	// ErrorCodeReleaseExpired (410): the pinned release is no longer served.
	// Read the manifest for the current one.
	ErrorCodeReleaseExpired ErrorCode = "release_expired"
	// ErrorCodeRateLimited (429): too many requests. Wait for
	// [APIError.RetryAfter] before trying again.
	ErrorCodeRateLimited ErrorCode = "rate_limited"
	// ErrorCodeInternal (500): the API could not complete the request.
	ErrorCodeInternal ErrorCode = "internal"
	// ErrorCodeStatsPending (503): the stats window has not been published
	// yet. Choose another window or wait and try again.
	ErrorCodeStatsPending ErrorCode = "stats_pending"
	// ErrorCodeBuildsPending (503): recent builds have not been published yet.
	ErrorCodeBuildsPending ErrorCode = "builds_pending"
)

// InvalidParam is one request parameter the API rejected.
type InvalidParam struct {
	// Name is the parameter's name in the query string, such as "minGames".
	Name string `json:"name"`
	// Reason says why the parameter was rejected.
	Reason InvalidParamReason `json:"reason"`
	// Allowed lists the values the parameter accepts, when they are a closed
	// list, and is nil otherwise.
	Allowed []string `json:"allowed" api:"nullable"`
	// Expected is the format or range the value must have, such as
	// "a whole number from 1 to 500".
	Expected *string `json:"expected"`
	// Accepted lists the parameter names the route does accept, when the
	// parameter is unknown, and is nil otherwise. An empty list that is not
	// nil means the route takes no query parameters.
	Accepted []string `json:"accepted" api:"nullable"`
}

// InvalidParamReason is why the API rejected a request parameter. A reason
// this version does not know is kept as the API sent it.
type InvalidParamReason string

// The reasons the API documents.
const (
	// InvalidParamReasonMissing: a required parameter was not sent.
	InvalidParamReasonMissing InvalidParamReason = "missing"
	// InvalidParamReasonInvalid: the value is not one the API accepts.
	InvalidParamReasonInvalid InvalidParamReason = "invalid"
	// InvalidParamReasonUnknown: the route does not take this parameter.
	InvalidParamReasonUnknown InvalidParamReason = "unknown"
	// InvalidParamReasonRepeated: the parameter was sent more than once.
	InvalidParamReasonRepeated InvalidParamReason = "repeated"
)

// Suggestion is a catalogue record the API suggests for a name that matched
// nothing.
type Suggestion struct {
	// ID is the record's ID, such as "god_18", "item_2" or "aspect_7".
	ID string `json:"id"`
	// Slug is the record's current URL slug, such as "achilles".
	Slug string `json:"slug"`
	// Name is the record's display name.
	Name string `json:"name"`
	// Type says what kind of record it is. It is sent only when the name was
	// ambiguous, as are the fields below.
	Type *RecordType `json:"type"`
	// Tier is the record's shop tier, if it has one.
	Tier *int `json:"tier"`
	// Summary is short catalogue text for the record.
	Summary *string `json:"summary"`
	// God is the ID of the god an aspect belongs to.
	God *string `json:"god"`
}

// RecordType is a kind of catalogue record. Suggestions, search matches and
// name index rows carry one, and [SearchOptions] filters by it. A kind this
// version does not know is kept as the API sent it.
type RecordType string

// The kinds of catalogue record.
const (
	// RecordTypeGod is a god.
	RecordTypeGod RecordType = "god"
	// RecordTypeItem is an ordinary shop item, and none of the kinds below.
	RecordTypeItem RecordType = "item"
	// RecordTypeStarter is a starter item.
	RecordTypeStarter RecordType = "starter"
	// RecordTypeRelic is a relic.
	RecordTypeRelic RecordType = "relic"
	// RecordTypeCurio is a curio.
	RecordTypeCurio RecordType = "curio"
	// RecordTypeConsumable is a consumable.
	RecordTypeConsumable RecordType = "consumable"
	// RecordTypeGodItem is an item that belongs to one god.
	RecordTypeGodItem RecordType = "god-item"
	// RecordTypeAspect is a god's aspect.
	RecordTypeAspect RecordType = "aspect"
)

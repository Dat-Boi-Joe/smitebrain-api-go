package smitebrain

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Request is a request that has not been sent yet. Every endpoint method on
// [Client], apart from [Client.Feedback], returns one. R is what a success
// gives: usually a [Response].
//
// A Request does not change, so it can be sent more than once and from
// several goroutines.
type Request[R any] struct {
	client *Client
	url    string
	err    error
	read   func(context.Context, *http.Response) (*R, error)
}

// Do sends the request and returns its result.
//
// The error is an [*APIError], a [*TransportError] or a [*DecodeError], or an
// [*ArgumentError] when an argument cannot be sent. Cancelling ctx ends the
// request, including any wait before a retry, and errors.Is then finds
// ctx.Err() in the error.
func (r *Request[R]) Do(ctx context.Context) (*R, error) {
	return attempt(ctx, r, nil, r.readResult)
}

// IfNoneMatch makes the request conditional on the data having changed since
// etag was received.
//
// Pass the ETag of a result you kept, verbatim (quotes included), with the
// same endpoint and parameters it came from: it identifies one exact
// response. The original request is left as it is.
func (r *Request[R]) IfNoneMatch(etag string) *ConditionalRequest[R] {
	return &ConditionalRequest[R]{request: r, etag: etag}
}

func (r *Request[R]) readResult(ctx context.Context, resp *http.Response) (*R, error) {
	if !isSuccess(resp) {
		return nil, readAPIError(ctx, resp)
	}
	return r.read(ctx, resp)
}

// ConditionalRequest is a [Request] that carries a prior ETag. Make one with
// [Request.IfNoneMatch].
type ConditionalRequest[R any] struct {
	request *Request[R]
	etag    string
}

// Do sends the request and returns either fresh data or a not-modified
// outcome. It fails like [Request.Do]; not modified is not an error.
func (r *ConditionalRequest[R]) Do(ctx context.Context) (*Revalidated[R], error) {
	if !isHeaderText(r.etag) {
		return nil, &ArgumentError{Name: "etag", Value: r.etag, Reason: "a header cannot carry it"}
	}
	header := http.Header{"If-None-Match": {r.etag}}
	return attempt(ctx, r.request, header, func(ctx context.Context, resp *http.Response) (*Revalidated[R], error) {
		if resp.StatusCode == http.StatusNotModified {
			return &Revalidated[R]{NotModified: &NotModified{newMetadata(resp.Header)}}, nil
		}
		fresh, err := r.request.readResult(ctx, resp)
		if err != nil {
			return nil, err
		}
		return &Revalidated[R]{Fresh: fresh}, nil
	})
}

// attempt sends a request as often as the client's retry policy allows.
func attempt[R, T any](ctx context.Context, r *Request[R], header http.Header, read func(context.Context, *http.Response) (*T, error)) (*T, error) {
	if r.err != nil {
		return nil, r.err
	}
	return withRetry(ctx, r.client.retry, func() (*T, error) {
		resp, err := r.client.send(ctx, http.MethodGet, r.url, header, nil)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		return read(ctx, resp)
	})
}

// envelope is what wraps every success body of a data endpoint.
type envelope[D, M any] struct {
	Data D `json:"data"`
	Meta M `json:"meta"`
}

// releaseMeta is the part of meta every data endpoint sends.
type releaseMeta struct {
	Release string `json:"release"`
}

func (m releaseMeta) release() string { return m.Release }

// newRequest makes the request for a data endpoint whose result is built from
// its data and the parts of meta that M names.
func newRequest[D any, M interface{ release() string }, T any](c *Client, path string, q query, build func(D, M) T) *Request[Response[T]] {
	return &Request[Response[T]]{
		client: c,
		url:    c.baseURL + path + q.encode(),
		err:    q.err,
		read: func(ctx context.Context, resp *http.Response) (*Response[T], error) {
			body, err := readBody(ctx, resp)
			if err != nil {
				return nil, err
			}
			var e envelope[D, M]
			if err := decodeJSON(body, &e); err != nil {
				return nil, &DecodeError{Err: err}
			}
			return &Response[T]{
				Data:     build(e.Data, e.Meta),
				Release:  e.Meta.release(),
				Metadata: newMetadata(resp.Header),
			}, nil
		},
	}
}

// newDataRequest makes the request for an endpoint whose result is its data
// alone.
func newDataRequest[T any](c *Client, path string, q query) *Request[Response[T]] {
	return newRequest(c, path, q, func(data T, _ releaseMeta) T { return data })
}

// query collects query parameters in the order they are added, and the first
// problem with one.
type query struct {
	pairs []string
	err   error
}

func (q *query) encode() string {
	if len(q.pairs) == 0 {
		return ""
	}
	return "?" + strings.Join(q.pairs, "&")
}

func (q *query) add(name, value string) {
	q.pairs = append(q.pairs, name+"="+url.QueryEscape(value))
}

func (q *query) fail(name, value, reason string) {
	if q.err == nil {
		q.err = &ArgumentError{Name: name, Value: value, Reason: reason}
	}
}

// text adds an optional parameter, leaving it out when it is empty.
func (q *query) text(name, value string) {
	if value != "" {
		q.add(name, value)
	}
}

// number adds an optional whole number, leaving it out when it is nil.
func (q *query) number(name string, value *int) {
	switch {
	case value == nil:
	case *value < 0:
		q.fail(name, strconv.Itoa(*value), "it is negative")
	default:
		q.add(name, strconv.Itoa(*value))
	}
}

// flag adds an optional boolean, leaving it out when it is nil.
func (q *query) flag(name string, value *bool) {
	if value != nil {
		q.add(name, strconv.FormatBool(*value))
	}
}

// rank adds the required rank floor.
func (q *query) rank(rank Rank) {
	if rank == "" {
		q.fail("rank", "", "it is required")
		return
	}
	choice(q, "rank", rank, ranks)
}

// choice adds an optional parameter that accepts a closed list of values.
func choice[E ~string](q *query, name string, value E, allowed []E) {
	if value == "" {
		return
	}
	if !slices.Contains(allowed, value) {
		q.fail(name, string(value), "the API does not accept it")
		return
	}
	q.add(name, string(value))
}

// ArgumentError says that an argument cannot be sent, so no request was made.
// It is reported when the request is sent, not when it is built.
//
// Only arguments with a closed list of values and negative numbers are
// checked here. The API checks the rest and answers with an [*APIError].
type ArgumentError struct {
	// Name is the name of the parameter, as the API spells it.
	Name string
	// Value is the value that was given.
	Value string
	// Reason says what is wrong with it.
	Reason string
	// Err is the underlying error, or nil.
	Err error
}

// Error describes the argument and what is wrong with it.
func (e *ArgumentError) Error() string {
	return "smitebrain: cannot send " + e.Name + " " + strconv.Quote(e.Value) + ": " + e.Reason
}

// Unwrap returns the underlying error, if there is one.
func (e *ArgumentError) Unwrap() error { return e.Err }

// pathSegment encodes an identifier as one path segment: everything outside
// the unreserved characters is percent-encoded, so a name with a space, a
// slash or a question mark stays one segment.
func pathSegment(identifier string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := range len(identifier) {
		c := identifier[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9',
			c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

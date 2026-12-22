package smitebrain

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// Version is the version of this package.
	Version = "0.1.0"

	// DefaultBaseURL is the production API, used unless [WithBaseURL]
	// overrides it.
	DefaultBaseURL = "https://api.smitebrain.com"

	// DefaultUserAgent is the User-Agent sent with every request: this
	// package's name, version and repository, so that the API operators can
	// identify the client. [WithUserAgentSuffix] appends an application's own
	// name.
	DefaultUserAgent = "smitebrain-api-go/" + Version + " (+https://github.com/Dat-Boi-Joe/smitebrain-api-go)"
)

// Client is a client for the SmiteBrain API. Make one with [New].
//
// A Client does not change after it is made, so it is safe for concurrent
// use. Share one rather than making one per request, so that connections are
// reused.
type Client struct {
	http      *http.Client
	baseURL   string
	userAgent string
	retry     RetryPolicy
}

// Option configures a [Client]. Pass options to [New].
type Option func(*Client)

// New makes a client for the production API, changed by any options given.
// No credentials are needed.
func New(options ...Option) *Client {
	c := &Client{
		http:      &http.Client{},
		baseURL:   DefaultBaseURL,
		userAgent: DefaultUserAgent,
	}
	for _, option := range options {
		option(c)
	}
	return c
}

// WithBaseURL sends requests to a different server, such as a local mock in
// tests. Trailing slashes are ignored. A URL that cannot be used is reported
// by the first request, as a [*TransportError].
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient sends requests through your own HTTP client, to control
// timeouts, proxies, TLS and so on. Without it, or with nil, a client with no
// timeout is used, and the context passed to each call bounds it.
//
// Everything set on the supplied client applies, except that this package
// always sets its own User-Agent header. To identify your application, use
// [WithUserAgentSuffix].
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.http = client
		}
	}
}

// WithUserAgentSuffix appends your application's name to the User-Agent,
// usually as name/version, so that it can be told apart from other users of
// this package. Surrounding spaces are trimmed and characters that are not
// printable ASCII are dropped. A suffix that is then empty adds nothing.
func WithUserAgentSuffix(suffix string) Option {
	return func(c *Client) {
		suffix := strings.Map(func(r rune) rune {
			if r < ' ' || r > '~' {
				return -1
			}
			return r
		}, suffix)
		c.userAgent = DefaultUserAgent
		if suffix = strings.TrimSpace(suffix); suffix != "" {
			c.userAgent += " " + suffix
		}
	}
}

// WithRetry switches on automatic retry: a request that fails in a way that
// can clear by itself is sent again, as [RetryPolicy] describes. Without it
// the client never retries.
//
// It applies to every request except [Client.Feedback], which is never
// retried, so that a report cannot be filed twice.
//
// Every attempt counts toward the API's limits: 120 requests per minute per
// IP address, and 30 per minute shared across the bulk endpoints
// ([Client.Gods], [Client.Items], [Client.BulkGodDetails] and
// [Client.BulkRecentBuilds]).
func WithRetry(policy RetryPolicy) Option {
	return func(c *Client) { c.retry = policy }
}

// send sends one HTTP request and returns the response, whatever its status.
// The caller closes the body.
func (c *Client) send(ctx context.Context, method, target string, header http.Header, body io.Reader) (*http.Response, error) {
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, &TransportError{Err: err}
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, &TransportError{Err: &url.Error{Op: method, URL: target, Err: errors.New("not an absolute http or https URL")}}
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, &TransportError{Err: err}
	}
	for name, values := range header {
		req.Header[name] = values
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		// Do returns a response along with an error only when it stopped
		// following redirects, which would happen again. net/http has closed
		// its body.
		return nil, newTransportError(ctx, err, resp == nil)
	}
	return resp, nil
}

// readBody reads a whole response body.
func readBody(ctx context.Context, resp *http.Response) ([]byte, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, newTransportError(ctx, err, true)
	}
	return body, nil
}

func isSuccess(resp *http.Response) bool {
	return resp.StatusCode >= 200 && resp.StatusCode <= 299
}

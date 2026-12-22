package smitebrain

import (
	"context"
	"net/http"
)

// HomeOptions holds the optional settings for [Client.Home].
type HomeOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// Home fetches the API home: the API's name and stability level, where to
// start reading, and links to its documentation and endpoints.
//
// The manifest is the better place to learn the current release.
func (c *Client) Home(options *HomeOptions) *Request[Response[APIHome]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	return newDataRequest[APIHome](c, "/", q)
}

// APIHome says what the API is and where its documentation lives.
type APIHome struct {
	// Name is the API's name.
	Name string `json:"name"`
	// Stability is the API's stability level, "beta" at the time of writing.
	Stability string `json:"stability"`
	// Start says where an agent should start reading.
	Start string `json:"start"`
	// Links says where the API's documentation and endpoints live.
	Links HomeLinks `json:"links"`
}

// HomeLinks holds the links the API home names.
type HomeLinks struct {
	// Manifest is the current release and the available scopes.
	Manifest string `json:"manifest"`
	// Docs is the HTML API reference.
	Docs string `json:"docs"`
	// QuickStart is the Markdown quick start.
	QuickStart string `json:"quickStart"`
	// OpenAPI is the OpenAPI JSON document.
	OpenAPI string `json:"openapi"`
	// LLMs is the plain-text guide for agents.
	LLMs string `json:"llms"`
	// MCP is the MCP Streamable HTTP endpoint.
	MCP string `json:"mcp"`
	// Skill is the agent guide with REST and MCP examples.
	Skill string `json:"skill"`
}

// APICatalog fetches the API catalogue ([RFC 9727]): links to the API's
// description and documentation. It is not tied to a data release, so it
// cannot be pinned and the result names no release.
//
// [RFC 9727]: https://www.rfc-editor.org/info/rfc9727
func (c *Client) APICatalog() *Request[APICatalogResponse] {
	return &Request[APICatalogResponse]{
		client: c,
		url:    c.baseURL + "/.well-known/api-catalog",
		read: func(ctx context.Context, resp *http.Response) (*APICatalogResponse, error) {
			body, err := readBody(ctx, resp)
			if err != nil {
				return nil, err
			}
			result := &APICatalogResponse{Metadata: newMetadata(resp.Header)}
			if err := decodeJSON(body, &result.Data); err != nil {
				return nil, &DecodeError{Err: err}
			}
			return result, nil
		},
	}
}

// APICatalogResponse is a fetched [APICatalog] with what a caller needs to
// cache and revalidate it. Unlike a [Response] it names no release.
type APICatalogResponse struct {
	// Data is the catalogue.
	Data APICatalog `json:"data"`
	Metadata
}

// APICatalog holds links to the API's description and documentation, grouped
// by API.
type APICatalog struct {
	// Linkset has one entry per API the catalogue lists.
	Linkset []APICatalogEntry `json:"linkset"`
}

// APICatalogEntry is one API in an [APICatalog] and its links.
type APICatalogEntry struct {
	// Anchor is the API's base URL.
	Anchor string `json:"anchor"`
	// ServiceDesc lists machine-readable descriptions of the API, such as its
	// OpenAPI document.
	ServiceDesc []APICatalogLink `json:"service-desc" api:"optional"`
	// ServiceDoc lists human-readable documentation.
	ServiceDoc []APICatalogLink `json:"service-doc" api:"optional"`
	// DescribedBy lists other documents that describe the API, such as a
	// plain-text guide.
	DescribedBy []APICatalogLink `json:"describedby" api:"optional"`
}

// APICatalogLink is a link in an [APICatalogEntry].
type APICatalogLink struct {
	// Href is the document's URL.
	Href string `json:"href"`
	// Type is the document's media type, such as "text/plain", if the API gave
	// one.
	Type *string `json:"type"`
}

// orDefault reads an options pointer, where nil means no options.
func orDefault[T any](options *T) T {
	if options == nil {
		var none T
		return none
	}
	return *options
}

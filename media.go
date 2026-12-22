package smitebrain

import (
	"context"
	"net/http"
)

// Media is a downloaded image: the raw bytes plus what a caller needs to use,
// cache and revalidate them. Unlike a [Response] it names no release.
type Media struct {
	// Bytes is the image, as the server sent it.
	Bytes []byte
	// ContentType is the Content-Type header, verbatim, such as "image/png",
	// or empty if the server sent none.
	ContentType string
	Metadata
}

// Media downloads an image by its URL, such as [God].Icon.
//
// Pass a URL exactly as an API response gave it. It is requested as it is:
// the base URL is not involved, and the API asks clients not to construct
// image paths. The URL must be absolute; anything else fails with a
// [*TransportError] when the request is sent. No host is refused, so do not
// pass a URL from a source you do not trust.
//
// The API lets images be cached for a day, so keep what you download.
func (c *Client) Media(url string) *Request[Media] {
	return &Request[Media]{
		client: c,
		url:    url,
		read: func(ctx context.Context, resp *http.Response) (*Media, error) {
			body, err := readBody(ctx, resp)
			if err != nil {
				return nil, err
			}
			return &Media{
				Bytes:       body,
				ContentType: headerText(resp.Header, "Content-Type"),
				Metadata:    newMetadata(resp.Header),
			}, nil
		},
	}
}

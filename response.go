package smitebrain

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Response is a successful API response: the typed data plus what a caller
// needs to cache and revalidate it.
//
// This package caches nothing itself. A Response can be stored with
// encoding/json and read back.
type Response[T any] struct {
	// Data is the typed response data.
	Data T `json:"data"`
	// Release is the ID of the data release the response was computed from,
	// such as "r1797556484-e85ff0bde96f4bb4". It changes when the data does.
	Release string `json:"release"`
	Metadata
}

// Metadata is what the API's response headers say about caching and limits.
// It is embedded in every result, so its fields read as the result's own.
type Metadata struct {
	// ETag is the ETag header, verbatim (quotes included), or empty if the
	// server sent none. Pass it to [Request.IfNoneMatch] to revalidate later.
	ETag string `json:"etag,omitempty"`
	// CacheLifetime is how long the result may be reused without asking the
	// API again, from the Cache-Control header.
	//
	// Zero means revalidate on every use (the server sent no-cache or
	// no-store, as it does for the manifest). Nil means the server gave no
	// lifetime.
	CacheLifetime *time.Duration `json:"cacheLifetime,omitempty"`
	// RateLimitPolicy is the RateLimit-Policy header, verbatim (for example
	// "120;w=60"), or empty if the server sent none. It names the request
	// limits that applied to the call. This package does not throttle itself
	// by it.
	RateLimitPolicy string `json:"rateLimitPolicy,omitempty"`
}

// Revalidated is the outcome of a conditional request, one made with
// [Request.IfNoneMatch]. Exactly one of its fields is set.
type Revalidated[R any] struct {
	// Fresh is the current result, with the ETag to send next time. It is set
	// when the data changed or the ETag did not match.
	Fresh *R `json:"fresh,omitempty"`
	// NotModified is set when the data the ETag came with is still current.
	NotModified *NotModified `json:"notModified,omitempty"`
}

// NotModified is what the API says when a conditional request finds nothing
// new (HTTP status 304): no data, only the headers.
//
// Keep using the data you hold. The API repeats the ETag and Cache-Control
// headers, so the cache lifetime starts again.
type NotModified struct {
	Metadata
}

func newMetadata(header http.Header) Metadata {
	return Metadata{
		ETag:            headerText(header, "Etag"),
		CacheLifetime:   cacheLifetime(header),
		RateLimitPolicy: headerText(header, "Ratelimit-Policy"),
	}
}

// headerText returns a header's value, or "" if it is absent or holds
// anything but visible ASCII.
func headerText(header http.Header, name string) string {
	if value := header.Get(name); isHeaderText(value) {
		return value
	}
	return ""
}

func isHeaderText(value string) bool {
	return !strings.ContainsFunc(value, func(r rune) bool {
		return (r < ' ' && r != '\t') || r > '~'
	})
}

// cacheLifetime is the freshness lifetime a Cache-Control header grants a
// private cache.
func cacheLifetime(header http.Header) *time.Duration {
	var maxAge *time.Duration
	for _, value := range header.Values("Cache-Control") {
		for directive := range strings.SplitSeq(value, ",") {
			name, argument, _ := strings.Cut(directive, "=")
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "no-cache", "no-store":
				return new(time.Duration(0))
			case "max-age":
				if age := wholeSeconds(strings.Trim(strings.TrimSpace(argument), `"`)); age != nil {
					maxAge = age
				}
			}
		}
	}
	return maxAge
}

// wholeSeconds reads a whole number of seconds, or returns nil if text is not
// one. A number too large for a Duration gives the longest one.
func wholeSeconds(text string) *time.Duration {
	seconds, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return nil
	}
	if seconds > math.MaxInt64/uint64(time.Second) {
		return new(time.Duration(math.MaxInt64))
	}
	return new(time.Duration(seconds) * time.Second)
}

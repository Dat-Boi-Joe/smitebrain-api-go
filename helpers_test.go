package smitebrain_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

const release = "r1797556484-e85ff0bde96f4bb4"

func fixture(t testing.TB, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// recordedHeaders returns the headers recorded with a fixture.
func recordedHeaders(t testing.TB, name string) map[string]string {
	t.Helper()
	var all map[string]map[string]string
	if err := json.Unmarshal([]byte(fixture(t, "headers.json")), &all); err != nil {
		t.Fatal(err)
	}
	return all[strings.Replace(name, ".trimmed.json", ".json", 1)]
}

// received is a request a mock API got.
type received struct {
	Method string
	// Path is the path as it was sent, still percent-encoded.
	Path   string
	Query  string
	Header http.Header
	Body   string
}

// mockAPI is a local server that records what it is sent.
type mockAPI struct {
	*httptest.Server
	mu       sync.Mutex
	requests []received
}

func newMockAPI(t testing.TB, handler http.HandlerFunc) *mockAPI {
	t.Helper()
	api := &mockAPI{}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		api.mu.Lock()
		api.requests = append(api.requests, received{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), string(body)})
		api.mu.Unlock()
		handler(w, r)
	}))
	t.Cleanup(api.Close)
	return api
}

func (api *mockAPI) client(options ...smitebrain.Option) *smitebrain.Client {
	return smitebrain.New(append([]smitebrain.Option{smitebrain.WithBaseURL(api.URL)}, options...)...)
}

func (api *mockAPI) received() []received {
	api.mu.Lock()
	defer api.mu.Unlock()
	return append([]received(nil), api.requests...)
}

// only returns the single request the API got.
func (api *mockAPI) only(t testing.TB) received {
	t.Helper()
	all := api.received()
	if len(all) != 1 {
		t.Fatalf("the API got %d requests, want 1", len(all))
	}
	return all[0]
}

// answer replies with a status, a body and headers given as name, value pairs.
func answer(status int, body string, headers ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

// roundTrip is an in-memory transport.
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// trackedBody is a response body that knows whether it was closed.
type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error { b.closed = true; return nil }

func reply(status int, body string, headers ...string) *http.Response {
	resp := &http.Response{StatusCode: status, Header: http.Header{}, Body: &trackedBody{Reader: strings.NewReader(body)}}
	for i := 0; i < len(headers); i += 2 {
		resp.Header.Set(headers[i], headers[i+1])
	}
	return resp
}

func equal[T any](t testing.TB, what string, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %s, want %s", what, show(got), show(want))
	}
}

func show(v any) string {
	if text, err := json.Marshal(v); err == nil {
		return string(text)
	}
	return "?"
}

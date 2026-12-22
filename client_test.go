package smitebrain_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

func TestUserAgent(t *testing.T) {
	const plain = "smitebrain-api-go/0.1.0 (+https://github.com/Dat-Boi-Joe/smitebrain-api-go)"
	equal(t, "default", smitebrain.DefaultUserAgent, plain)
	for suffix, want := range map[string]string{
		"":                    plain,
		"  ":                  plain,
		"\r\n":                plain,
		" my-app/2.1 ":        plain + " my-app/2.1",
		"my\r\n-app/é2.1 (x)": plain + " my-app/2.1 (x)",
	} {
		api := newMockAPI(t, answer(200, fixture(t, "manifest.json")))
		if _, err := api.client(smitebrain.WithUserAgentSuffix(suffix)).Manifest().Do(t.Context()); err != nil {
			t.Fatal(err)
		}
		equal(t, "User-Agent", api.only(t).Header.Values("User-Agent"), []string{want})
	}
}

func TestClientOptions(t *testing.T) {
	api := newMockAPI(t, answer(200, fixture(t, "manifest.json")))
	used := 0
	custom := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		used++
		return http.DefaultTransport.RoundTrip(r)
	})}
	client := smitebrain.New(smitebrain.WithHTTPClient(custom), smitebrain.WithBaseURL(api.URL+"//"))
	if _, err := client.Manifest().Do(t.Context()); err != nil {
		t.Fatal(err)
	}
	equal(t, "uses of the supplied client", used, 1)
	equal(t, "path", api.only(t).Path, "/v1")

	if _, err := api.client(smitebrain.WithHTTPClient(nil)).Manifest().Do(t.Context()); err != nil {
		t.Errorf("a nil HTTP client: %v", err)
	}

	var host string
	client = smitebrain.New(smitebrain.WithHTTPClient(&http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		host = r.URL.String()
		return reply(200, fixture(t, "manifest.json")), nil
	})}))
	client.Manifest().Do(t.Context())
	equal(t, "default URL", host, "https://api.smitebrain.com/v1")
}

func TestConcurrentUse(t *testing.T) {
	api := newMockAPI(t, answer(200, fixture(t, "stats-god.god_18.rank-master.json")))
	client := api.client(smitebrain.WithRetry(smitebrain.NewRetryPolicy(2)))
	shared := client.GodStatsDetail("god_18", smitebrain.RankMaster, nil)
	var group sync.WaitGroup
	for range 16 {
		group.Go(func() {
			if result, err := shared.Do(t.Context()); err != nil || result.Data.God.Games != 89 {
				t.Errorf("got %v, %v", result, err)
			}
			if _, err := shared.IfNoneMatch(`"x"`).Do(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	equal(t, "requests", len(api.received()), 32)
}

// TestResponsesCanBeStored writes a result as JSON and reads it back, as a
// caller that keeps a cache on disk would.
func TestResponsesCanBeStored(t *testing.T) {
	api := newMockAPI(t, answer(200, fixture(t, "god.god_18.json"), "ETag", `"a"`, "Cache-Control", "max-age=300", "RateLimit-Policy", "120;w=60"))
	response, err := api.client().God("god_18", nil).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	stored, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var restored smitebrain.Response[smitebrain.God]
	if err := json.Unmarshal(stored, &restored); err != nil {
		t.Fatal(err)
	}
	equal(t, "restored", &restored, response)
	equal(t, "lifetime", restored.CacheLifetime, new(5*time.Minute))
}

func TestFeedback(t *testing.T) {
	accepted := answer(200, fixture(t, "feedback-receipt.synthetic.json"), "RateLimit-Policy", "120;w=60")
	minimal := smitebrain.FeedbackReport{Summary: "Thor's icon is wrong", Category: smitebrain.FeedbackCategoryWrongData}

	t.Run("minimal", func(t *testing.T) {
		api := newMockAPI(t, accepted)
		receipt, err := api.client().Feedback(t.Context(), minimal)
		if err != nil {
			t.Fatal(err)
		}
		equal(t, "receipt", *receipt, smitebrain.FeedbackReceipt{Accepted: true, RateLimitPolicy: "120;w=60"})
		sent := api.only(t)
		equal(t, "request", []string{sent.Method, sent.Path, sent.Query}, []string{"POST", "/v1/feedback", ""})
		equal(t, "content type", sent.Header.Get("Content-Type"), "application/json")
		equal(t, "user agent", sent.Header.Get("User-Agent"), smitebrain.DefaultUserAgent)
		equal(t, "body", sent.Body, `{"summary":"Thor's icon is wrong","category":"wrong_data"}`)
	})
	t.Run("every field and category", func(t *testing.T) {
		for _, category := range []string{"wrong_data", "missing_data", "error", "confusing_docs", "feature_request", "other"} {
			api := newMockAPI(t, accepted)
			_, err := api.client().Feedback(t.Context(), smitebrain.FeedbackReport{
				Summary: "s", Category: smitebrain.FeedbackCategory(category), Tool: "t", Route: "/v1/gods", Details: "d",
			})
			if err != nil {
				t.Fatal(err)
			}
			equal(t, "body", api.only(t).Body, `{"summary":"s","category":"`+category+`","tool":"t","route":"/v1/gods","details":"d"}`)
		}
	})
	t.Run("limits", func(t *testing.T) {
		api := newMockAPI(t, accepted)
		// é is two bytes: the limits count characters.
		long := func(n int) string { return strings.Repeat("é", n) }
		at := smitebrain.FeedbackReport{Summary: long(1000), Category: smitebrain.FeedbackCategoryOther, Tool: long(100), Route: long(100), Details: long(2000)}
		if _, err := api.client().Feedback(t.Context(), at); err != nil {
			t.Errorf("a report at the limits: %v", err)
		}
		equal(t, "requests", len(api.received()), 1)
		for _, test := range []struct {
			change func(*smitebrain.FeedbackReport)
			want   smitebrain.FeedbackError
		}{
			{func(r *smitebrain.FeedbackReport) { r.Summary = "" }, smitebrain.FeedbackError{Field: smitebrain.FeedbackFieldSummary, Max: 1000}},
			{func(r *smitebrain.FeedbackReport) { r.Summary += "x" }, smitebrain.FeedbackError{Field: smitebrain.FeedbackFieldSummary, Length: 1001, Max: 1000}},
			{func(r *smitebrain.FeedbackReport) { r.Tool += "x" }, smitebrain.FeedbackError{Field: smitebrain.FeedbackFieldTool, Length: 101, Max: 100}},
			{func(r *smitebrain.FeedbackReport) { r.Route += "x" }, smitebrain.FeedbackError{Field: smitebrain.FeedbackFieldRoute, Length: 101, Max: 100}},
			{func(r *smitebrain.FeedbackReport) { r.Details += "x" }, smitebrain.FeedbackError{Field: smitebrain.FeedbackFieldDetails, Length: 2001, Max: 2000}},
		} {
			report := at
			test.change(&report)
			_, err := api.client().Feedback(t.Context(), report)
			broken, ok := errors.AsType[*smitebrain.FeedbackError](err)
			if !ok {
				t.Fatalf("got %v, want a FeedbackError", err)
			}
			equal(t, "error", *broken, test.want)
		}
		for _, category := range []smitebrain.FeedbackCategory{"", "praise"} {
			_, err := api.client().Feedback(t.Context(), smitebrain.FeedbackReport{Summary: "s", Category: category})
			if _, ok := errors.AsType[*smitebrain.ArgumentError](err); !ok {
				t.Errorf("category %q gave %v", category, err)
			}
		}
		equal(t, "requests after the refused ones", len(api.received()), 1)
	})
	t.Run("never retried", func(t *testing.T) {
		policy := smitebrain.WithRetry(smitebrain.NewRetryPolicy(5).WithBackoff(0))
		for name, test := range map[string]struct {
			handler http.HandlerFunc
			outcome int
		}{
			"rate limited": {answer(429, rateLimited, "Retry-After", "0"), 429},
			"unavailable":  {answer(503, ""), 503},
			"dropped":      {func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, -1},
			"cut short":    {answer(200, `{"acc`, "Content-Length", "500"), -1},
			"malformed":    {answer(200, `{}`), -2},
			"rejected":     {answer(400, fixture(t, "error.invalid-parameter.json")), 400},
		} {
			api := newMockAPI(t, test.handler)
			_, err := api.client(policy).Feedback(t.Context(), minimal)
			equal(t, name+" outcome", outcome(err), test.outcome)
			equal(t, name+" requests", len(api.received()), 1)
		}
	})
}

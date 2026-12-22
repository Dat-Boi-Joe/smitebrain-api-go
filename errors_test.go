package smitebrain_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

// Hand-written bodies: the examples from the API's OpenAPI document and errors
// page, for errors that cannot be provoked on demand.
const (
	rateLimited      = `{"title":"Rate limit reached","status":429,"code":"rate_limited","detail":"Too many requests. Retry in 60 seconds.","retryable":true,"type":"https://api.smitebrain.com/docs/errors.md#rate-limited"}`
	statsPending     = `{"title":"Stats are not ready","status":503,"code":"stats_pending","detail":"Next patch stats aren't ready. Stats are recomputed every day. Try window=previous-patch.","invalidParams":[{"name":"window","reason":"invalid","allowed":["previous-patch","7d","14d","30d"]}],"retryable":true,"type":"https://api.smitebrain.com/docs/errors.md#stats-pending"}`
	buildsPending    = `{"title":"Recent builds are not ready","status":503,"code":"builds_pending","detail":"Recent builds haven't been published yet.","retryable":true,"type":"https://api.smitebrain.com/docs/errors.md#builds-pending"}`
	internalError    = `{"title":"Internal error","status":500,"code":"internal","detail":"The API couldn't read the publication.","retryable":false,"type":"https://api.smitebrain.com/docs/errors.md#internal"}`
	methodNotAllowed = `{"title":"Method not allowed","status":405,"code":"method_not_allowed","detail":"Use GET, HEAD, OPTIONS.","retryable":false,"type":"https://api.smitebrain.com/docs/errors.md#method-not-allowed"}`
)

// answered returns the API error a manifest request gives for an answer.
func answered(t *testing.T, status int, body string, headers ...string) *smitebrain.APIError {
	t.Helper()
	api := newMockAPI(t, answer(status, body, headers...))
	_, err := api.client().Manifest().Do(t.Context())
	problem, ok := errors.AsType[*smitebrain.APIError](err)
	if !ok {
		t.Fatalf("status %d gave %T %v, want an APIError", status, err, err)
	}
	return problem
}

func TestErrorCodes(t *testing.T) {
	for _, test := range []struct {
		status    int
		body      string
		code      smitebrain.ErrorCode
		title     string
		retryable bool
	}{
		{400, fixture(t, "error.missing-parameter.json"), smitebrain.ErrorCodeMissingParameter, "Missing parameter", false},
		{400, fixture(t, "error.matchups-400.json"), smitebrain.ErrorCodeMissingParameter, "Missing parameter", false},
		{400, fixture(t, "error.invalid-parameter.json"), smitebrain.ErrorCodeInvalidParameter, "Invalid parameter", false},
		{400, fixture(t, "error.unknown-parameter.json"), smitebrain.ErrorCodeUnknownParameter, "Unknown parameter", false},
		{404, fixture(t, "error.not-found.json"), smitebrain.ErrorCodeNotFound, "Not found", false},
		{404, fixture(t, "error.unknown-release.json"), smitebrain.ErrorCodeUnknownRelease, "Unknown release", false},
		{405, methodNotAllowed, smitebrain.ErrorCodeMethodNotAllowed, "Method not allowed", false},
		{410, fixture(t, "error.release-expired.json"), smitebrain.ErrorCodeReleaseExpired, "Release expired", false},
		{429, rateLimited, smitebrain.ErrorCodeRateLimited, "Rate limit reached", true},
		{500, internalError, smitebrain.ErrorCodeInternal, "Internal error", false},
		{503, statsPending, smitebrain.ErrorCodeStatsPending, "Stats are not ready", true},
		{503, buildsPending, smitebrain.ErrorCodeBuildsPending, "Recent builds are not ready", true},
	} {
		t.Run(string(test.code), func(t *testing.T) {
			problem := answered(t, test.status, test.body, "Content-Type", "application/problem+json; charset=utf-8")
			equal(t, "code", problem.Code, test.code)
			equal(t, "title", problem.Title, test.title)
			equal(t, "status", problem.Status, test.status)
			equal(t, "retryable", problem.Retryable, test.retryable)
			if problem.Detail == "" || problem.ProblemType == nil {
				t.Errorf("the detail or type is missing: %+v", problem)
			}
			equal(t, "retry after", problem.RetryAfter, nil)
		})
	}
}

func TestErrorDetails(t *testing.T) {
	t.Run("allowed values", func(t *testing.T) {
		problem := answered(t, 400, fixture(t, "error.invalid-parameter.json"))
		equal(t, "params", problem.InvalidParams, []smitebrain.InvalidParam{{
			Name: "rank", Reason: smitebrain.InvalidParamReasonInvalid, Allowed: []string{"obsidian", "master", "demigod"},
		}})
		equal(t, "type", *problem.ProblemType, "https://api.smitebrain.com/docs/errors.md#invalid-parameter")
		equal(t, "message", problem.Error(), "smitebrain: the SmiteBrain API answered with an error: Invalid parameter (HTTP 400, invalid_parameter): "+problem.Detail)
	})
	t.Run("accepted names", func(t *testing.T) {
		problem := answered(t, 400, fixture(t, "error.unknown-parameter.json"))
		equal(t, "params", problem.InvalidParams, []smitebrain.InvalidParam{{
			Name: "bogus", Reason: smitebrain.InvalidParamReasonUnknown,
			Accepted: []string{"rank", "role", "window", "release", "sort", "minGames", "limit"},
		}})
	})
	t.Run("an empty accepted list is not a missing one", func(t *testing.T) {
		// Hand-written.
		problem := answered(t, 400, `{"code":"unknown_parameter","invalidParams":[{"name":"x","reason":"unknown","accepted":[]}]}`)
		if got := problem.InvalidParams[0]; got.Accepted == nil || got.Allowed != nil {
			t.Errorf("accepted = %#v, allowed = %#v", got.Accepted, got.Allowed)
		}
	})
	t.Run("expected format and an unknown reason", func(t *testing.T) {
		// Hand-written, following the documented schema.
		problem := answered(t, 400, `{"title":"Invalid parameter","code":"invalid_parameter","detail":"x","invalidParams":[{"name":"minGames","reason":"repeated","expected":"a whole number from 0 to 100000"},{"name":"limit","reason":"deprecated"}]}`)
		equal(t, "expected", problem.InvalidParams[0].Expected, new("a whole number from 0 to 100000"))
		equal(t, "reason", problem.InvalidParams[0].Reason, smitebrain.InvalidParamReasonRepeated)
		equal(t, "unknown reason", problem.InvalidParams[1].Reason, "deprecated")
	})
	t.Run("suggestions", func(t *testing.T) {
		problem := answered(t, 404, fixture(t, "error.not-found-suggestions.json"))
		equal(t, "suggestions", problem.Suggestions, []smitebrain.Suggestion{{ID: "god_18", Slug: "achilles", Name: "Achilles"}})
	})
	t.Run("ambiguous suggestions", func(t *testing.T) {
		// Hand-written, following the documented schema.
		problem := answered(t, 404, `{"title":"Not found","status":404,"code":"not_found","detail":"No item matches \"blood\".","suggestions":[{"id":"item_2","slug":"bloodforge","name":"Bloodforge","type":"item","tier":3,"summary":"Lifesteal and power."},{"id":"aspect_7","slug":"aspect-of-blood","name":"Aspect of Blood","type":"aspect","tier":null,"summary":null,"god":"god_18"},{"id":"item_9","slug":"blood-rune","name":"Blood Rune","type":"rune"}],"retryable":false}`)
		equal(t, "suggestions", problem.Suggestions, []smitebrain.Suggestion{
			{ID: "item_2", Slug: "bloodforge", Name: "Bloodforge", Type: new(smitebrain.RecordTypeItem), Tier: new(3), Summary: new("Lifesteal and power.")},
			{ID: "aspect_7", Slug: "aspect-of-blood", Name: "Aspect of Blood", Type: new(smitebrain.RecordTypeAspect), God: new("god_18")},
			{ID: "item_9", Slug: "blood-rune", Name: "Blood Rune", Type: new(smitebrain.RecordType("rune"))},
		})
	})
	t.Run("an unknown code is kept", func(t *testing.T) {
		// Hand-written: documented for the API's MCP interface only.
		problem := answered(t, 400, `{"title":"Ambiguous name","status":400,"code":"ambiguous_name","detail":"3 other names match.","retryable":false,"somethingNew":{"a":1}}`)
		equal(t, "code", problem.Code, "ambiguous_name")
	})
	t.Run("the HTTP status wins", func(t *testing.T) {
		equal(t, "status", answered(t, 502, internalError).Status, 502)
	})
}

func TestErrorsWithoutAProblemBody(t *testing.T) {
	for _, test := range []struct {
		status    int
		body      string
		code      smitebrain.ErrorCode
		title     string
		retryable bool
	}{
		{403, `{"error":"forbidden","status":"nope"}`, "", "Forbidden", false},
		{400, `{"code":null}`, "", "Bad Request", false},
		{400, `{"code":"invalid_parameter","detail":null}`, "", "Bad Request", false},
		{429, "", smitebrain.ErrorCodeRateLimited, "Too Many Requests", true},
		{500, "<html>oops</html>", "", "Internal Server Error", false},
		{502, "<html>bad gateway</html>", "", "Bad Gateway", true},
		{503, "", "", "Service Unavailable", true},
		{504, "[]", "", "Gateway Timeout", true},
		{599, "", "", "HTTP error", false},
		{304, "", "", "Not Modified", false}, // nothing was conditional
	} {
		problem := answered(t, test.status, test.body)
		equal(t, "error", *problem, smitebrain.APIError{Status: test.status, Code: test.code, Title: test.title, Retryable: test.retryable})
	}
	equal(t, "message", answered(t, 502, "").Error(), "smitebrain: the SmiteBrain API answered with an error: Bad Gateway (HTTP 502)")

	t.Run("cut short", func(t *testing.T) {
		// The status is known, so it is still the API's error.
		problem := answered(t, 404, `{"code":"not_f`, "Content-Length", "500")
		equal(t, "status", problem.Status, 404)
		equal(t, "code", problem.Code, "")
	})
}

func TestRetryAfter(t *testing.T) {
	for value, want := range map[string]*time.Duration{
		"60": new(time.Minute), " 7 ": new(7 * time.Second), "0": new(time.Duration(0)),
		"-1": nil, "1.5": nil, "soon": nil, "Wed, 21 Oct 2026 07:28:00 GMT": nil, "": nil,
	} {
		equal(t, "Retry-After "+value, answered(t, 429, rateLimited, "Retry-After", value).RetryAfter, want)
	}
	if got := answered(t, 503, "", "Retry-After", "18446744073709551615").RetryAfter; got == nil || *got < 1000*time.Hour {
		t.Errorf("a huge Retry-After became %v", got)
	}
}

func TestConditionalErrors(t *testing.T) {
	api := newMockAPI(t, answer(410, fixture(t, "error.release-expired.json")))
	outcome, err := api.client().Gods(nil).IfNoneMatch(`"x"`).Do(t.Context())
	problem, ok := errors.AsType[*smitebrain.APIError](err)
	if !ok || problem.Code != smitebrain.ErrorCodeReleaseExpired || outcome != nil {
		t.Errorf("got %v, %v", outcome, err)
	}
}

// patchesFrom decodes a body as the answer to a patches request.
func patchesFrom(t *testing.T, body string) (*smitebrain.Response[[]smitebrain.Patch], error) {
	t.Helper()
	return newMockAPI(t, answer(200, body)).client().Patches(nil).Do(t.Context())
}

func TestDecodeErrors(t *testing.T) {
	const row = `{"id":"ob50","name":"Open Beta 50","startsAt":"x","endsAt":null,"statsWindow":true,"recentBuilds":true}`
	wrap := func(data string) string { return `{"data":` + data + `,"meta":{"release":"r1"}}` }
	if _, err := patchesFrom(t, wrap("["+row+"]")); err != nil {
		t.Fatalf("the unchanged body failed: %v", err)
	}
	for name, test := range map[string]struct{ body, says string }{
		"empty body":           {"", "EOF"},
		"HTML":                 {"<html>maintenance</html>", "invalid character"},
		"not UTF-8":            {wrap("[\"\xff\"]"), "UTF-8"},
		"text after the value": {wrap("[]") + "{}", "more text"},
		"complete but cut off": {wrap("[" + row)[:60], "EOF"},
		"null":                 {"null", "null"},
		"wrong shape":          {`{"data":{"unexpected":true},"meta":{"release":"r1"}}`, "data: found an object where an array"},
		"null data":            {wrap("null"), "data: null"},
		"no data":              {`{"meta":{"release":"r1"}}`, "data: the field is missing"},
		"no meta":              {`{"data":[]}`, "meta: the field is missing"},
		"no release":           {`{"data":[],"meta":{}}`, "meta.release: the field is missing"},
		"missing field":        {wrap("[" + row + "," + strings.Replace(row, `"name":"Open Beta 50",`, "", 1) + "]"), "data[1].name: the field is missing"},
		"field in other case":  {wrap("[" + strings.Replace(row, `"name"`, `"Name"`, 1) + "]"), "data[0].name: the field is missing"},
		"null for a value":     {wrap("[" + strings.Replace(row, `"Open Beta 50"`, "null", 1) + "]"), "data[0].name: null"},
		"wrong type":           {wrap("[" + strings.Replace(row, `"Open Beta 50"`, "50", 1) + "]"), "data[0].name: found a number where text"},
		"repeated field":       {wrap("[" + strings.Replace(row, "{", `{"id":"a",`, 1) + "]"), "data[0].id: the field is repeated"},
	} {
		t.Run(name, func(t *testing.T) {
			response, err := patchesFrom(t, test.body)
			decode, ok := errors.AsType[*smitebrain.DecodeError](err)
			if !ok || response != nil {
				t.Fatalf("got %v, %v, want a DecodeError", response, err)
			}
			if !strings.Contains(decode.Error(), test.says) || decode.Unwrap() == nil {
				t.Errorf("the error is %q, want it to say %q", decode, test.says)
			}
		})
	}
}

func TestDecodeNumbers(t *testing.T) {
	do := func(order string) error {
		body := `{"data":[{"id":"a","name":"a","tier":"a","order":` + order + `,"minSr":0}],"meta":{"release":"r1"}}`
		return failure(t, newMockAPI(t, answer(200, body)).client().Ranks(nil))
	}
	if err := do("3"); err != nil {
		t.Error(err)
	}
	for _, number := range []string{"-1", "1.5", "1e3", "99999999999999999999", `"3"`, "true", "[]"} {
		if _, ok := errors.AsType[*smitebrain.DecodeError](do(number)); !ok {
			t.Errorf("%s was accepted as a position", number)
		}
	}
	for points, ok := range map[string]bool{"[1,2.5]": true, "[1]": false, "[1,2,3]": false, "[]": false, "{}": false, `["1",2]`: false} {
		body := `{"data":{"id":"a","name":"a","slug":"a","status":"active","baseStats":[{"stat":"health","points":[` + points + `]}]},"meta":{"release":"r1"}}`
		err := failure(t, newMockAPI(t, answer(200, body)).client().God("a", nil))
		if (err == nil) != ok {
			t.Errorf("the point %s gave %v", points, err)
		}
	}
}

// Hand-written bodies: what a later version of the API might send.
func TestForwardCompatibility(t *testing.T) {
	serve := func(body string) *smitebrain.Client { return newMockAPI(t, answer(200, body)).client() }

	god, err := serve(`{"new":[1,{"a":null}],"data":{"id":"god_1","name":"Ymir","slug":"ymir","status":"hidden","range":"reach","resource":"focus",
		"new":{"deep":[{}]},"abilities":[{"slot":0,"kind":"stance","name":"x","new":1}],"baseStats":[{"stat":"luck"}]},"meta":{"release":"r1","new":1}}`).God("x", nil).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "status", god.Data.Status, "hidden")
	equal(t, "range", *god.Data.Range, "reach")
	equal(t, "resource", *god.Data.Resource, "focus")
	equal(t, "ability", god.Data.Abilities[0].Kind, "stance")
	equal(t, "stat", god.Data.BaseStats[0].Stat, "luck")
	equal(t, "absent title", god.Data.Title, nil)

	search, err := serve(`{"data":[{"id":"x","slug":"x","name":"x","type":"rune","matchedOn":"sound"}],"meta":{"release":"r1","notes":[{"code":"new_code","message":"m"}]}}`).Search("x", nil).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "record type", search.Data.Matches[0].Type, "rune")
	equal(t, "matched on", search.Data.Matches[0].MatchedOn, "sound")
	equal(t, "note", search.Data.Notes[0].Code, "new_code")
	equal(t, "absent count", search.Data.Count, nil)

	builds, err := serve(`{"data":{"god":"god_1","builds":[{"playedOn":"2026-12-17","role":"roamer","result":"draw","aspectKnown":false,"equipment":[{"slot":"belt"}]}]},
		"meta":{"release":"r1","scope":{"rank":{"id":"deity","minSr":6000},"window":{"id":"90d","startsAt":"a","endsAt":"b"}}}}`).GodRecentBuilds("x", smitebrain.RankMaster, nil).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	build := builds.Data.Builds[0]
	equal(t, "role", build.Role, "roamer")
	equal(t, "result", build.Result, "draw")
	equal(t, "slot", build.Equipment[0].Slot, "belt")
	equal(t, "rank", builds.Data.Scope.Rank.ID, "deity")

	// The OpenAPI document allows null for the samples of a window.
	manifest, err := serve(strings.Replace(fixture(t, "manifest.json"), `"30d":{"obsidian":{"matches":57878,"games":321868},"master":{"matches":29336,"games":150131},"demigod":{"matches":16193,"games":64886}}`, `"30d":null`, 1)).Manifest().Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	samples, listed := manifest.Data.Scopes.Samples[smitebrain.WindowDays30]
	equal(t, "null samples", samples, nil)
	equal(t, "window listed", listed, true)
}

func TestArgumentErrors(t *testing.T) {
	const master = smitebrain.RankMaster
	api := newMockAPI(t, answer(500, ""))
	c := api.client()
	one := opponents(t, "thor")
	for _, test := range []struct {
		name, value string
		err         error
	}{
		{"rank", "", failure(t, c.GodStats("", nil))},
		{"rank", "bronze", failure(t, c.GodStatsDetail("thor", "bronze", nil))},
		{"sort", "kills", failure(t, c.GodStats(master, &smitebrain.GodStatsOptions{Sort: "kills"}))},
		{"minGames", "-1", failure(t, c.GodStats(master, &smitebrain.GodStatsOptions{MinGames: new(-1)}))},
		{"limit", "-5", failure(t, c.RankTrends(&smitebrain.RankTrendsOptions{Limit: new(-5)}))},
		{"sr", "-1", failure(t, c.Ranks(&smitebrain.RanksOptions{SR: new(-1)}))},
		{"type", "rune", failure(t, c.Search("x", &smitebrain.SearchOptions{Types: []smitebrain.RecordType{"god", "rune"}}))},
		{"type", "", failure(t, c.Search("x", &smitebrain.SearchOptions{Types: []smitebrain.RecordType{""}}))},
		{"slot", "belt", failure(t, c.ItemStats(master, &smitebrain.ItemStatsOptions{Slot: "belt"}))},
		{"result", "draw", failure(t, c.GodRecentBuilds("thor", master, &smitebrain.GodRecentBuildsOptions{Result: "draw"}))},
		{"order", "x", failure(t, c.GodMatchups("thor", master, &smitebrain.GodMatchupsOptions{Order: "x"}))},
		{"order", "x", failure(t, c.AspectStats(master, &smitebrain.AspectStatsOptions{Order: "x"}))},
		{"order", "x", failure(t, c.PatchTrends(master, &smitebrain.PatchTrendsOptions{Order: "x"}))},
		{"role", "", failure(t, c.CounterPicks(master, "", one, nil))},
		{"opponent", "", failure(t, c.CounterPicks(master, smitebrain.RoleMid, smitebrain.Opponents{}, nil))},
	} {
		problem, ok := errors.AsType[*smitebrain.ArgumentError](test.err)
		if !ok {
			t.Errorf("%s %q gave %v, want an ArgumentError", test.name, test.value, test.err)
			continue
		}
		equal(t, "argument", []string{problem.Name, problem.Value}, []string{test.name, test.value})
	}
	_, err := c.Manifest().IfNoneMatch("a\nb").Do(t.Context())
	if _, ok := errors.AsType[*smitebrain.ArgumentError](err); !ok {
		t.Errorf("an ETag with a line break gave %v", err)
	}
	equal(t, "requests sent", len(api.received()), 0)
}

func TestOpponents(t *testing.T) {
	for _, test := range []struct {
		gods []string
		want error
	}{
		{nil, smitebrain.ErrNoOpponents},
		{[]string{"a", "b", "c", "d", "e", "f"}, smitebrain.ErrTooManyOpponents},
		{[]string{"a", " "}, smitebrain.ErrInvalidOpponent},
		{[]string{"a,b"}, smitebrain.ErrInvalidOpponent},
		{[]string{"a", "b", "c", "d", "e"}, nil},
	} {
		got, err := smitebrain.NewOpponents(test.gods...)
		if !errors.Is(err, test.want) {
			t.Errorf("%q gave %v, want %v", test.gods, err, test.want)
		}
		if test.want == nil {
			equal(t, "gods", got.Gods(), test.gods)
		}
	}
	_, err := smitebrain.New().CounterPicks(smitebrain.RankMaster, smitebrain.RoleMid, smitebrain.Opponents{}, nil).Do(t.Context())
	if !errors.Is(err, smitebrain.ErrNoOpponents) {
		t.Errorf("no opponents gave %v", err)
	}
}

func TestCacheLifetime(t *testing.T) {
	for value, want := range map[string]*time.Duration{
		"":                               nil,
		"public":                         nil,
		"public, max-age=300":            new(300 * time.Second),
		`Max-Age="60"`:                   new(time.Minute),
		"max-age=soon":                   nil,
		"no-cache":                       new(time.Duration(0)),
		"max-age=300, No-Store":          new(time.Duration(0)),
		"public, max-age=300, immutable": new(300 * time.Second),
	} {
		api := newMockAPI(t, answer(200, fixture(t, "manifest.json"), "Cache-Control", value))
		response, err := api.client().Manifest().Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		equal(t, "lifetime for "+value, response.CacheLifetime, want)
		equal(t, "absent ETag", response.ETag, "")
	}
}

func TestBodiesAreClosed(t *testing.T) {
	for name, respond := range map[string]func() *http.Response{
		"success":      func() *http.Response { return reply(200, fixture(t, "manifest.json")) },
		"decode error": func() *http.Response { return reply(200, "{}") },
		"API error":    func() *http.Response { return reply(404, fixture(t, "error.not-found.json")) },
		"not modified": func() *http.Response { return reply(304, "") },
		"broken body": func() *http.Response {
			resp := reply(200, "")
			resp.Body.(*trackedBody).Reader = io.MultiReader(strings.NewReader("{"), brokenReader{})
			return resp
		},
	} {
		resp := respond()
		client := smitebrain.New(smitebrain.WithHTTPClient(&http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) { return resp, nil })}))
		client.Manifest().IfNoneMatch(`"x"`).Do(t.Context())
		if !resp.Body.(*trackedBody).closed {
			t.Errorf("%s: the body was left open", name)
		}
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

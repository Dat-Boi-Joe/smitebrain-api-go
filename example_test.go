package smitebrain_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

// recordedAPI is a local server that answers with recorded responses, so that
// the examples run without the network. Your code needs only smitebrain.New().
func recordedAPI() *httptest.Server {
	files := map[string]string{
		"/v1/ranks":          "testdata/ranks.json",
		"/v1/stats/gods":     "testdata/stats-gods.rank-master.json",
		"/v1/stats/matchups": "testdata/stats-matchups.opponent-god_18.rank-master.role-mid.json",
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"recorded"`)
		file, status := files[r.URL.Path], http.StatusOK
		if file == "" {
			file, status = "testdata/error.not-found-suggestions.json", http.StatusNotFound
		} else if r.Header.Get("If-None-Match") == `"recorded"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		body, err := os.ReadFile(file)
		if err != nil {
			log.Fatal(err)
		}
		w.WriteHeader(status)
		w.Write(body)
	}))
}

func Example() {
	api := recordedAPI()
	defer api.Close()
	client := smitebrain.New(smitebrain.WithBaseURL(api.URL)) // or just smitebrain.New()

	stats, err := client.GodStats(smitebrain.RankMaster, &smitebrain.GodStatsOptions{
		Sort:  smitebrain.GodStatsSortGames,
		Limit: new(3),
	}).Do(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	god := stats.Data.Gods[0]
	fmt.Printf("%s: %d games", stats.Data.Names[god.God], god.Games)
	if god.WinRate != nil {
		fmt.Printf(", %.1f%% won", *god.WinRate*100)
	}
	fmt.Println()
	// Output: Hachiman: 463 games, 51.2% won
}

func ExampleRequest_IfNoneMatch() {
	api := recordedAPI()
	defer api.Close()
	client := smitebrain.New(smitebrain.WithBaseURL(api.URL))
	ctx := context.Background()

	request := client.Ranks(nil)
	kept, err := request.Do(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Later: has it changed?
	result, err := request.IfNoneMatch(kept.ETag).Do(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if result.Fresh != nil {
		kept = result.Fresh
		fmt.Println("new data")
	} else {
		fmt.Println("still current:", len(kept.Data), "ranks")
	}
	// Output: still current: 27 ranks
}

func ExampleAPIError() {
	api := recordedAPI()
	defer api.Close()
	client := smitebrain.New(smitebrain.WithBaseURL(api.URL))

	_, err := client.God("achiles", nil).Do(context.Background())
	if problem, ok := errors.AsType[*smitebrain.APIError](err); ok && problem.Code == smitebrain.ErrorCodeNotFound {
		fmt.Println(problem.Detail)
		for _, suggestion := range problem.Suggestions {
			fmt.Println("Did you mean", suggestion.Name+"?")
		}
	}
	// Output:
	// No god matches "achiles".
	// Did you mean Achilles?
}

func ExampleClient_CounterPicks() {
	api := recordedAPI()
	defer api.Close()
	client := smitebrain.New(smitebrain.WithBaseURL(api.URL))

	opponents, err := smitebrain.NewOpponents("god_18")
	if err != nil {
		log.Fatal(err)
	}
	picks, err := client.CounterPicks(smitebrain.RankMaster, smitebrain.RoleMid, opponents, nil).Do(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	best := picks.Data.Picks[0]
	fmt.Printf("%s won %d of %d\n", picks.Data.Names[best.God], best.Against.Wins, best.Against.Games)
	// Output: Ra won 34 of 49
}

func ExampleWithRetry() {
	// Up to three attempts, never waiting more than ten seconds at a time.
	policy := smitebrain.NewRetryPolicy(3).WithMaxWait(10 * time.Second)
	client := smitebrain.New(
		smitebrain.WithRetry(policy),
		smitebrain.WithUserAgentSuffix("my-draft-tool/1.0"),
		smitebrain.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	)
	_ = client
}

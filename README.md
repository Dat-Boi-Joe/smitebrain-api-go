# smitebrain-api-go

An unofficial Go client for the [SmiteBrain API](https://api.smitebrain.com/docs),
which serves a read-only SMITE 2 catalogue and ranked Conquest stats. No API key
is needed.

Every operation in the API's OpenAPI document is implemented: the API home and
catalogue, the manifest, the god and item catalogues, god, item, aspect, matchup
and counter-pick stats, rank and patch trends, recent builds, the patch list and
rank ladder, search and the name index, problem reports (feedback) and media
download. It is a port of the Rust crate
[smitebrain-api](https://github.com/Dat-Boi-Joe/smitebrain-api-rust), written by
hand in Go, and uses only the standard library. The upstream API is still in
beta.

## Installation

Needs Go 1.26 or later. The module path is
`github.com/Dat-Boi-Joe/smitebrain-api-go` and the package name is `smitebrain`.

```sh
go get github.com/Dat-Boi-Joe/smitebrain-api-go@latest
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

func main() {
	ctx := context.Background()
	client := smitebrain.New()

	manifest, err := client.Manifest().Do(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("release", manifest.Release, "on patch", manifest.Data.CurrentPatch)

	// A jungle tier list at Master and above.
	stats, err := client.GodStats(smitebrain.RankMaster, &smitebrain.GodStatsOptions{
		Role:     smitebrain.RoleJungle,
		Sort:     smitebrain.GodStatsSortWinRateLowerBound,
		MinGames: new(50),
	}).Do(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, god := range stats.Data.Gods {
		if god.WinRate != nil {
			fmt.Printf("%s: %.1f%% over %d games\n", stats.Data.Names[god.God], *god.WinRate*100, god.Games)
		}
	}
}
```

An endpoint method builds a request; `Do(ctx)` sends it. Share one client: it is
safe for concurrent use.

**Options.** Required parameters are arguments. The optional ones are fields of
an options struct, and a nil pointer means the API's defaults. A field left at
its zero value is not sent. Numbers and booleans are pointers, since 0 and false
mean something to the API: `new(0)` sends 0. Ranks, roles, windows, sorts and
orders have constants. A patch ID works as a window too:
`smitebrain.StatsWindow("ob49")`.

**Results.** Every result holds the typed `Data`, the `Release` it was computed
from, and the `ETag`, `CacheLifetime` and `RateLimitPolicy` the API sent. A
pointer field is nil when the API sent no value, so a win rate that is missing
can be told from one of zero.

**Pinning.** To read several endpoints from one consistent data set, set
`Release` in each request's options to the release the manifest names. A pin
stops working when the API moves to a newer release: the request then fails with
`ErrorCodeReleaseExpired`, and you read the manifest again.

### Conditional requests

The package caches nothing. To check whether data you kept is still current, add
`IfNoneMatch` with its `ETag` to the same request. Not modified is a normal
result and not an error:

```go
func refresh(ctx context.Context, client *smitebrain.Client, savedETag string) error {
	result, err := client.Gods(nil).IfNoneMatch(savedETag).Do(ctx)
	if err != nil {
		return err
	}
	if result.Fresh != nil {
		fmt.Println(len(result.Fresh.Data), "gods, new ETag", result.Fresh.ETag)
	} else {
		fmt.Println("unchanged, fresh for", *result.NotModified.CacheLifetime)
	}
	return nil
}
```

`CacheLifetime` is nil if the server gave none, so check it if you talk to
anything but the real API.

### Errors

| Type | Meaning |
| --- | --- |
| `*APIError` | The API answered with a non-success status. Branch on `Code`; show `Detail`. |
| `*TransportError` | No complete answer arrived: connection, timeout, cancelled context, or a body cut off in transit. |
| `*DecodeError` | A complete success response was not what the package expects, for example because a required field is missing. |
| `*ArgumentError`, `*FeedbackError` | The request breaks a rule the package checks itself. Nothing was sent. |

They work with `errors.As`, and wrap their cause, so
`errors.Is(err, context.Canceled)` holds after a cancellation.

```go
func tierList(ctx context.Context, client *smitebrain.Client) {
	stats, err := client.GodStats(smitebrain.RankMaster, nil).Do(ctx)
	if problem, ok := errors.AsType[*smitebrain.APIError](err); ok {
		switch problem.Code {
		case smitebrain.ErrorCodeRateLimited:
			fmt.Println("wait", problem.RetryAfter)
		case smitebrain.ErrorCodeStatsPending:
			fmt.Println("not published yet:", problem.Detail)
		default:
			fmt.Println("the API said no:", problem)
		}
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(len(stats.Data.Gods), "rows")
}
```

An error code, role, item type or other named value this version does not know
is kept as the API sent it, and unknown fields are ignored.

### Automatic retry

Off by default. Switch it on with the most attempts one request may take:

```go
policy := smitebrain.NewRetryPolicy(3).WithMaxWait(10 * time.Second)
client := smitebrain.New(smitebrain.WithRetry(policy))
```

- Retried: rate limiting (429), any error the API flags retryable, a 502, 503 or
  504 without the API's error body, and a request that got no complete answer,
  including one whose body was cut off in transit.
- Never retried: other API errors, responses that cannot be decoded, URLs that
  cannot be used, redirect loops, anything after the context is done, and
  feedback reports, so that a report cannot be filed twice.
- The client waits for the response's `Retry-After`. Without that header it
  backs off: 500 ms, then doubling (`WithBackoff`).
- No single wait exceeds the maximum, 60 seconds by default. If the API asks for
  longer, the error is returned instead.
- When the attempts run out you get the last error.

### Limits

The API allows 120 requests per minute per IP address, and 30 per minute shared
across the bulk endpoints (`Gods`, `Items`, `BulkGodDetails` and
`BulkRecentBuilds`). Retries count. The package does not throttle itself.

### Your own HTTP client and User-Agent

Without your own `http.Client` there is no timeout other than the context's.
Every request carries a `User-Agent` that names this package, its version and
its repository; add your application's name to it:

```go
client := smitebrain.New(
	smitebrain.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	smitebrain.WithUserAgentSuffix("my-tier-list/1.2"),
)
```

### Reporting a problem

`client.Feedback` sends a problem report to the API operators, after checking it
against the API's length limits. Leave credentials and personal information out
of it.

```go
receipt, err := client.Feedback(ctx, smitebrain.FeedbackReport{
	Summary:  "Win rate looks too high",
	Category: smitebrain.FeedbackCategoryWrongData,
	Route:    "/v1/stats/gods",
})
```

## Tests

```sh
go test -race ./...
```

The tests run the public client against local servers and in-memory transports
that answer with recorded responses, so they need no network. See
[testdata/README.md](testdata/README.md) for where the recordings come from.

## Data licence and attribution

Stats come from SmiteBrain and are licensed CC BY 4.0. If you show them, credit
"Stats by smitebrain" with a link to <https://smitebrain.com>.

This project is not affiliated with or endorsed by SmiteBrain or Hi-Rez Studios.
SMITE game names, text and art belong to Hi-Rez Studios.

## Versioning

The package follows [Semantic Versioning](https://semver.org). While it is at
0.x, a minor version may break code. Changes are listed in
[CHANGELOG.md](CHANGELOG.md).

## Releasing

For maintainers. Pushing the tag is what publishes a Go module: the module proxy
keeps the first copy of a version it serves, so a tag cannot be moved or reused
afterwards. Tag only a commit whose checks have passed.

1. Set the version in `client.go`, and give it a dated section at the top of
   `CHANGELOG.md`. A test checks that the two agree.
2. Merge that to `main` and wait for its checks.
3. Tag the merge commit and push the tag, which also creates a GitHub release:

   ```sh
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin v0.1.0
   ```

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](https://github.com/Dat-Boi-Joe/smitebrain-api-go/blob/main/CONTRIBUTING.md) for
the checks, testing approach and design rules.

## Licence

Licensed under either of [Apache License, Version 2.0](LICENSE-APACHE) or
[MIT licence](LICENSE-MIT) at your option.

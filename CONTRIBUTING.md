# Contributing to smitebrain-api-go

Thanks for your interest. This is an unofficial Go client for the
[SmiteBrain API](https://api.smitebrain.com/docs). The OpenAPI document is at
<https://api.smitebrain.com/v1/openapi.json>.

## How to contribute

- Open an [issue](https://github.com/Dat-Boi-Joe/smitebrain-api-go/issues) first for
  anything beyond a small fix, so the approach can be agreed before you write
  code.
- Send pull requests against `main`. It is protected: every change goes through
  a pull request, and every check must pass before it is merged.
- Keep each pull request focused on one change.
- Describe what changed and how it was tested.
- If users will notice the change, add it to `CHANGELOG.md` under
  `## [Unreleased]`. Leave the version number to the maintainer.
- Only the maintainer pushes release tags.

## Checks

CI runs the tests on Linux and Windows, with Go 1.26 and the latest release:

```sh
gofmt -l .
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
```

`gofmt -l .` must print nothing.

## Testing

- Tests go through the public client only. Do not test private helpers.
- Tests answer from recorded responses and never call the live API.
- Every new endpoint needs a test of the path and query it sends, including that
  options left unset are not sent, a test of what it returns, and a test that a
  prior ETag gives a not-modified result.
- Fixtures are in `testdata`, and its README says where each came from. Do not
  edit a recording by hand. Label a trimmed or made-up body as such.
- The API needs no key, but please be polite to it when recording. It allows 120
  requests per minute per IP, and 30 shared across the bulk endpoints.

## Design rules

- Only the standard library. `go.mod` has no dependencies.
- An endpoint method returns a request and sends nothing. `Do` sends it, takes a
  `context.Context`, and never retries once the context is done.
- Optional parameters go in an options struct for the endpoint. A field left unset
  is not sent, and numbers and bools are pointers, so that zero and false can be.
- A required field missing from a response is a decode error, not a zero value.
- A client is safe for concurrent use, and response bodies are always closed.
- Every exported identifier has a doc comment.
- The library caches nothing and does not limit its own request rate.
- Response types are written by hand, not generated from the OpenAPI document.
- The API is in beta, so unknown fields are ignored and unknown values of an
  enumerated field are kept. A body of the wrong shape is a decode error.
- "Not modified" is a normal result, never an error.
- API, transport and decode errors stay distinct. Do not add an error type per
  endpoint or per status.
- Retry is off by default, and a feedback report is never retried.
- Image URLs are used as the API returned them, never constructed.
- Behaviour matches the
  [Rust crate](https://github.com/Dat-Boi-Joe/smitebrain-api-rust) unless there
  is a reason not to. If you find a bug here, it may be there too, so please say
  so in the issue.

## Licence

This project is licensed under either of
[Apache License, Version 2.0](LICENSE-APACHE) or [MIT licence](LICENSE-MIT) at
your option.

Unless you explicitly state otherwise, any contribution intentionally submitted
for inclusion in the work by you, as defined in the Apache-2.0 licence, shall be
dual licensed as above, without any additional terms or conditions.

## Data and game content

Stats come from SmiteBrain and are licensed CC BY 4.0. SMITE game names, text
and art belong to Hi-Rez Studios, so do not commit game art to this repository.

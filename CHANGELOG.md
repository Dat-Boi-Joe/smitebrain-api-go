# Changelog

All notable changes to this package are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the package
follows [Semantic Versioning](https://semver.org).

## [0.1.0] - 2026-12-22

First version, ported from the Rust crate `smitebrain-api` 1.0.0.

### Added

- Every operation in the SmiteBrain API's OpenAPI document (version
  1.0.0-beta): catalogues, stats, trends, recent builds, search, the manifest,
  the API home and catalogue, media download and problem reports.
- Release pinning, ETag revalidation (`IfNoneMatch`), and the cache lifetime and
  `RateLimit-Policy` on every result.
- Typed errors covering every documented API error code, with `Retry-After`.
- Strict decoding: a missing required field is an error, not a zero value.
- Opt-in automatic retry (`RetryPolicy`).

[0.1.0]: https://github.com/Dat-Boi-Joe/smitebrain-api-go/releases/tag/v0.1.0

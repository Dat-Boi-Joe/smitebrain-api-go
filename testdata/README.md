# Test fixtures

Responses recorded from https://api.smitebrain.com on 2026-12-18, used by the
tests and never by the package itself. Stats by
[smitebrain](https://smitebrain.com), licensed CC BY 4.0. Game names and text
© Hi-Rez Studios.

- **As recorded:** every `.json` file not named below. The file name says which
  request it answers.
- **Trimmed (`*.trimmed.json`):** the four bulk responses, which are up to
  12 MB. Whole records were removed and nothing else was changed, so the counts
  in `meta` are those of the full response. The records kept were picked so that
  every key and every value of the enumerated fields in the full recording still
  occurs. In `stats-god-details` the lists inside each god were trimmed too.
- **`headers.json`:** the caching and limit headers recorded with each response.
  A file missing from it, or with no entries, has no recorded headers.
- **Copied from the Rust crate's fixtures**, because no recording of them was
  kept with the others: `home.json`, `api-catalog.json`.
- **Synthetic, copied from the Rust crate's fixtures:**
  `feedback-receipt.synthetic.json` (from the OpenAPI document; no real report
  was filed) and `media-icon.synthetic.png` (a tiny image made for the tests, so
  that no game art is redistributed).

Bodies written by hand, for answers that cannot be provoked on demand, are in
the tests and say so there.

To run the decoder over a directory of full recordings:

    SMITEBRAIN_SNAPSHOTS=/path/to/responses go test -run TestSnapshots ./...

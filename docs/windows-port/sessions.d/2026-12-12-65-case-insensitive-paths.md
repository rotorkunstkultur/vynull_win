# 2026-12-12: drive paths match in any casing

- **Items:** W4.12 (#65)
- **Did:** on Windows, `pathKey` upper-cases drive paths, so `TrackByPath` (import and add-files dedup) and both remaps match them in any casing. Stored paths keep their casing. `PathRemap.Apply` still applies a remap that changes only the case of the prefix. UNC paths are still compared with case. Opened W4.22 for load-by-path in `api`, which does not use `TrackByPath`.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`; Windows test run from WSL passes, including the new `library/pathcase_test.go`.
- **Not verified:** a real `collection.nml`, rekordbox XML or `master.db` with mixed casing. No deck-facing change, nothing tested on real decks.
- **Next:** W4.22.

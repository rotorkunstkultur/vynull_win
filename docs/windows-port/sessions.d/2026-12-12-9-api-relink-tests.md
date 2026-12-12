# 2026-12-12: relink tests pass on Windows

- **Items:** W3.1 (#9)
- **Did:** test-only fix. `TestRelinkUpdatesPathIndex` and `TestRelinkTrackFileType` spliced a path into the request JSON, so a Windows `\U` was an invalid escape (400). Both now encode the body with `json.Marshal` through `putTrackPath`.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows from WSL: `go test ./api/ -run Relink` passes.
- **Not verified:** the rest of the Windows test run (other failures are tracked under M2 to M4). No deck-facing change, nothing tested on real decks.
- **Next:** W3.2 (#10).

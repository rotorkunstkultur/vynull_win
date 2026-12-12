# 2026-12-12: root tests pass on Windows

- **Items:** W3.5 (#13)
- **Did:** test-only fix. `TestLoggingThroughDlog` compares its skip list with `filepath.ToSlash(path)`, so `internal\dlog` is skipped on Windows. The `playlists: save` errors came from the background writer running after the temp dir was removed; the two tests in `historyplaylist_test.go` now close their store in `t.Cleanup`.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows from WSL: `go test -count=1 -v .` passes with no `ERROR` lines.
- **Not verified:** the Windows tests of other packages (tracked under M3 and M4). No deck-facing change, nothing tested on real decks.
- **Next:** W3.6 (#14).

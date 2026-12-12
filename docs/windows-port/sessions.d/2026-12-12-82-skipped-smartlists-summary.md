# 2026-12-12: skipped smart playlists in the import summary

- **Items:** W4.23
- **Did:** the web UI's summary after an import counts the skipped Traktor smart playlists and names them; the toast shows the count only. `SmartPlaylistsSkipped` is added to `docs/api/openapi.yaml`.
- **Verified:** `node --check` on the changed script; `go build`, `go vet`, `go test ./...` on Linux, `gofmt -l .`, `GOOS=windows go build ./...`.
- **Not verified:** the dialog was not opened in a browser, and no import was run against it. Tests not run on Windows. Nothing deck-facing.
- **Next:** look at the summary after a real Traktor import that has smart playlists.

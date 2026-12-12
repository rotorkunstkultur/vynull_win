# 2026-12-12: folder tree recursion on Windows paths

- **Items:** W1.5 (#27)
- **Did:** `pdb.BuildFolderTree` now turns the system's separators into `/` and walks parents with package `path`, so drive roots and UNC shares no longer recurse without end. The drive is the top folder (`C:` then `Music`), so equal directories on two drives stay apart. All leading slashes are stripped, which also stops the same overflow for a path starting `//` on Linux; other Linux results are unchanged.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...` and `go vet ./...`; from WSL as Windows binaries, the new test and the `dbserver` tests pass. The `pdb` package still fails on Windows in `TestPrepareUSBLayoutKeepsCollidingNamesApart` (W3.6, #14).
- **Not verified:** nothing on real decks: the FOLDER menu and the PLAYLIST filesystem fallback have not been browsed from a deck.
- **Next:** deck test of both menus in library mode on Windows (W5.1).

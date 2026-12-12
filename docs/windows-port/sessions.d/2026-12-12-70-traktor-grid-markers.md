# 2026-12-12: Traktor grid markers

- **Items:** W4.19
- **Did:** the Traktor import keeps the earliest grid marker (`Track.GridBPM`/`GridAnchorMs`), and the analysis store builds a constant-tempo grid from it (`analysis/librarygrid.go`, wired in `main.go`), both for cached results and for later analyses. A hand-edited grid or a locked track is left alone. A grid marker on a hotcue pad is also imported as that hot cue. The owner approved widening the item to `analysis/` and `main.go`.
- **Verified:** `library/import_traktor_grid_test.go` (import) and `analysis/librarygrid_test.go` (store: after and before analysis, restart, edit, lock). `go test ./...` on Linux; `analysis` and `library` tests on Windows.
- **Not verified:** nothing on real decks. No real `collection.nml` (synthetic only), so also not whether Traktor's marker positions line up with the deck's timeline for MP3/AAC (encoder delay is not compensated), or whether a marker is always beat 1. The one-line `main.go` wiring has no test.
- **Next:** phrases keep their beat numbers when the grid is replaced, so a deck can show them shifted. A deck that already holds the track is not told to reload its grid by the import. Only the first of several grid markers is used (no tempo changes).

# 2026-12-12: tracks outside the music dir are flagged

- **Items:** W4.14 (#72)
- **Did:** with `--music-dir`, the library flags a track whose file is outside that directory (`Track.Unservable`, JSON `unservable`) and logs one warning per batch. The flag follows the track through add, import, relink and remap (`library/served.go`). It is derived from the path, so the music-dir overlay does not record it. Such a track is still listed and sent to decks as before; it only is flagged.
- **Verified:** `library/served_test.go`; `go build`, `go vet`, `go test ./...` and `gofmt -l .` on Linux; `GOOS=windows go build ./...` and `go test ./...` from WSL.
- **Not verified:** nothing run on decks; the binary was not started. That such a track fails to load is from reading `nfs`, not from a deck.
- **Next:** W4.24 (the API and web UI do not show the flag yet). W4.25 (a relative `--music-dir` such as `./music` gives decks a wrong path; the flag does not cover that case).

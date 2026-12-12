# 2026-12-12: tracks on UNC shares are flagged

- **Items:** W4.15 (#73)
- **Did:** on Windows, without `--music-dir`, the library flags a track on a network share (`\\nas\share\…`, also `//nas/share/…` and `\\?\C:\…`) as `unservable` and logs one warning per batch, also when the saved library is loaded (`library/served.go`). With a music dir the rule is unchanged: a music dir on a share serves what is in it. Serving UNC paths in library mode was not added; the warning suggests mapping the share to a drive letter.
- **Verified:** `library/served_windows_test.go` (flag, warning after restart, remap to a drive letter, music dir on a share; paths only, no real share); `go build`, `go vet`, `go test ./...` and `gofmt -l .` on Linux; `GOOS=windows go build ./...` and `go test ./...` from WSL.
- **Not verified:** nothing run on decks; the binary was not started. No real share was used, so neither loading from a mapped network drive nor serving a music dir on a share is tested.
- **Next:** W4.26 (#88: a UNC music dir in another casing gives decks a wrong path). W4.24 (#85: the API and web UI do not show the flag yet).

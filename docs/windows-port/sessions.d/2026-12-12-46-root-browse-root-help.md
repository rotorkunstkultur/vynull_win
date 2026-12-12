# 2026-12-12: --browse-root help names each system's default roots

- **Items:** W4.8 (#46)
- **Did:** `-help` for `--browse-root` now ends with "every drive" on Windows and keeps `/media, /mnt, /run/media` elsewhere (`browseRootDefaults` in `config.go`). The list mirrors `systemRoots` in `api`; a change there needs the same change here.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`; root tests on Windows from WSL. Read the `-help` output of the Linux and the Windows binary.
- **Not verified:** nothing tested on real decks (help text only).
- **Next:** none.

# 2026-12-12: leftover arguments are an error

- **Items:** W4.9 (#49)
- **Did:** anything left after flag parsing now stops the start with an error that names the first leftover argument and says to quote names containing spaces (`checkLeftoverArgs` in `config.go`). This covers an unquoted `--interface Ethernet 3`, and also `--tui false`, which used to drop the later flags the same way.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`; root tests on Windows from WSL. Ran the Linux and Windows binaries with `--interface NoSuchAdapter 3` under `timeout 20`: both printed the error and exited 1.
- **Not verified:** nothing tested on real decks (argument handling only).
- **Next:** none.

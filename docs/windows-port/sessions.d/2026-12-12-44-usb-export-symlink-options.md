# 2026-12-12: export options say Windows copies

- **Items:** W4.7 (#44)
- **Did:** text only. The `--copy-files` help, the README flag table, the web export dialog and the `copy_files` comment in `api/export.go` now say Windows copies. The dialog says "a Windows server copies" because the browser may run on another machine than vynull.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`; `--help` output on Linux.
- **Not verified:** the web dialog was not opened in a browser; no Windows test run (no behaviour change). No deck-facing change, nothing tested on real decks.
- **Next:** pick from `/open`.

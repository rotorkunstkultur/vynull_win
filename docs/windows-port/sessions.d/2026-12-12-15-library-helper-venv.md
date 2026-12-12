# 2026-12-12: Python helper on Windows

- **Items:** W4.1 (#15)
- **Did:** on Windows the `master.db` import helper runs `python` and `<venv>\Scripts\python.exe`; other systems keep `python3` and `<venv>/bin/python3`.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows from WSL with Python 3.15.2: the `library` helper tests pass, including `TestHelperDepsInVenv` and `TestHelperReusesExistingVenv`.
- **Not verified:** importing a real `master.db` (none on the dev host). The owner decided to merge without it, so the row is `merged`, not `done`. No deck-facing change, nothing tested on real decks.
- **Next:** import a real `master.db` with its key on Windows, then close #15.

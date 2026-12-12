# 2026-12-12: decks get Windows drives as `/C/…`

- **Items:** W1.3 (#5)
- **Did:** built the owner's decision on #5. `deckPath` writes a drive as its letter alone (`/C/…`), including `C:/…` and `/C:/…` stored by an import, on every system. The Windows NFS server maps a single-letter directory under the library-mode root to the drive (it no longer accepts `C:`). The folder tree (`pdb/folders.go`, outside the issue's area labels but named by the decision) shows `C`, not `C:`.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows tests from WSL: `TestReadFromTwoDrives` (second drive made with `subst`) and `TestReadByAbsolutePath` pass; only the two W4.1 venv tests in `library` fail.
- **Not verified:** nothing tested on real decks, including whether a deck loads a `/C/…` path, and the path row for an imported drive path, which now differs from the `Z:/…` form rekordbox sends. No test on two physical disks. `make e2e` not run.
- **Next:** hardware test (W5.1, #21). Under `--music-dir`, a file outside it is still unservable, as before; its `/D/…` path would now match a `D` folder inside the music dir if one exists.

# 2026-12-12: NFS export root on Windows

- **Items:** W1.2 (#4)
- **Did:** under the library-mode root `/`, a LOOKUP of a drive letter (`C:`) now goes to that drive (`nfs/root_windows.go`). The traversal check compares paths with `filepath.Rel` instead of a string prefix, and `NewServer` cleans the export root, so `--music-dir` written with `/`, a trailing slash or `./` works. Two Linux differences, both in that check: a `..` LOOKUP can no longer reach a sibling whose name starts with the root's (`/music2` beside `/music`), and a root written `./music` or `music/` no longer blocks every LOOKUP. `main.go` and `nfs/mount.go` needed no change. Added W2.3 (#35): one-character and non-BMP names are misdecoded in LOOKUP.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...` and `go vet ./...`; from WSL as Windows binaries the three new tests pass. The other `nfs` failures on Windows are the six of W2.2 (#8).
- **Not verified:** nothing on real decks. The test client splits a path into `C:`, `Users`, … itself; which LOOKUPs a deck sends for `C:/…`, and whether it mounts `/C/` first and drops the drive, is unknown. READDIR of the root `/` on Windows lists the current drive, not the drives. UNC (`\\server\share`) tracks are not reachable in library mode.
- **Next:** W2.2 (#8), then a deck test (W5.1).

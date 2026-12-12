# 2026-12-12: deck-facing track path on Windows

- **Items:** W1.1 (#3)
- **Did:** moved the path row of Play Song Info (0x2102) into `deckPath` (`dbserver/track.go`). It sends `/` separators, strips the export root on a separator boundary (ignoring case for drive paths), and sends a drive path outside the root as `C:/…`. So `C:\Music\a.mp3` goes out as `C:/Music/a.mp3` in library mode and as `/a.mp3` under `--music-dir C:\Music`. `baseName` now splits Windows paths too, so file names in deck menus are not whole paths. One Linux difference: a track in a sibling of the music dir (`/music2` beside `/music`) used to be sent as `/2/…` and now keeps its full path. Added W1.5 (#27): `pdb.BuildFolderTree` overflows the stack on drive paths.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...` and `go vet ./...`; `dbserver` tests as Windows binaries from WSL.
- **Not verified:** nothing on real decks. Whether a deck opens `C:/…` or the `--music-dir` relative path from this server on Windows is untested, and loading also needs the NFS side (W1.2, #4). A relative `--music-dir` written with `./` is still not stripped, as before.
- **Next:** W1.2 (#4), W1.5 (#27), then a deck test (W5.1).

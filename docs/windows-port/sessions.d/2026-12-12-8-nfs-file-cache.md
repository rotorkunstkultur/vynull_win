# 2026-12-12: rename and delete of files a deck has read, on Windows

- **Items:** W2.2 (#8)
- **Did:** Windows now opens NFS-served files with delete sharing (`nfs/open_windows.go`), and the server keeps no handle between READs there: Windows refuses to rename a file over an open one even with delete sharing. Linux opens and caches as before.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `go test -race ./nfs/`, `gofmt -l .`; `GOOS=windows go build ./...` and `go vet ./...`; from WSL as Windows binaries `go test ./nfs/` passes, including `TestReadAfterFileReplaced` and the five former TempDir-cleanup failures. Cost of opening per READ on this host: about 90 µs per 16 KB read against 23 µs with a cached handle, temp file on local disk.
- **Not verified:** nothing on real decks. Load time and playback with per-READ opens on a USB stick, a network drive or with a virus scanner active. Renaming while `ffmpeg` is transcoding the file (`--transcode`) was not tested. A rename that lands during a single READ can still be refused.
- **Seen elsewhere:** `mediadb` `TestGetServesStaleWhileRefreshing` failed once in the Windows run and passed 21 times on rerun; the refresh can finish before the test looks.
- **Next:** deck test (W5.1).

# 2026-12-12: DIAG directory size test passes on Windows

- **Items:** W3.4 (#12)
- **Did:** test-only fix. `TestDirSizeMeasuredInBackground` asked for a stale answer with `maxAge` 0, but the Windows clock is coarse enough that `time.Since(measured)` can be exactly 0, so no background walk started and the test timed out (`100, want 150` on every `windows` CI run). It now passes -1. Production uses 30 s and is unaffected.
- **Verified:** cause: on the Windows host two back-to-back `time.Now`/`time.Since` calls read 0 in 1998 of 2000 tries. Setting `measured` to now right before the old call reproduced the CI message; with -1 the same setup passed 20 runs. Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`; Windows from WSL `go test ./api/`.
- **Not verified:** the unforced failure never reproduced on the dev host; only the PR's `windows` CI job shows the runner. No deck-facing change, nothing tested on real decks.
- **Next:** W3.7 (#25).

# 2026-12-12: Windows tests block CI

- **Items:** W3.7 (#25)
- **Did:** removed `continue-on-error` from the Windows test step in `.github/workflows/ci.yml`, and the warning annotation that stood in for a red job. The failing tests are still listed in the job summary.
- **Verified:** CI run 48959843077 on draft PR #62, with a temporary failing Windows-only test: `windows` job red at `go test ./...`, `build` job green. The probe commit was then dropped. Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .` and `GOOS=windows go build ./...` pass.
- **Not verified:** the run on a push to `main` with this change (fires after the merge). `ffmpeg` and `ffprobe` are not installed on the runner, so the tests that need them still skip on Windows. No deck-facing change; nothing to test on real decks.
- **Next:** the fork's `main` has no branch protection, so a red job does not by itself prevent a manual merge; `/conductor` does not merge on red.

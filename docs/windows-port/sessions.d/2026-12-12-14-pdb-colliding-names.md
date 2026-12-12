# 2026-12-12: colliding USB names test on Windows

- **Items:** W3.6 (#14)
- **Did:** test-only fix. The fixture wrote `Case Test.mp3` and `CASE TEST.mp3` into one folder, which is a single file on a case-insensitive filesystem. The two sources are now in separate folders; the expected USB names are unchanged.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows from WSL: `go test ./pdb` passes. With the lower-casing removed from `uniqueUSBName`, the changed test still fails on Linux.
- **Not verified:** the Windows tests of other packages. No deck-facing change, nothing tested on real decks.
- **Next:** the remaining M3 rows (W3.3, W3.4, W3.7).

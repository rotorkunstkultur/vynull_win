# 2026-12-12: cue disk-failure test fails the same way on both systems

- **Items:** W3.3 (#11)
- **Did:** test-only fix in `api/cue_persistence_test.go`. Cause: the test replaced the cue directory with a file. Deleting a track's last cue calls `os.Remove` on its JSON file; Linux answers "not a directory", but Windows answers "path not found", which `os.IsNotExist` takes as already deleted, so the API confirmed the delete. The test now puts a non-empty directory in place of the cue file, which can be neither replaced nor removed on either system. Nothing is skipped.
- **Verified:** `TestCueAPI*` 5 times each on Linux and as Windows binaries from WSL; Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`.
- **Not verified:** the rest of the Windows test run (other failures are tracked under M3 and M4). No deck-facing change, nothing tested on real decks.
- **Noted:** `CueStore` (`dbserver/cuepoints.go`) treats a missing file as deleted. If the whole cue directory disappears, a delete of a last cue is therefore confirmed on Linux too; not changed here.
- **Next:** W3.4 (#12).

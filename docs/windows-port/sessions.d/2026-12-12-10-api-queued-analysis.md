# 2026-12-12: queued analysis test no longer races the write-back

- **Items:** W3.2 (#10)
- **Did:** test-only fix. Cause: the analysis queue drops a job before it calls `OnAnalyzed`, so `Pending()` reaches 0 while the library write-back may still be running. `TestQueuedAnalysisKeepsImportedResult` waited on `Pending()` and sometimes read BPM 0. It now waits for the `OnAnalyzed` call itself.
- **Verified:** reproduced with `GOOS=windows go test ./...` from WSL (1 of 6 runs at `379da3f`, 1 of 6 at `a457ca2`); it passed alone and in package-only runs. A 50 ms delay before the write-back makes the old test fail on Linux and the new one pass. After the fix, 10 full Windows runs without a queue-test failure. Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`, `go test -race ./api/ -run 'Analy|Queue' -count=20`; `GOOS=windows go build ./...`.
- **Not verified:** the rest of the Windows test run (other failures are tracked under M2 to M4). No deck-facing change, nothing tested on real decks.
- **Next:** W3.3 (#11).

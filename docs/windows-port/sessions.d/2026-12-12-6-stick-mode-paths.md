# 2026-12-12: stick mode keeps `/` paths

- **Items:** W1.4 (#6)
- **Did:** `library.FromPDB` builds `FilePath` with `/` on every system. The library's path index (`TrackByPath`, `RemapPaths`) compares paths with `filepath.ToSlash`, so OS-style paths (overlay, imports, relink) still find stick tracks on Windows. No behaviour change on Linux. Noted on #3 that `exportRoot` needs the same form in `dbserver` (done in #28).
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows tests from WSL: `TestFromPDBCarriesTheExport` and the new `TestFromPDBPathsMatchSystemPaths` pass; `library` still fails the two W4.1 venv tests, and root, `api`, `nfs`, `pdb` have failures tracked under M2 and M3.
- **Not verified:** nothing tested on real decks. The stick track path sent by a Windows host relies on `deckPath` from W1.1 (#28). `make e2e` not run.
- **Next:** W1.2 (#4).
- **Review:** opened and then closed #29 (startup-analysis cache key): `AnalyzeAll` registers no path, so it writes no disk cache and there is no key to mismatch.

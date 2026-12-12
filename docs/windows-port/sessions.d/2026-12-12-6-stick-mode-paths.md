# 2026-12-12: stick mode keeps `/` paths

- **Items:** W1.4 (#6)
- **Did:** `library.FromPDB` builds `FilePath` with `/` on every system. The library's path index (`TrackByPath`, `RemapPaths`) compares paths with `filepath.ToSlash`, so OS-style paths (overlay, imports, relink) still find stick tracks on Windows. No behaviour change on Linux. Opened W1.6 (#29) for the backslash path `main.go` still builds for startup analysis, and noted on #3 that `exportRoot` needs the same form in `dbserver`.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows tests from WSL: `TestFromPDBCarriesTheExport` and the new `TestFromPDBPathsMatchSystemPaths` pass; `library` still fails the two W4.1 venv tests, and root, `api`, `nfs`, `pdb` have failures tracked under M2 and M3.
- **Not verified:** nothing tested on real decks. Until W1.1 (#3) lands, the path a Windows host sends for a stick track is still not usable. `make e2e` not run.
- **Next:** W1.1 (#3), W1.6 (#29).

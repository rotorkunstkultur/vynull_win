# 2026-12-12: USB export without symlinks on Windows

- **Items:** W4.3 (#17)
- **Did:** `PrepareUSBLayout` always copies on Windows. A copy now replaces a link left by an earlier symlinked export instead of writing through it (all systems). Follow-up for the help texts and the web UI: W4.7 (#44).
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. Windows from WSL, Developer Mode off: `go test ./pdb ./export` pass; `vynull.exe --generate` without `--copy-files` exported one track to a temp folder, byte-identical to the source.
- **Not verified:** an export to a physical stick, and that stick on real decks. `TestPrepareUSBLayoutCopyReplacesLink` is skipped on this Windows host (no right to create symlinks).
- **Next:** W4.7.

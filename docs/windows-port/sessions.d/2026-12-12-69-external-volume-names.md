# 2026-12-12: external volume names from Mac Traktor collections

- **Items:** W4.18
- **Did:** the Traktor import reads a macOS volume other than the boot volume as `/Volumes/<name>/…`. The NML does not name the boot volume, so a volume is taken for it if it is called `Macintosh HD` or holds an entry under `/Users/`. Importing again moves tracks stored without the volume name, unless their file exists; a path remap written without `/Volumes/<name>` still applies.
- **Verified:** `go build`, `go vet`, `go test ./...` on Linux; `gofmt -l .`; `GOOS=windows go build ./...`; `go test` of `library` and `api` as Windows binaries.
- **Not verified:** no real `collection.nml` from a Mac, so the volume naming is from the issue and the code review. A renamed boot volume with no `/Users/` entry is read as external. Nothing deck-facing.
- **Next:** import a real Mac collection with tracks on an external drive.

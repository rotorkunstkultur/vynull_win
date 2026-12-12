# 2026-12-12: NFS LOOKUP name decoding

- **Items:** W2.3
- **Did:** `nfsLookup` decodes names of any length, including surrogate pairs. A UTF-16LE name with no 0x00 byte (only characters such as `中` or `𝄞`) is tried as UTF-16LE first, then as plain bytes (`lookupNames`, `nfs/server.go`).
- **Verified:** `go test ./...` on Linux; `go test ./nfs/` as Windows binaries from WSL; the new tests look up names through the NFS client.
- **Not verified:** real decks (no test of which bytes a CDJ sends for such names).
- **Next:** on a deck, browse and load a one-character folder and file and a non-BMP name.

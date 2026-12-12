# 2026-12-12: re-import with a path remap

- **Items:** W4.10
- **Did:** importers remap each path before `TrackByPath` (`library/remap.go`), for Traktor, rekordbox XML and `master.db`. A track still stored under the collection's own path is matched too. The import's remap over the rest of the library skips paths already under the new prefix when it extends the old one (`/Music` to `/Music2`); `/api/library/remap-paths` is unchanged. Review round 1: the importers report the tracks they placed, so the library-wide pass cannot remap a path twice when the new prefix is a parent of the old one.
- **Verified:** `api/import_remap_test.go` imports an NML and a rekordbox XML twice with a remap and gets the same paths and track IDs; it fails on the old code. `go test ./...` on Linux; `api` and `library` tests on Windows.
- **Not verified:** a real `collection.nml` (synthetic only); a real `master.db` with a remap (tested from a constructed dump only). Nothing deck-facing, nothing run on decks.
- **Next:** W4.12 (#65, case-sensitive matching) also applies to `PathRemap.Apply`. W4.20: the import's remap does not rename the analysis cache.

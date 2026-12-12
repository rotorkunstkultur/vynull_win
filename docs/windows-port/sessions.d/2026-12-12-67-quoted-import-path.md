# 2026-12-12: quoted import path

- **Items:** W4.16
- **Did:** `/api/import/rekordbox` drops the double quotes around `path`, `remap_from` and `remap_to` (`unquotePath`, `api/imports.go`). This covers every import format the dialog offers.
- **Verified:** `api/import_quoted_test.go` imports an NML with a quoted path and quoted remap; it fails without the fix. `go test ./...` on Linux; `api` tests on Windows.
- **Not verified:** pasting from Explorer into the web UI by hand. Nothing deck-facing, nothing run on decks.
- **Next:** W4.21 (#76): add files, relink, folder browser and export destination still keep the quotes.

# 2026-12-12: Traktor smart playlists

- **Items:** W4.13
- **Did:** the Traktor importer leaves `SMARTLIST` nodes out instead of creating empty playlists. Their names, with folder path, are in the import result (`SmartPlaylistsSkipped`) and the server log, and `PlaylistsTotal` no longer counts them. The search queries are not translated.
- **Verified:** `TestImportTraktorSkipsSmartPlaylists`; `go test ./...` on Linux, `library` and `api` tests on Windows.
- **Not verified:** a real `collection.nml` (synthetic only), so the `SMARTLIST` layout is unconfirmed. Nothing deck-facing, nothing run on decks.
- **Next:** W4.23 (#82): show the skipped names in the web UI's import summary. Empty playlists created by earlier imports stay until deleted by hand.

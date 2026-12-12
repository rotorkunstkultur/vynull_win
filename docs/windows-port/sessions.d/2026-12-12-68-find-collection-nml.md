# 2026-12-12: offer Traktor's collection.nml

- **Items:** W4.17
- **Did:** `GET /api/import/detect` (`api/import_detect.go`) returns the most recently written `Native Instruments\Traktor*\collection.nml` under the Windows Documents folder (also when redirected) or `%USERPROFILE%\Documents`. The import dialog fills an empty path field with it for Traktor. Nothing is offered outside Windows. `golang.org/x/sys` is now a direct requirement in `go.mod`.
- **Verified:** `api/import_detect_test.go` on Linux and Windows; `go test ./...` on Linux. On Windows the Documents lookup returns a folder. The dialog's fill and clear behaviour in headless Chromium against a stubbed endpoint.
- **Not verified:** a Windows machine with Traktor installed (none found on this one), a redirected (OneDrive) Documents folder, the dialog served by the running `vynull.exe`. Nothing deck-facing, nothing run on decks.
- **Next:** the dialog still has no browse button, and the other placeholders are Unix paths.

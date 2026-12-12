# 2026-12-12: drives as file browser roots

- **Items:** W4.2
- **Did:** On Windows the file browser offers every drive that exists as a root (`systemRoots`, `api/fs_windows.go`), and paths under a drive root pass the confinement check (`withinRoots`). Added W4.8 (#46) for the `--browse-root` help text.
- **Verified:** `go test ./...` on Linux; `api` tests as Windows binaries from WSL, including a listing of `C:\` and `C:\Windows`. A throwaway test on the Windows 10 host listed `C:\`, `D:\` and `Y:\` with status 200 and no `--browse-root`. The other Windows failures are `TestHelperDepsInVenv` and `TestHelperReusesExistingVenv` (W4.1).
- **Not verified:** the web UI dialog clicked through in a browser; UNC shares and drive letters without a medium. Not deck-facing.
- **Next:** with `--listen 0.0.0.0` on Windows, anyone who can reach the API can list folders and audio file names on every drive; say so in the README section (W4.6).

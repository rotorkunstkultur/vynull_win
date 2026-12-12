# 2026-12-12: README section for Windows

- **Items:** W4.6 (#20)
- **Did:** added a `Windows` section to `README.md` (build, `ffmpeg`, adapter names, firewall rule and port table, CDJ mode, differences from Linux) and linked it from Requirements and the port 111 section. Fixed the port table: the NFS mount port is fixed at 38251, not dynamic.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. On the Windows 10 host from WSL: a non-admin account can bind UDP 111; `New-NetFirewallRule` has the parameters used; `VYNULL_PYTHON` can be set as shown; `python -m pip` finds a `sqlcipher3` wheel for Windows. Ports were read from the code.
- **Not verified:** nothing on real decks. The firewall rule was not created (needs administrator), so neither it nor the blocking-rule case is tested against a deck or another machine. `go build` with a Go installed on Windows, `winget install`, the `master.db` import with the manual Python setup, and `vynull.exe` serving on a real adapter were not run.
- **Next:** W5.3 (#23) checks the firewall rules on hardware; W4.1 (#15) makes the manual Python step unnecessary and should remove it from the README.

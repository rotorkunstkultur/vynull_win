# 2026-12-12: a wrong --interface lists the adapters

- **Items:** W4.4 (#18)
- **Did:** a wrong or missing `--interface` now prints every interface name, quoted, with its IPv4 addresses and whether it is down (`interfaces.go`). The interface is resolved before the log is redirected and the library is scanned: with the TUI on, the old error went only to the log file.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`; root tests on Windows from WSL. Ran both binaries with a name that does not exist, and the Windows one with no `--interface`: the list includes "Ethernet 3".
- **Not verified:** nothing tested on real decks. Serving on a correct name was not tested on purpose; one run of `vynull.exe --interface Ethernet 3` started serving by accident (unquoted, which Go reads as `Ethernet`, a real adapter on the dev host) and was interrupted.
- **Next:** an unquoted name with spaces is silently cut at the first space, and the remaining arguments are ignored. Filed as W4.9 (#49).

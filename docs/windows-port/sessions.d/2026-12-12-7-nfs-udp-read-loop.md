# 2026-12-12: NFS UDP read loop survives read errors

- **Items:** W2.1 (#7)
- **Did:** `serveUDP` (mount and NFS ports) now returns only when the context ends or the socket is closed. Other read errors are logged and retried, pausing 5 ms and doubling to 1 s while reads keep failing. On the Windows "connection reset" question: Go's `net` package turns off `SIO_UDP_CONNRESET` and `SIO_UDP_NETRESET` on UDP sockets (`net/fd_windows.go`), so a deck that has gone away does not fail the next read.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`, the new tests also with `-race`; `GOOS=windows go build ./...` and `go vet ./...`; from WSL as Windows binaries, the new tests pass, and a throwaway probe (send to a closed UDP port, then read) gave only the read timeout.
- **Not verified:** nothing on real decks. The probe used loopback, not a deck on a network. The other `nfs` tests were not rerun on Windows.
- **Next:** deck test on Windows (W5.1). The NFS TCP accept loop (`listenTCP`) still returns on any accept error; the portmapper loop already continues, without a pause.

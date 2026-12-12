# 2026-12-12: NFS TCP accept loop survives accept errors

- **Items:** W2.4 (#58)
- **Did:** split the accept loop out of `listenTCP` into `serveTCP`, which returns only when the context ends or the listener is closed. Other accept errors are logged and retried with the same 5 ms to 1 s pause as the UDP read loop (`udpRetryMin`/`Max` renamed to `retryMin`/`Max`).
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; the accept and read loop tests also with `-race`; `GOOS=windows go build ./...` and `go vet ./...`; from WSL as Windows binaries, the accept and read loop tests pass.
- **Not verified:** nothing on real decks. The accept error is injected; no real one was provoked. The other `nfs` tests were not rerun on Windows.
- **Next:** deck test on Windows (W5.1).

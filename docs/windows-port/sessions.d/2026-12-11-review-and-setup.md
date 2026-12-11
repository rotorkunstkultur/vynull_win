# 2026-12-11: review and setup

- **Items:** W0.1
- **Did:** reviewed the code for Windows portability; cross-compiled; ran the test suite as Windows binaries from WSL; checked WSL networking options on the dev host (Windows 10 Enterprise 19045, WSL in NAT mode). Chose the native port over WSL or a VM. Set up remotes (`origin` = fork, `upstream` = original), `CLAUDE.md` and this folder.
- **Verified:** Windows build and vet pass; Linux tests pass; Windows tests fail in 5 packages, each failure listed as a roadmap item.
- **Not verified:** nothing has run against real decks on Windows. The Windows "connection reset" behaviour behind W2.1 is expected, not observed.
- **Next:** W0.3 (upstream or fork-only), W0.2 (Windows CI job), then M1 starting with W1.1.

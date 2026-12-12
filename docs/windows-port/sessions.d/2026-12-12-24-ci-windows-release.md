# 2026-12-12: Windows release artefact

- **Items:** W5.4 (#24)
- **Did:** `release.yml` and `nightly.yml` build `windows/amd64` beside the two Linux targets and attach `vynull-…-windows-amd64.zip` (`vynull.exe`, `LICENSE`, `README.md`, `scripts/windows-firewall.ps1`). The nightly's `SHA256SUMS` and provenance attestation cover the zip. Added roadmap row W5.5 (#56, `blocked`) for the README's download instructions.
- **Verified:** Linux `go build`, `go vet`, `go test ./...`, `gofmt -l .`; `GOOS=windows go build ./...`. The nightly build step's script, run locally for the three targets, produced two tarballs and the zip; `SHA256SUMS` over them checks out and the zip holds the four files. Both workflow files parse as YAML.
- **Not verified:** neither workflow has run: no tag, release or dispatch, which is the owner's decision. So the "Done when" (a release carries the zip) is not met, and artefact upload, release attachment and attestation are untried. The release build step was not run locally. `vynull.exe` from the zip was not started; nothing tested on real decks.
- **Next:** the owner cuts a release (`v*` tag) or lets a nightly run, checks for the zip, then closes #24 and unblocks #56. The nightly publishes the zip although the Windows tests are not yet blocking (W3.7).

# Foundation

What this fork is, where it started, and the rules the work follows. Changes rarely; the moving parts are in [roadmap.md](roadmap.md) and [sessions.d/](sessions.d/).

## Goal

`vynull.exe` runs natively on Windows 10/11 and loads tracks onto real decks, with Linux behaviour unchanged.

## Fork

| | |
|---|---|
| Fork | `rotorkunstkultur/vynull_win`, git remote `origin` |
| Original | `vynulldev/vynull`, git remote `upstream` |
| Branched at | `379da3f` (2026-12-11) |
| Licence | GPL-3.0-or-later, as upstream |
| Issues on the fork | enabled; one issue per roadmap row, see [workflow.md](workflow.md) |

## Starting point (2026-12-11)

- `GOOS=windows go build ./...` and `go vet` pass with no changes: no cgo, no build tags, no direct syscalls.
- `GOOS=windows go test ./...` run from WSL: 5 packages fail (root, `api`, `library`, `nfs`, `pdb`); everything passes on Linux.
- Never started against real decks on Windows.
- The one blocker is track loading: paths sent to decks and checked by the NFS server assume `/`.

## Rules

- Linux behaviour must not change; `go test ./...` on Linux stays green.
- Prefer code that is correct on both systems. Use `_windows.go` / `_unix.go` files only where the systems really differ.
- Paths: what goes to a deck, or into the library's stick-style fields, uses `/`. What goes to the operating system uses `filepath`.
- Deck-facing changes (protocol, load path, NFS, analysis output) count as verified only after a test on real hardware, with deck model and firmware recorded in the session file.
- Upstream's conventions apply (`CONTRIBUTING.md`): SPDX header on new source files, commit subjects with a lowercase area prefix (`nfs: …`), commit with `TZ=UTC`, focused changes.
- `CLAUDE.md` and `docs/windows-port/` belong to this fork; leave them out of pull requests to upstream.

## Commands

```bash
make build                      # Linux binary
go test ./...                   # Linux tests
go vet ./... && gofmt -l .      # gofmt must print nothing
GOOS=windows go build -o vynull.exe .
GOOS=windows go test ./...      # from WSL this runs the tests as real Windows binaries
make e2e                        # needs ffmpeg and the DJ Link UDP ports free
```

The Windows test run needs `ffmpeg`, `ffprobe` and `python3` on the Windows PATH.

## Decisions

Record as: date, decision, why.

- 2026-12-12: Fork issues are the work-item tracker, one per roadmap row. Why: parallel sessions need live state that is not a file they all edit.
- 2026-12-12: A session is a branch, a git worktree and a Claude session in an `hc` terminal; at most 2 at once. Why: sessions stay attachable and can be hinted; two keeps rebasing low while `nfs`, `api` and `library` items overlap.
- 2026-12-12: `/conductor` squash-merges into the fork's `main` on its own once CI is green and the codex review is applied. Deck-facing items merge too, but stay open as `needs-hardware` and `merged` until tested on real decks.

Open: roadmap item W0.3 (send fixes upstream, or keep them fork-only).

## Parked

- **WSL2 bridged networking** (`networkingMode=bridged` plus an external Hyper-V switch) would work as a no-code stopgap on the Windows 10 dev host; mirrored mode needs Windows 11. Not pursued while the native port is the goal.

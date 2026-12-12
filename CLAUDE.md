# Vynull (Windows port fork)

Go application that appears on a Pro DJ Link network as a rekordbox laptop or CDJ-USB source and serves a music library to Pioneer decks. This fork ports it to native Windows.

Tracking lives in `docs/windows-port/` and in the fork's issues (`rotorkunstkultur/vynull_win`, one per roadmap row). Sessions run through the commands in `.claude/commands/`; their conventions are in `docs/windows-port/workflow.md`.

1. **Start:** `/open` for the overview, `/start <issue#|W-ID>` to begin an item in its own worktree. A session reads `docs/windows-port/foundation.md` (goal, rules, commands), the issue, and the newest file in `docs/windows-port/sessions.d/`.
2. **Work:** by roadmap ID (`W1.1`, …). Work that is not on the roadmap gets a row and an issue first.
3. **End:** `/end` updates the item's roadmap row, adds the session file and opens the pull request on the fork.

`/harvest` syncs `main` and the worktrees; `/conductor` (under `/loop`) runs up to 2 sessions from issue to merged PR. Every `gh` call names the fork with `-R rotorkunstkultur/vynull_win`; never open issues or PRs on upstream.

An item is `done` only when its "Done when" condition is met. Say so plainly when something is untested on real decks.

## Layout

`main.go`/`config.go` wiring and flags · `device` virtual player and link packets · `dbserver` deck browse/metadata protocol · `nfs` file server and client · `library` tracks, imports · `api` HTTP API and web UI · `analysis` BPM/key/waveforms · `pdb`/`export` USB export · `docs/design` upstream design notes.

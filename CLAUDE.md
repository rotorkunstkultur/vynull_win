# Vynull (Windows port fork)

Go application that appears on a Pro DJ Link network as a rekordbox laptop or CDJ-USB source and serves a music library to Pioneer decks. This fork ports it to native Windows.

Tracking lives in `docs/windows-port/`. Every session:

1. **Start:** read `docs/windows-port/foundation.md` (goal, rules, commands), `docs/windows-port/roadmap.md`, and the newest file in `docs/windows-port/sessions.d/`.
2. **Work:** by roadmap ID (`W1.1`, …). Work that is not on the roadmap gets a row first.
3. **End:** update the roadmap statuses, then add a session file from `docs/windows-port/sessions.d/_template.md`.

An item is `done` only when its "Done when" condition is met. Say so plainly when something is untested on real decks.

## Layout

`main.go`/`config.go` wiring and flags · `device` virtual player and link packets · `dbserver` deck browse/metadata protocol · `nfs` file server and client · `library` tracks, imports · `api` HTTP API and web UI · `analysis` BPM/key/waveforms · `pdb`/`export` USB export · `docs/design` upstream design notes.

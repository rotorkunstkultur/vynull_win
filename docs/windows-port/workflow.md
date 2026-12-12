# Workflow

Conventions shared by the session commands in `.claude/commands/` (`/open`, `/start`, `/apply-review`, `/end`, `/harvest`, `/conductor`). Each command reads this file first.

## Where things are

| Thing | Value |
|---|---|
| Repo for every `gh` call | `-R rotorkunstkultur/vynull_win` (never upstream `vynulldev/vynull`) |
| PR base | `main` on the fork |
| Main checkout | the directory holding `.git/` as a directory (`git worktree list`, first line) |
| Branch | `w/<issue#>-<slug>`, e.g. `w/7-nfs-udp-read-loop` |
| Worktree | `<main checkout>/../wt/<issue#>-<slug>` |
| Session terminal (`hc`) | name `w<issue#>`, label `issue=<n>` |
| Review file | `review.md` in the worktree root, untracked (listed in `.git/info/exclude`) |
| Session file | `docs/windows-port/sessions.d/YYYY-MM-DD-<issue#>-<slug>.md` |

`hc` is herdr-core; run `hc --skill` once per session before using it. If `hc ls` reports that the core listens at another socket, export `HC_SOCKET` with the path the error names and retry.

## Work items

One GitHub issue per roadmap row, titled `W1.1: …`. The issue carries the live state; `roadmap.md` is the overview and changes only inside the PR that finishes the row.

| Label | Meaning |
|---|---|
| `ready` | A session may start it |
| `in-progress` | A session holds it (a slot is taken) |
| `needs-hardware` | Deck-facing. May merge, but the issue stays open until tested on real decks |
| `needs-human` | Waits for a decision or action from a person; no session touches it |
| `blocked` | Cannot proceed; reason in a comment |
| `from-review` | Found by a code review, outside that PR's scope |
| `area:<x>` | Code touched: `nfs`, `api`, `library`, `dbserver`, `pdb`, `root` (`main.go`, `config.go`, other root files), `ci`, `docs` |

New work gets an issue (and a roadmap row with the next free ID in its milestone) before it is started.

## Slots and parallel work

- At most **2** sessions at once. A slot is taken by each open issue labelled `in-progress`.
- Two items may run together only if their `area:` labels are disjoint and neither issue names a file the other names.
- `area:root` and `area:ci` run alone with respect to each other and to anything labelled `needs-hardware`.
- There is no state file. State is read from issue labels, PR status and comments, `git worktree list` and `hc ls`.

## Pull requests

- Title: upstream's commit style, lowercase area prefix (`nfs: …`). Squash-merged.
- Body: `.github/pull_request_template.md`. `Fixes #<n>`; for a `needs-hardware` issue use `Refs #<n>` so the issue stays open, and write "not tested on real decks" under Hardware testing.
- The PR sets its own roadmap row to `done`, or to `merged` when the issue is `needs-hardware`.
- Checks before a PR: `go build ./... && go vet ./... && go test ./...`, `gofmt -l .` prints nothing, `GOOS=windows go build ./...`.

## Review markers

State that must survive between conductor ticks lives in PR comments:

- `<!-- conductor:review N -->` — the conductor ran codex review round N and handed `review.md` to the session.
- `<!-- apply-review:done N -->` — `/apply-review` finished round N (first line of its result table comment).

At most 2 rounds per PR. After that the conductor labels the issue `needs-human` and leaves the PR alone.

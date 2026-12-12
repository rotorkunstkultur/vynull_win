# Windows port

Tracking for the native Windows port. Read in this order:

| File | Holds | Changes |
|---|---|---|
| [foundation.md](foundation.md) | Goal, fork setup, rules, commands, decisions | Rarely |
| [roadmap.md](roadmap.md) | Work items by ID with status and "done when" | When an item's status changes |
| [workflow.md](workflow.md) | Conventions for the session commands: issues, labels, slots, branches, PRs | Rarely |
| [sessions.d/](sessions.d/) | One file per working session | One new file per session |

## Session routine

Run through the commands in `.claude/commands/`:

| Command | Does |
|---|---|
| `/open` | Overview: milestones, issues, PRs, running sessions, suggested next item |
| `/start [issue#\|W-ID]` | Branch, worktree and session for an item; without argument, the one `/open` suggests |
| `/apply-review [file]` | Checks each review finding (default `review.md`): apply, file as issue, or reject |
| `/end` | Checks, roadmap row, session file, push, pull request on the fork |
| `/harvest` | Fetch, fast-forward `main`, rebase idle sessions, hint busy ones, remove merged worktrees |
| `/conductor` | One tick of all of the above for up to 2 sessions, with codex review and merge; run as `/loop /conductor` |

Work is by roadmap ID (`W1.1`, …), each with an issue. Work that is not on the roadmap gets a row and an issue first.

`sessions.d/` holds one fragment per session; fragments are never edited afterwards, so the folder is a plain history of the port.

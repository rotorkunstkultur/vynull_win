# Windows port

Tracking for the native Windows port. Read in this order:

| File | Holds | Changes |
|---|---|---|
| [foundation.md](foundation.md) | Goal, fork setup, rules, commands, decisions | Rarely |
| [roadmap.md](roadmap.md) | Work items by ID with status and "done when" | When an item's status changes |
| [sessions.d/](sessions.d/) | One file per working session | One new file per session |

## Session routine

1. **Start:** read the foundation, the roadmap, and the newest file in `sessions.d/`.
2. **Work:** by roadmap ID (`W1.1`, …). Work that is not on the roadmap gets a row first.
3. **End:** update the status of the items touched, then add a session file copied from [sessions.d/_template.md](sessions.d/_template.md), named `YYYY-MM-DD-short-title.md` (add `-2` for a second session on one day).

`sessions.d/` holds one fragment per session; fragments are never edited afterwards, so the folder is a plain history of the port.

---
description: One conductor tick - harvest, review and merge PRs, fill free session slots. Run as /loop /conductor
---
Read `docs/windows-port/workflow.md`. You coordinate; you do not write product code. One tick does every step once, then stops. Each step must be safe to repeat: read the state first, act only on what is missing.

**1. Harvest.** Do what `/harvest` does.

**2. Open PRs** (`gh pr list -R rotorkunstkultur/vynull_win --state open --json number,headRefName,statusCheckRollup,mergeable,comments`). For each PR from a `w/<n>-…` branch take the first case that applies:

| State | Action |
|---|---|
| Issue is `needs-human` | Skip. |
| Session `w<n>` is `working` | Skip; it is mid-turn. |
| No `conductor:review` marker, or the last `apply-review:done N` pushed fixes and N < 2 and no `conductor:review N+1` yet | In the worktree run `codex review --base origin/main > review.md 2>&1` (allow 10 minutes). Comment `<!-- conductor:review N -->` on the PR. `hc send w<n> "/apply-review"`. If the terminal is gone, start one: `hc run --bg --outlive-parent --name w<n> --label issue=<n> --cwd <worktree> claude "/apply-review"`. |
| `conductor:review N` without `apply-review:done N` | Wait. If the session is idle and `review.md` still exists, send `/apply-review` again once. |
| Checks running | Wait. |
| Checks failed | `gh run view --log-failed` for the failing run; `hc send w<n>` the failing job and the relevant lines, asking for a fix and a push. Second failure on the same job: label the issue `needs-human`. |
| Not mergeable (conflict) | `hc send w<n> "Rebase onto origin/main, resolve conflicts, run the tests, push."` |
| Review round applied with nothing left to apply (or round 2 done), checks green, mergeable | `gh pr merge <pr> -R rotorkunstkultur/vynull_win --squash --delete-branch`. Then: issue without `needs-hardware` closes through `Fixes`; verify, close it if not. Issue with `needs-hardware`: remove `in-progress`, comment "Merged in #<pr>; open until tested on real decks." |
| Round 2 applied and findings were still being fixed | Label the issue `needs-human`, comment why. |

Never merge with red or missing checks, and never merge a PR whose base is not the fork's `main`.

**3. Sessions without a PR.** For each `in-progress` issue with no open PR: `hc get w<n>`. `working` → leave. Idle or blocked → `hc read w<n> --lines 80`; if it waits on a question you can answer from the issue or foundation.md, answer it; otherwise send once "Continue; run /end when the Done-when condition is met, or mark the issue needs-human with the blocker." If that nudge is already on its screen, label the issue `needs-human`. Terminal gone and worktree present → restart it with `claude "/start <n>"` as in `/start` step 3.

**4. Fill slots.** Free slots = 2 − open `in-progress` issues. For each free slot: take the `ready` issue with the lowest milestone, then lowest W-ID, that is compatible with every `in-progress` issue (workflow.md). Start it exactly as `/start <n>` step 3 does. No compatible item → leave the slot empty.

**5. Report.** One table: issue, PR, state, action this tick. Then one line: slots used, `ready` left, `needs-human` count (list them; they are the user's queue).

If there are no `in-progress` issues, no open PRs and nothing startable, say that the conductor is idle and that the loop can end.

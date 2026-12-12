---
description: Start a session on a work item (issue number or W-ID); without argument, pick from /open
argument-hint: "[issue#|W-ID]"
---
Argument: `$ARGUMENTS`

Read `docs/windows-port/workflow.md` first.

**1. Pick the item.** With an argument, resolve it to an issue on the fork (a `W1.1` ID matches the issue title prefix). Without one, do what `/open` does and take its suggested next item; if there is none, say why and stop.

**2. Where am I?** If the current branch is `w/<n>-…` for this issue, skip to step 4.

**3. Prepare (from the main checkout).**
- Refuse, with the reason, if: the issue is closed, `needs-human`, `blocked` or already `in-progress`; both slots are taken; or it is not compatible with a running item.
- `git fetch origin`, then `git worktree add ../wt/<n>-<slug> -b w/<n>-<slug> origin/main` (slug: 2-4 words from the title, lowercase, hyphens).
- Add `review.md` to `.git/info/exclude` if missing.
- `gh issue edit <n> -R rotorkunstkultur/vynull_win --add-label in-progress --remove-label ready`
- Launch the session and report its terminal name; do not do the work in this session:
  `hc run --bg --outlive-parent --name w<n> --label issue=<n> --cwd <worktree> claude "/start <n>"`
  Check `first_message.sent` in the result; if false, `hc read w<n>`, resolve what blocks it, then send `/start <n>`.

**4. Work (inside the worktree).**
- Read `docs/windows-port/foundation.md`, the issue (`gh issue view <n> -R rotorkunstkultur/vynull_win --comments`), its roadmap row, and the newest file in `docs/windows-port/sessions.d/`.
- Do the item, staying inside its `area:` labels. Something needed outside them: open an issue with its area label and `ready` instead of widening the change.
- Follow the rules in foundation.md. Commit as you go (`TZ=UTC`, subject with a lowercase area prefix).
- When the "Done when" condition is met, run `/end` without asking.
- If you cannot finish (a decision is needed, hardware is needed to go on, three failed attempts at the same problem): comment the exact blocker on the issue, add `needs-human`, and stop. Do not open a PR for unfinished work.
- Do not start other agents or sessions.

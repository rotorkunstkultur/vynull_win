---
description: Fetch, fast-forward main, rebase idle sessions, hint busy ones, clear merged worktrees
---
Read `docs/windows-port/workflow.md`. Run from the main checkout (if in a worktree, operate on the main checkout by path).

1. `git fetch --multiple origin upstream --prune`.
2. Main checkout: if it is on `main` and clean, `git merge --ff-only origin/main`. If it is dirty or has diverged, report and leave it.
3. For each worktree under `../wt/`:
   - **Its PR is merged** (`gh pr list -R rotorkunstkultur/vynull_win --head <branch> --state merged`): if the worktree is clean, end its terminal if it is idle (`hc kill w<n>`, only a terminal named `w<n>`), `git worktree remove`, `git branch -D <branch>`. If it has uncommitted or unpushed work, report it and remove nothing.
   - **Already contains `origin/main`:** nothing to do.
   - **Behind, session idle or absent** (`hc get w<n>` status not `working`) **and tree clean:** `git rebase origin/main` in the worktree. On conflict `git rebase --abort` and report the files. On success, if the branch was already pushed, `git push --force-with-lease`.
   - **Behind, session working or tree dirty:** `hc send w<n> "main moved to <short sha> (<subjects of the new commits>). Rebase onto origin/main at your next stop point."` Send this once per new main sha: skip it if `hc read w<n> --lines 200` already shows that sha.
4. Report how many commits `upstream/main` is ahead of `main`. Never merge or rebase upstream here; that is its own work item.

Print a table: worktree, action taken (removed / rebased / hinted / up to date / needs attention), and the sync line.

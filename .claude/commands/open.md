---
description: Overview of the port - milestones, issues, PRs, sessions, slots
---
Read `docs/windows-port/workflow.md`. Then gather, read-only and in parallel where possible:

- `docs/windows-port/roadmap.md`: per milestone, how many rows are `done` / `merged` / open.
- `gh issue list -R rotorkunstkultur/vynull_win --state open --limit 100 --json number,title,labels,milestone`
- `gh pr list -R rotorkunstkultur/vynull_win --state open --json number,title,headRefName,statusCheckRollup,isDraft,mergeable`
- `git worktree list` and `hc ls` (sessions named `w<n>`, with their status).
- `git fetch origin upstream --quiet`, then how far `main` is from `origin/main`, and how far `upstream/main` is ahead of `main`.
- The **Next** line of the newest file in `docs/windows-port/sessions.d/`.

Change nothing. Print, in this order and nothing else:

1. Milestones: one line each, `M1 Track loading 0/4`.
2. Slots: `n/2`, and per running session: issue, branch, terminal status, PR and CI state if any.
3. Issues in four short lists: `in-progress`, `ready` (milestone order), `needs-hardware` (merged, awaiting decks), `needs-human`.
4. Sync: main vs origin, upstream ahead by N.
5. **Suggested next:** the lowest-milestone `ready` issue that is compatible (workflow.md, "Slots and parallel work") with what is running, or why there is none.

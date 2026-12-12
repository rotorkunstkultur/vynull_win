# 2026-12-12: session commands

- **Items:** none (tooling for the port itself)
- **Did:** enabled issues on the fork; created labels, milestones M0–M5 and issues #1–#24, one per open roadmap row; added the Issue column and the `merged` status to the roadmap; wrote `workflow.md` and the commands `/open`, `/start`, `/apply-review`, `/end`, `/harvest`, `/conductor` in `.claude/commands/`; set the fork as `gh`'s default repo.
- **Verified:** issues, labels and milestones exist on the fork; `gh` calls without `-R` no longer reach upstream.
- **Not verified:** none of the six commands has been run yet. The conductor's codex review, session launch through `hc`, and merge path are untested.
- **Next:** run `/open`, then `/start 1` (W0.2, Windows CI job) as the first trial of the flow, `/end` in that session, and one `/conductor` tick by hand before putting it under `/loop`.

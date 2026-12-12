# 2026-12-12: W0.3 fork only (#2)

- **Did:** recorded the decision in foundation.md: fixes stay in the fork. Fixed the fetch command in `/harvest` (`git fetch origin upstream` reads `upstream` as a branch of `origin`).
- **Checked:** `git fetch --multiple origin upstream --prune` fetches both remotes. Docs only, no code.

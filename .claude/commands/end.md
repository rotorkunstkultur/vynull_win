---
description: End the session - checks, roadmap row, session file, push, pull request on the fork
---
Read `docs/windows-port/workflow.md`. This runs inside a session worktree on a branch `w/<n>-…`; if the branch is `main`, say so and stop.

1. **Checks.** `go build ./... && go vet ./... && go test ./...`; `gofmt -l .` must print nothing; `GOOS=windows go build ./...`. On any failure: fix it if it belongs to this item, otherwise report the output and stop. No PR on red.
2. **Done when.** Compare the work with the issue's "Done when". If it is not met, say what is missing and stop (or continue working).
3. **Roadmap.** In `docs/windows-port/roadmap.md` change only this item's row: `done`, or `merged` if the issue is labelled `needs-hardware`.
4. **Session file.** Copy `docs/windows-port/sessions.d/_template.md` to `YYYY-MM-DD-<n>-<slug>.md` and fill it in. "Not verified" must name everything untested on real decks.
5. **Commit and push.** `TZ=UTC git commit`, subject with a lowercase area prefix. `git fetch origin && git rebase origin/main`, rerun the tests if anything was replayed, then `git push -u origin HEAD` (`--force-with-lease` after a rebase of an already pushed branch).
6. **Pull request**, unless one exists for the branch:
   `gh pr create -R rotorkunstkultur/vynull_win --base main --head w/<n>-<slug> --title "<area>: <what>" --body-file <file>`
   Body from `.github/pull_request_template.md`, filled in: what and why, `Fixes #<n>` (`Refs #<n>` if `needs-hardware`), Hardware testing stated truthfully, checklist ticked only where true.
7. Confirm with `gh pr view --json url,baseRepository` that the PR is on the fork, and print the URL and one line on what is unverified.

Leave the worktree in place; `/harvest` removes it after the merge.

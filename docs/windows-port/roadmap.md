# Roadmap

One row per work item. Change the status when it changes. Background and rules are in [foundation.md](foundation.md); what happened when is in [sessions.d/](sessions.d/).

Status values: `todo`, `doing`, `merged`, `done`, `blocked`, `dropped`. An item is `done` only when its "Done when" column is met; `merged` means the code is in `main` but not yet tested on real decks.

The live state of an item (ready, in progress, waiting for a person) is on its issue in the fork; see [workflow.md](workflow.md). A row here changes only in the pull request that finishes it.

## M0: Groundwork

| ID | Issue | Item | Status | Done when |
|---|---|---|---|---|
| W0.1 | – | Remotes: `origin` = fork, `upstream` = original | done | `git remote -v` shows both |
| W0.2 | #1 | CI job on `windows-latest`: build, vet, test (`.github/workflows/ci.yml`) | done | Job runs on every push; failures visible |
| W0.3 | #2 | Decide: send fixes upstream as PRs, or keep fork-only | done | Decision recorded in foundation.md |

## M1: Track loading (the blocker)

| ID | Issue | Item | Status | Done when |
|---|---|---|---|---|
| W1.1 | #3 | Deck-facing track path uses `/` and a sane root on Windows (`dbserver/track.go`, `deckPath`) | merged | Unit test covers `C:\Music\a.mp3` in library mode and under `--music-dir` |
| W1.2 | #4 | NFS export root and traversal check work with Windows paths (`main.go:276`, `nfs/server.go:594-596`, `nfs/mount.go`) | merged | NFS client test mounts and reads a file by Windows path |
| W1.3 | #5 | Library mode across several drives (`C:`, `D:`): decide the export layout: one export, decks get `/C/…`, `/D/…` | merged | Design noted here; test loads from two drives |
| W1.4 | #6 | Stick mode keeps `/` paths (`library` `TestFromPDBCarriesTheExport`) | merged | Test passes on Windows |
| W1.5 | #27 | `pdb`: folder tree recurses without end on Windows drive paths (`pdb/folders.go`) | merged | Unit test builds the tree from `C:\Music\a.mp3` and lists `Music` without a drive-root loop |

## M2: Robustness

| ID | Issue | Item | Status | Done when |
|---|---|---|---|---|
| W2.1 | #7 | NFS UDP read loop must not exit on a non-timeout error (`nfs/server.go:376-385`); confirm Windows "connection reset" behaviour | merged | Loop survives an injected read error; test added |
| W2.2 | #8 | NFS file cache blocks rename/delete of open files (`nfs/server.go:142`) | merged | `TestReadAfterFileReplaced` and the five TempDir-cleanup failures in `nfs` pass |
| W2.3 | #35 | NFS LOOKUP misdecodes one-character and non-BMP names (`nfs/server.go`, `nfsLookup`) | merged | NFS client test looks up a one-character name and a name with a non-BMP character |
| W2.4 | #58 | NFS TCP accept loop stops on any accept error (`nfs/server.go`, `serveTCP`) | merged | Loop survives an injected accept error; test added |

## M3: Windows tests green

| ID | Issue | Item | Status | Done when |
|---|---|---|---|---|
| W3.1 | #9 | `api`: `TestRelinkUpdatesPathIndex`, `TestRelinkTrackFileType` (backslash in test JSON, likely test-only) | done | Pass |
| W3.2 | #10 | `api`: `TestQueuedAnalysisKeepsImportedResult` (test read the BPM before the queue had written it back) | done | Cause known; pass |
| W3.3 | #11 | `api`: `TestCueAPIFailedDiskWritesAreNotAcknowledgedAndExplicitRetryWorks` (untriaged) | done | Cause known; pass or skipped on Windows with reason |
| W3.4 | #12 | `api`: `TestDirSizeMeasuredInBackground` (untriaged) | done | Cause known; pass |
| W3.5 | #13 | root: `TestLoggingThroughDlog` (path separator in allowlist) and the `playlists: save` temp-path errors | done | Pass, no error lines |
| W3.6 | #14 | `pdb`: `TestPrepareUSBLayoutKeepsCollidingNamesApart` (case-insensitive filesystem) | done | Pass |
| W3.7 | #25 | CI: Windows test step fails the job (remove `continue-on-error` in `.github/workflows/ci.yml`) | done | A failing Windows test makes the `windows` job red |

## M4: Features and usability

| ID | Issue | Item | Status | Done when |
|---|---|---|---|---|
| W4.1 | #15 | Python helper venv uses `Scripts\python.exe` and `python` on Windows (`library/import_masterdb.go:510-560`) | merged | `TestHelperDepsInVenv`, `TestHelperReusesExistingVenv` pass; a real `master.db` imports |
| W4.2 | #16 | File browser offers drives as roots (`api/fs.go:57`) | done | Web UI "add files" can reach `D:\` without `--browse-root` |
| W4.3 | #17 | USB export does not default to symlinks on Windows (`pdb/writer.go:1482`) | done | Export to a stick works without Developer Mode |
| W4.4 | #18 | `--interface` usability: Windows adapter names ("Ethernet 3"), list adapters on error | done | Wrong name prints the available ones |
| W4.5 | #19 | Rekordbox import keeps `C:/…` paths usable when the files are local | merged | Imported library plays without relinking |
| W4.6 | #20 | README: Windows section (ffmpeg, firewall rules for the link, NFS and dbserver ports, CDJ mode needs no port-111 workaround) | done | Section merged |
| W4.7 | #44 | USB export options still offer symlinks on Windows (flag help, README, web UI) | done | None of them promises symlinks on Windows |
| W4.8 | #46 | `--browse-root` help names the Windows default roots (`config.go`) | done | `-help` describes each system's defaults correctly |
| W4.9 | #49 | Unquoted `--interface` name with spaces silently picks another adapter (`config.go`) | done | Leftover arguments are an error that says to quote the name |
| W4.10 | #71 | Traktor import with a path remap duplicates tracks on re-import (also rekordbox XML and `master.db`) | done | Test imports the same NML twice with a remap and gets the same track IDs |
| W4.11 | #64 | Traktor import does not understand Open Key values (`8m`, `1d`) | done | Test imports Open Key values and gets the right key |
| W4.12 | #65 | Remap and dedup ignore case in Windows drive paths (`library/index.go`, `pathKey`) | done | Test matches a drive path in another casing for remap and dedup |
| W4.13 | #66 | Traktor smart playlists import as empty playlists (`library/import_traktor.go`) | done | A smart list is either evaluated or reported as skipped; test added |
| W4.14 | #72 | Tracks outside `--music-dir` are not flagged and do not load (`library/served.go`) | merged | Such a track is flagged as unservable; test added |
| W4.15 | #73 | Tracks on UNC shares cannot be served and are not flagged (`library/served.go`) | merged | A UNC track is served, or flagged as unservable; test added |
| W4.16 | #67 | A quoted import path from Explorer's "Copy as path" is not found (`api/imports.go`) | done | Test imports a quoted path |
| W4.17 | #68 | Find Traktor's `collection.nml` automatically (`api/import_detect.go`) | done | The dialog offers the newest collection.nml on Windows |
| W4.18 | #69 | Traktor import drops external volume names from Mac collections (`library/import_traktor.go`) | done | Test imports a Mac-style external volume path |
| W4.19 | #70 | Traktor grid markers are ignored (`library/import_traktor.go`, `analysis/librarygrid.go`) | merged | An imported grid marker sets the track's beat grid; test added |
| W4.23 | #82 | Web import summary does not list skipped Traktor smart playlists (`api/web/js/smart-playlists.js`) | done | The summary after an import says which smart playlists were skipped |

## M5: Hardware validation and release

| ID | Issue | Item | Status | Done when |
|---|---|---|---|---|
| W5.1 | #21 | Rekordbox mode on real decks: announce, browse, load, play, cues, waveforms | todo | Deck model + firmware recorded in the session file |
| W5.2 | #22 | CDJ mode (UDP 111) on real decks | todo | Same |
| W5.3 | #23 | Windows Firewall: first-run behaviour and the exact rules needed | merged | Documented in README |
| W5.4 | #24 | `windows/amd64` artefact in `release.yml` and `nightly.yml` | merged | A release carries `vynull-…-windows-amd64.zip` |
| W5.5 | #56 | README: download the Windows zip | blocked | The README describes downloading the Windows zip |

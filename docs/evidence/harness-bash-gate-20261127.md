# Bash deletion gate: repair and review fixes, 2026-11-27

Local record. By the owner's rule of 2026-11-21 this file stays out of the
public tree: it is untracked on disk and not part of any commit.

Labels: `checked` = run or read in the session that wrote the line.
`reported` = stated by another party. `inferred` = concluded from evidence.

## Owner outcome

Reported, quoted by the first brief: "repair your own harness by loosening the
restrictions to match the user selected modes". Reviewed and re-scoped by the
second brief: the loosening had overshot into every mode.

## What was wrong

A yolo session could not run ordinary commands. Four classifier rules refused
them, and on macOS the approval service cannot run at all, so every gated
command ended in the "start the administrator-owned approval service" error.

| Command the session sent | Cause on the installed release | Change |
|---|---|---|
| `git -C <repo> status --short`, `git -C <repo> add net.py` | Any option before the subcommand failed closed | Options are stepped over before a built-in subcommand |
| `cd <repo> && echo test > b.txt` | Any `cd` made later relative paths unprovable | A literal `cd` on the left of `&&` proves the directory |
| `rm /tmp/gap_verdicts.py`, `rm -r /tmp/gaptest-repo` | Every `rm` is permanent deletion | Unchanged. Under yolo the gate steps aside |
| `mkdir -p /tmp/quarantine-gap-fixtures && mv <4 items> …/` | The destination did not exist while the command was read | A directory the command creates is usable for the rest of the command |

## The two scope decisions

1. **Effect decides; the mode gates.** The classifier never looks at the
   permission mode: an `rm` is a removal with or without `-f`. The first commit
   (`90b47c8`) had reclassified unforced `rm` as harmless in every mode; commit
   `99e8e09` restored it.
2. **The mode authorizes; the transport never does.** Under yolo the gate steps
   aside and notes it. In every other mode both confirmations stand, and where
   the approval service cannot run the denial names quarantine. The first
   commit stepped aside in every mode wherever the transport was unsupported.

For this gate yolo is every selection that runs without permission prompts:
`--yolo`, `/yolo`, `ctrl+y`, "Never Ask", `--dangerously-skip-permissions`,
`--permission-mode auto`, and the `yolo` permission mode. Manual, `default` and
`plan` keep asking. `permission.Yolo` is the one definition.

## Review fixes: issue, file, fix, test

Checked: every test in the last column fails on `90b47c8`, or on `90b47c8`
with only the compile-time plumbing added for the gate, except four that are
not meant to. `TestCreatedDirectoryNeedsTheCommandsOwnScope` passes there as
well: it guards fix E's own refactor and fails when the nested-scope check is
removed. `TestRootCommandOwnsTheTerminalWhileItRuns` tests a function that did
not exist. `TestGateLeavesNoNoteForCommandsItNeverChecks` is fix P's rewrite.
Fix O is a lint finding.

| # | Issue | File | Fix | Test |
|---|---|---|---|---|
| A | git options let an alias through (`git -c alias.erase='!rm -f x' erase`) | `deletionguard/classify.go` `git`, `gitSubcommand`, `gitConfigDispatches` | Options are stepped over only before a built-in subcommand; `-c`/`--config-env` settings with `alias.`, `include.`, `includeIf.`, `core.hooksPath`, `core.fsmonitor`, or an unreadable value fail closed; `--exec-path` dropped | `TestGitOptionsNeedABuiltInSubcommand` |
| B | `pushd` and `popd` were not treated as directory changes | `classify.go` `call`, `command` | Modeled like a hidden `cd` | `TestUnprovenDirectoryChangesStayGated` |
| C | `! cd tree && rm -f a` took the cd as proof | `classify.go` `statement` | A negated left side clears the proof | same, `TestDeletionDirectoryProofClassification` |
| D | `eval` did not empty the caller's directory | `classify.go` `call`, `command` | `directoryOpaque` empties it after `eval` and wrapped directory changes | same |
| E | A group's first statement and a subshell lost the incoming proof | `classify.go` `statementList`, `localDirectoryStatements` | First statement inherits; a subshell may prove its own; `nested` keeps nested `mkdir` and `ln` from vouching | `TestDirectoryProofInGroupsAndSubshells`, `TestCreatedDirectoryNeedsTheCommandsOwnScope` |
| F | A redirect onto a file an earlier move placed looked harmless | `classify.go` `redirect` | Overlap with `movePaths` is unresolved | `TestRedirectOntoAnEarlierMoveIsUnresolved` |
| G | `ln -s ../dest link && mv ../a link/` was quarantine even with a file behind the link | `classify.go` `destination`, `makeLinks`, `move`, `copy` | A destination that is a link is followed only when this command created it from a literal target | `TestSymlinkDestinations` |
| H | Comments named the wrong side of `&&`, misdescribed `changedDir` and `--bare` | `classify.go`, `classify_directory_proof_test.go` | Reworded | none, comments |
| I | `makeDirectories` assumption unstated | `classify.go` | Comment on `createdDirectories` | none |
| J | The transport, not the mode, decided the step-aside | `agent/deletion_guard.go` `Run` | Mode read per call; overlap refusal moved after it | `TestDestructiveCommandFollowsTheSelectedMode`, `TestParallelOverlapRefusalFollowsTheSelectedMode`, `TestGateReadsTheSelectedModeOnEveryCall`, `TestDeletionGuardWiredThroughCoordinatorTools` |
| K | The note printed whole commands | `deletion_guard.go` `noteSkippedDeletionCheck` | Session, tool call and a count only | `TestSkippedCheckNoteCarriesNoCommandText`, `TestSkippedCheckNoteCountsTheCommandsOfAParallelCall` |
| L | Note routed on "stderr is a terminal" | `deletion_guard.go`, `event/terminal.go`, `cmd/run.go` | Routed on terminal ownership, which the root command publishes | `TestSkippedCheckNoteGoesToTheLogWhileTheTerminalUIOwnsTheTerminal`, `TestSkippedCheckNoteReachesProcessStderrWithoutTheTerminalUI`, `TestRootCommandOwnsTheTerminalWhileItRuns` |
| M | Wrapper comment described the old behavior | `deletion_guard.go` | Rewritten | none |
| N | Transport probe ran on every gated call | `deletionguard/guard.go` | `sync.Once` per guard | `TestUnsupportedTransportIsReadOncePerGuard` |
| O | CI: `tparallel` in golangci-lint | `classify_repro_test.go` | Subtests call `t.Parallel()` | golangci-lint 2.6.2, 0 issues |
| P | Test used the real `/tmp` | `deletion_authority_transport_denial_test.go` | `t.TempDir()` | `TestGateLeavesNoNoteForCommandsItNeverChecks` |
| Q | Private address literal in a public repo | same | `192.0.2.10` | replay test |
| R | Missing boundary tests | `classify_repro_test.go` | Added | `TestRemovalIsAlwaysClassifiedAsDeletion` and the tests above |
| S | Evidence doc in the public tree | this file | `git rm --cached`; stays local | `git ls-tree` |
| T | Public text promised confirmations that yolo now skips | `docs/reference/deletion-approval-authority.md`, `cmd/root.go`, `cmd/compatibility.go`, `commands/builtin.go` | Mode-scoped wording; scope decisions recorded | none, text |

## What G changes that was pinned before

A move or copy whose destination is an existing symbolic link is now unresolved
in the modes that ask. Three earlier tests pinned exact classification there;
they now pin the refusal: `TestDeletionMoveSymlinkAndDuplicateDestinations`,
`TestDeletionCopyDestinationSemantics`, and `TestMoveRecoveryRefusesASymlinkDestination`
(was `…ReplacesSymlinkEntryWithoutChangingReferent`). The recovery branch for a
move that replaces a symlink entry is no longer reached from the classifier.

## Verification on `99e8e09`

All run from `floyd-go`, checked:

- `go build ./...` exit 0; `go vet ./...` exit 0.
- `go test -count=1 ./internal/...`: 117 packages `ok`, 0 fail.
- `go test -race`: deletionguard, approvalauthority, permission, event and the
  agent gate tests, all `ok`.
- golangci-lint 2.6.2 built with Go 1.26.6, `--new-from-rev=origin/main`:
  0 issues (1 on `90b47c8`).
- `gofumpt -l` on touched files: only `internal/agent/coordinator.go`, which
  already failed on `90b47c8` for an unrelated struct literal.
- `go mod tidy -diff`: clean. gitleaks on the staged change: no leaks.
- Not run: golangci-lint on Linux, the live terminal interface, a release.

Source identity at `99e8e09` (SHA-256, first 16 hex): `classify.go`
`d6443d8ecfca32fa`, `guard.go` `830db0a4c23127ae`, `agent/deletion_guard.go`
`07862aeebf2e8965`, `permission/mode.go` `0495dc9eb71b899a`,
`event/terminal.go` `230ef1ebdf1c7e83`.

## Not done

- Nothing pushed. The remote tip of `fix/bash-deletion-gate-mode-match` is
  `90b47c8`.
- No release, no restart. The installed `2026.11.22` still has the old gate.
- `docs/MEGAFLOYD_SSOT.md`, `internal/config/provider.go`,
  `curated_models*.go` and `.quarantine/` untouched, as instructed.
- The commit message names the test path as `./internal...`; the command run
  was `go test ./internal/...`.

## Backups

Pre-repair copies of the files that were not cleanly tracked at the time:
`.quarantine/harness-fix-bak-20261127T213551Z/`, with `MANIFEST.txt`.

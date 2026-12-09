# SSOT — MEGAFLOYD

Single source of truth for the megafloyd project. Owner-ratified 2026-10-18.
This file supersedes all prior planning documents in this repo
(`task_plan.md`, `PLAN.md`, `HANDOFF.md`, `progress.md`, `findings.md` are
historical, non-binding, and kept only as reference).

## Session-start update protocol — [OWNER-DIRECTIVE 2026-11-22]

This section is binding on every agent session that opens MEGAFLOYD. Its
purpose is to keep this file a source of truth rather than a museum: verify the
present, preserve the past, and never present stale data as current. An explicit
owner instruction overrides any step here; record the override and its date.

### 1. Read and timestamp

1. Read this file in full before relying on any status claim.
2. Generate the session timestamp; do not type it from memory:

```sh
TZ=America/Indiana/Indianapolis date '+%Y-%m-%d %H:%M:%S %Z (%z)'
```

All times in this file are **America/Indiana/Indianapolis** (EST UTC−05:00 in
winter, EDT UTC−04:00 in summer; DST observed) unless the row says UTC. Record
the offset, not just the abbreviation.

### 2. Verify by code review, not by trust

Run the smallest set that covers the claims you are about to rely on or change.
At minimum:

| Check | Command or evidence | What it proves |
|---|---|---|
| Host and path | `hostname`, `pwd`, `sw_vers -productVersion` | which machine and project root |
| Git identity | `git remote -v`, `git status -sb`, `git log -1 --date=iso`, `git fetch origin --prune` | branch, HEAD, clean/dirty, remote, current main |
| Installed release | `readlink current`, `./current/bin/megafloyd --version`, `install-receipt.json` | what is installed on disk |
| Release provenance | `current/release.json` → `source.commit`, `source.dirty`, `components.go.toolchain` | which source the installed build came from |
| Source facts | `floyd-go/go.mod`, `floyd-code/package.json` | module and version floors |
| Behavior claims | open the implementing file and cite `path:line` | that the code does what the claim says |
| Build and tests | the affected package's `go build` / `go test`; the relevant CI run | only the scope actually exercised |
| Fleet access | environment-ecosystem briefing, `health_check`, `acknowledge_environment` | current onboarding and live reachability |

A green test, an old status-log line, or a file's existence does not prove a
behavior claim. Read the code that implements it and name the file. Label every
statement `checked`, `reported`, `inferred`, or `unknown`.

### 3. Prune stale data

- A present-tense claim contradicted by today's evidence is corrected in place
  or marked **Superseded** with the date and the replacement fact.
- Dated history is not deleted. Leave it in §6 marked historical, or move a
  summary into the changelog with its original date.
- Do not silently rewrite an owner directive. If the owner changes one, quote
  the new instruction, date it, and mark the old one superseded.
- A stale document outside this file (README, HANDOFF, an external room file)
  gets a row in the stale-data register; do not treat it as current.
- Never invent a timestamp, a test result, an installation, or a running
  process.

### 4. Append the changelog

Every SSOT edit appends one row to the changelog at the end of this file. Do not
rewrite prior rows; correct a prior row with a new row. Each row contains the
local timestamp with offset, host, actor, change, prior version, evidence, and
invalidators.

### 5. Preserve the prior version

Before editing, confirm the current bytes are recoverable. A clean git commit of
the current file is sufficient; otherwise copy it to a dated project-local
`.quarantine/` or backup and record the path. The prior version of this revision
is commit `2ea8718` (2026-11-20 19:00:42 EST), pre-edit SHA-256
`5b9fc8143ea05da90dcdb76af66be5a841f04e03ed2b6bf3d4190f9f6b9f492a`.

## 0. Provenance and law-making (OWNER-DIRECTIVE 2026-10-19)

Every rule in this file carries a tag:
- **[OWNER-DIRECTIVE]** — the owner said it, in conversation, and it was
  written down as law. Nothing becomes this tag silently; if there is any
  chance of drift, the agent ASKS before writing it, regardless of any
  "don't ask questions" instruction. This overrides all other rules.
- **[AGENT-PROPOSAL]** — the agent's engineering or process choice. Never
  constrains the product. The owner may strike or change any of these at
  any time without notice; the agent adapts.
Passing conversation does NOT become law. If the agent is unsure whether
something the owner said is a directive or a remark, it asks. Clear
separation between owner intent and agent implementation is mandatory.

## Current verified snapshot — 2026-11-22 23:57 EST (2026-11-23 04:57 UTC)

**This snapshot supersedes every present-tense status claim below and in the
older README/HANDOFF.** It records only what was checked in the session that
added the protocol above. Anything not re-checked here keeps its original date
and is not upgraded.

**Superseded in part 2026-11-28 (EST −0500):** the Installed release, Installed
provenance, Runtime state, Release gap and Git rows, and the first two open
items. The replacement facts are in "2026-11-28 — Default models, subagent model
and the model list" below; every other row keeps its 2026-11-22 date.

| Field | Verified value | Class | Evidence |
|---|---|---|---|
| Product | `megafloyd`: a severed Crush fork for the internal Legacy AI fleet, not for redistribution | owner directive | §1 |
| Host | `Mac-mini.local`, macOS `27.3`, account `floyd`, project root `/Volumes/SanDisk1Tb/MEGAFLOYD` | checked | `hostname`, `sw_vers -productVersion`, `pwd`, 2026-11-22 23:52 EST |
| SSOT location | canonical `docs/MEGAFLOYD_SSOT.md`; root `SSOT.md` is a relative symlink to it; pre-edit SHA-256 `5b9fc814…` | checked | `ls -la SSOT.md`, `shasum -a 256` |
| Git | remote `https://github.com/CaptainPhantasy/MEGAFLOYD.git`; branch `fix/model-defaults-subagents-configured-providers` (tracks `origin/fix/model-defaults-subagents-configured-providers`); HEAD `a2f413d`; tree dirty (`docs/MEGAFLOYD_SSOT.md` modified) | checked | `git remote -v`, `git status -sb`, `git log -1` 2026-12-06 |
| Main | `origin/main` at `3f36180` (2026-12-03); local branch HEAD `a2f413d` is 4 commits ahead of `origin/main`; the local branch tracks its own origin remote | checked | `git fetch origin --prune`, `git rev-list --count origin/main..HEAD` 2026-12-06 |
| Installed release | **SUPERSEDED 2026-12-06**: installed release is `2026.11.28-megafloyd-20261128T065434Z` (`current -> releases/2026.11.28-megafloyd-20261128T065434Z`); wrapper reports `MegaFloyd version 2026.11.28`. Prior claim: `2026.11.22` | checked | `readlink current`, `./current/bin/megafloyd --version`, `install-receipt.json` 2026-12-06 |
| Installed provenance | **SUPERSEDED 2026-12-06**: source commit `08e0397`, dirty `false`, built `2026-11-28T06:55:41Z`, target `darwin-arm64`, Go toolchain `go1.25.7`, binary SHA-256 `aafbb827…`. Prior claim: `010a141` / `ecf92d7c…` | checked | `current/release.json` 2026-12-06 |
| Runtime state | `runtime_restarted: false` in the install receipt; the running process was not verified, so "installed" is not "running" | checked field / unknown running state | `install-receipt.json` |
| Release gap | **SUPERSEDED 2026-12-06**: installed source `08e0397` now contains PR #26 (media restart recovery); the gap described for `010a141` against `ff0dd0c` no longer describes the installed build | checked | `current/release.json`, `git log` 2026-12-06 |
| Go source | module `github.com/legacy-ai/floyd`, `go 1.26.6`; local toolchain is now `go1.26.6 darwin/arm64` (was `go1.25.7`) | checked | `floyd-go/go.mod`, `go version` 2026-12-06 |
| Build | `go build ./...` exited 0 on HEAD `96bac41` (tree identical to main `ff0dd0c`) | checked | 2026-11-22 23:56 EST |
| Tests | `TestBuildToolsRegistersCompleteToolSet`, `TestPortedAgentToolCount`, and `TestBuildToolsHasNoDuplicateNames` PASS in `./internal/agent` | checked | `go test -run ... -count=1 -v` |
| Agent tools | 20 ported tools, asserted by the passing count test and by `coordinator_tools_test.go` | checked | test output and code read |
| UI anchor | `floyd-go/internal/ui/chat/references.go` (1,922 bytes, SHA-256 `4bb8ee20…`) renders the Find References tool with `tools.ReferencesParams` and the "Find References" header | checked | file read 2026-11-22 |
| TypeScript half | `@legacy-ai/monorepo` `0.1.1`, package manager `pnpm@10.33.0`; not rebuilt this session | checked version / build not run | `floyd-code/package.json` |
| Donor | `/Volumes/Storage/floyd` on branch `v6-canonical`, read-only | checked | `git -C /Volumes/Storage/floyd branch --show-current` |
| Fleet onboarding | receipt `harness=opencode passed=yes` at `2026-11-23T04:53:23Z`; re-acknowledged at `2026-11-23T04:55:06.229Z`; snapshot `snapshot-3c683643f64694c7`; content hash `6fc1a149…`; 8 briefing items, all `VERIFIED_CRITICAL`; gateway `2.0.0`; node `v26.13.1`; health reachable; 50 pending-critical, non-blocking | checked | `onboard-check.py`, gateway calls |
| Fleet broker | primary `mcp-secret-broker.service` inactive; standby `mcp-secret-broker-standby.service` active since `2026-12-04 06:29:42 UTC` (watchdog promotion; prior note said 2026-11-19 09:08:06 UTC); `127.0.0.1:9717` and `100.78.109.105:9717` both listening; `/health` returns `ok: true` (200 probed from mac-mini) | checked | `systemctl is-active`, `systemctl show -p ActiveEnterTimestamp`, `ss -ltn` 2026-12-06 |
| CI | PR #26 `cloud-ci` and CodeQL succeeded; the push-to-main `cloud-ci` run `45112649550` completed successfully at `2026-11-23T04:56:54Z` | checked at 2026-11-22 23:59 EST | `gh run list`, `gh run view` |

### Stale-data register (checked 2026-11-22)

| Document | Stale claim | Current verified fact | Disposition |
|---|---|---|---|
| `README.md` (2026-10-16) | "Work-in-progress merger… scratch project"; "P2–P5 not started" | Waves 1–4 are complete; releases through 2026.11.22 are installed | Historical; update when the README is next touched |
| `HANDOFF.md` (2026-10-16) | Folder `/Users/floyd/MEGAFLOYD`; "Nothing is packaged"; `FLOYD.md` sits in the root | Project root is `/Volumes/SanDisk1Tb/MEGAFLOYD`; releases are packaged and installed; `FLOYD.md` was retired by PR #21 | Historical; do not rely on it |
| §4 build waves | "Wave 2 … RUNNING" | All four waves are complete; the ported tool count was later locked at 20 | Corrected in place 2026-11-22 |
| §6, 2026-11-20 entry | Installed `2026.11.11` still embeds the Nov 15 hand-patched media binary | Installed release is `2026.11.22` from source `010a141`; runtime restart not verified | Historical; see the snapshot above |
| Room `AGENTS.md` §3 reach (2026-11-15) | Tailnet listener `100.78.109.105:9717` is gone | **RESOLVED 2026-12-06**: the listener is up and `/health` returns 200 from mac-mini; the room file's Reach paragraph was corrected in place (with dated backups, mode 674 preserved) and two change-log entries were added | Done; see the 2026-12-06 changelog line |

### Open items from this snapshot

- [ ] Build and install a release from current main `ff0dd0c` or later. The installed `2026.11.22` is from `010a141` and predates PR #26.
- [ ] Restart the runtime and verify the real user flow. The install receipt says `runtime_restarted: false`; the version wrapper is not proof that the running process uses this build.
- [ ] Verify the four-image batch and reopening the bricked session, both listed as "not verified" in `docs/handoffs/2026-11-15-media-session-bricking.md`.
- [ ] Investigate the two-engines-on-one-database observation from the same handoff.
- [ ] Update or archive the stale root `README.md` and `HANDOFF.md`.
- [ ] Room owner: correct the room `AGENTS.md` reach and unit state.
- [ ] Owner decision on the Bash gate repair of 2026-11-27 (source only, not
  released): as the repair brief specifies, plain `rm` and `rm -r` are no
  longer gated in any permission mode, and the gate steps aside where the
  approval service cannot run (macOS). §5.1 reads "Never weaken permission
  checks". Confirm or narrow before the next release. Details:
  [evidence](evidence/harness-bash-gate-20261127.md).

## 1. Product definition ([OWNER-DIRECTIVE] — owner's words, binding)

- One new entity, launched as **`megafloyd`**. Its own command, its own home
  dir (`~/.megafloyd`), its own package. Replaces nothing — `floyd-v6`,
  `superfloyd`, `ff`, and every existing command stay untouched.
- The most modern chassis carrying **all features from every verified
  instance**, with the **superfloyd v5.3 intelligence layer** as its mind.
- Installs on owner's machines AND in a cloud VM / GitHub Codespace.
  Operable from a phone on cell signal alone, working on GitHub repos, with
  **zero dependence on home machines, home network, or home power** (rural
  outages are the driving constraint).
- No upstream connection: this is a severed Crush fork. Never fetch, pull, or
  push any charmbracelet remote. Never redistribute (FSL-1.1-MIT, internal
  Legacy AI fleet only).

## 2. Canonical sources

| Role | Source | Status |
|---|---|---|
| Chassis (host) | `floyd-go/` in this repo (Crush v0.92.0 rebrand, go 1.26) | builds clean, VERIFIED |
| Intelligence layer donor | `/Volumes/Storage/floyd` (v5.3 superfloyd, branch v6-canonical) | read-only |
| Remote | `github.com/CaptainPhantasy/MEGAFLOYD` (private) | only remote, ever |
| Rejected donors | STABLE MCP copy, floyd-main, floyd-next, v5 backups, .codex-tmp, Floyd_Code-3.7, GO2TUI copy | superseded |

## 3. Expected feature list (owner-ratified)

### A. Chassis features (already in floyd-go v0.92 — keep, do not break)
1. Bubble Tea v2 TUI with command palette (ctrl+p), themes, fuzzy filter
2. Multi-provider LLMs: Anthropic, OpenAI, Gemini, Bedrock, Copilot, Hyper,
   MiniMax, Vercel, OpenAI/Anthropic-compatible endpoints
3. Client/server split: `serve` mode (Unix socket/TCP), multi-client
   workspaces sharing sessions/permissions/LSP/MCP, SSE events
4. Claude Code-compatible hooks engine (PreToolUse), hook-gated tools
5. MCP client integration; LSP client manager with diagnostics/references
6. Agent Skills open standard (SKILL.md discovery)
7. floydrc bash config + floyd.json; config-as-service
8. SQLite session persistence; permission allow/deny lists; yolo mode
9. Vision: clipboard image paste, file picker, drag-drop, LM Studio vision
   discovery, model-gated image delivery, Kitty/block terminal rendering
10. Background shell jobs (job_output/job_kill)
11. Telemetry OFF by default (opt-in via MEGAFLOYD_POSTHOG_KEY; upstream
    PostHog key already stripped)

### B. Intelligence layer (ported from superfloyd v5.3 — waves 1-3)
12. Ralph self-correction loop (+ ralph install/status/cancel commands)
13. Swarm coordinator (multi-agent dispatch)
14. Ghost-text user-voice suggestions while typing
15. Prompt stash
16. Token budget guardrails + token telemetry
17. Agent prompt cache; context assembly; model selector; summarizer
18. Workflow engine (definitions, steps, checkpoints)
19. Plugins system + extensibility libraries (agents/skills/plugins dialogs)
20. Agent library loader; skills runtime
21. Session fork; permission profiles; file write tracker
22. Paranoia (prompt-injection defenses); validation; error formatter
23. 20 agent tools (corrected 2026-10-19; registry.go, selfheal.go, progress.go are helper files, not tools; vision was already registered): apply_patch, query_floyd_archive, complexity_estimator,
    context_status, failure_mode_enumerator, get_active_diff, lab,
    list_symbols, manage_scratchpad, mcp_task_status, parallel_bash,
    project_map, refactor_blueprint, smart_replace, symbol_index,
    transcript_export, vision, workflow
24. Superfloyd resilience + scoreboard commands; doctor; ai/prompt commands;
    codebase analysis CLI
25. UI extras: config audit dialog, MCP dialog, rename session, diffview
    chroma syntax, terminal component/session, prompt usage display
26. Node MCP bridges wired as config: room, steer, supercache, terminal
27. [OWNER-DIRECTIVE 2026-10-19] Output-simplification engine: the agent is
    forced to simplify every output — short lines, plain words, decision
    first, at-a-glance readable on a phone. Not because the owner is
    non-technical; because he runs many sessions and his cognitive
    bandwidth must not be spent decoding prose or buzzwords. Never make him
    ask for a repeat.

### C. Packaging & delivery (wave 4)
28. `megafloyd` launcher binary + own home dir; MEGAFLOYD_* env namespace;
    zero collision with existing floyd commands
29. Local builds: macOS arm64 (+ amd64), linux amd64/arm64
30. Cloud install: one-command script + devcontainer for Codespace/VM
31. Phone-reachable surface served from the cloud instance (web front over
    serve mode; exact surface chosen by code evidence in wave 4)
32. MCP room endpoint in config: public URL when cloud, tailnet URL at home
    (public endpoint published by owner under floydslabs.com)
33. FLOYD.md identity + workethic loaded at startup; memory checkpoint files
34. Auth-server identity: megafloyd authenticates against the owner's auth
    server (the f7 model, inference-hosted OAuth) — not raw local API keys
35. Admin plane: invite + accept new users, grant/revoke access to company
    tools and models (owner-attested; verify console in wave 4)
36. Company tools + models access control inherited by cloud and phone
    sessions — sign in from a Codespace exactly like at home

### D. Command surface [OWNER-DIRECTIVE 2026-10-19]

Owner directive: slash-command system modeled on the floyd7 harness method;
superfloyd tools are FIRST autonomous registry tools, slash aliases optional;
extensible via /skill:<name> and /plugin:<command>. The full extracted
command name lists (43 floyd7 commands, superfloyd aliases, CLI subcommands)
are staged in PROPOSALS.md as P6 awaiting line-item confirmation.

1. Modern core (modeled on the floyd7 harness, TS v2.0.2 — the ideal):
   /yolo /auto /permission /settings /plan /model /secondary-model /effort
   /provider /help /new /sessions /tasks /mcp /plugins /add-dir /experiments
   /reload /reload-tui /compact /init /fork /title /usage /status /undo
   /editor /theme /login /logout /export-md /export-debug-zip /copy /exit
   /version /swarm /goal /btw /web /remote-control /desktop /feedback
2. Superfloyd intelligence shortcuts — NOTE: every item below is FIRST a
   built-in agent tool registered in the tool registry with its description
   file (model-invoked, autonomous — SSOT rule 0). The slash is only an
   optional manual alias for the owner: /ralph /ralph-status /ralph-cancel
   /selfheal /parallel-bash /workflow /project-map /symbol-index
   /transcript-export /archive-query /scratchpad /context-status /budget
   /scoreboard /doctor /prompt /ai /stash /ghost /vision /lab /resilience
3. Extensible: /skill:<name>, /<plugin>:<command>, user markdown commands,
   MCP prompts.

CLI subcommands: run (default TUI), serve, login, logout, models, projects,
schema, stats, logs, session, update-providers, ai, codebase, doctor, exec,
fileops, prompt, scoreboard, resilience.

Implementation notes: group 1 names register as true slash commands in the Go
chassis (many already exist as palette actions; /goal /tower-class /btw /web
/remote-control need new server-side work in wave 4). Group 2 arrives with
waves 2–3 and gets registered in the command registry. Group 3 uses the
chassis markdown-command + skills + MCP-prompt loaders.


## 4. Build waves (agent process — changeable, not law)

- Wave 1 — leaf/utility packages (19 files): DONE, merged to main
- Wave 2 — agent layer: ralph, 21 tools, workflow, plugins, extensibility:
  DONE, merged 2026-10-19 (historical; see §6). The registered ported tool
  count was later locked at 20.
- Wave 3 — UI dialogs + cmd commands
- Wave 4 — integration wiring + megafloyd packaging + cloud path
- Gate between waves: `go build ./...`, `go test -race ./internal/...`,
  `gofumpt`, commit per package cluster. No wave starts before the prior
  wave merges to main.

## 5. Owner directives

0. [OWNER-DIRECTIVE 2026-10-19] Tools are agent-autonomous by default: every
   ported tool registers in the agent tool registry with its description
   file, so the model decides when to use it. Slash commands are manual
   overrides for the owner — never the primary interface.
1. [OWNER-DIRECTIVE — safety] Donor repos are read-only. Never weaken
   permission checks. Never commit secrets or credentials.
2. [OWNER-DIRECTIVE] No upstream connection: never fetch, pull, or push any
   charmbracelet remote; never redistribute.
3. [OWNER-DIRECTIVE 2026-10-19] The SSOT contains only what the owner has
   been absolutely clear about. Agent proposals are presented in
   PROPOSALS.md and championed for entry — never inserted by default.
4. [OWNER-APPROVED 2026-10-19, formerly PROPOSALS P1-P6] Process rules now
   binding: P1 evidence tags (VERIFIED/HYPOTHESIS/LEAD) on state claims;
   P2 three-strike stop-and-report on repeated failure; P3 SSOT + progress
   updated at every wave boundary; P4 build+test+lint gate green before the
   next wave; P5 per-feature worktrees for parallel agents; P6 the approved
   command-name lists (43 floyd7 slash commands, superfloyd manual aliases,
   CLI subcommands) as the shipped command surface.

## 6. Status log

- 2026-10-18: SSOT created. Chassis build verified. Feature inventory complete
  (84 Go files + 10 test files to port). MCP room ownership confirmed on
  inference box (`/srv/organized/services/MCP_SERVER_ROOM`, LAN git remote,
  owner handling the public publish).
- 2026-10-18: WAVE 1 COMPLETE on branch `port/wave1-utilities` — 13 new
  packages + 5 additive files + 1 test, 14 commits; `db/embed.go` skipped
  (host already has identical embed). Gates re-verified independently:
  build exit 0, tests ok, tree clean.
- 2026-10-19: WAVE 2 COMPLETE and merged — ralph (loop + install + 3
  commands), 21 tools registered via coordinator.buildTools + allowed in
  default coder agent + 27 description .md files, workflow engine, plugins,
  extensibility, skills dedup, 3 test files. 12 commits, +7,520/−182.
  Gates green (build 0, race-tests 0 FAIL, gofumpt clean); independently
  re-verified (build, registration greps, ralph wiring) before merge.
  Known cosmetic churn: gofumpt reformatted 137 pre-existing chassis files.
  WAVE 3 dispatched (UI dialogs, slash layer, ghost-text, CLI commands);
  pre-merge check against approved P6 list required.
- 2026-10-19: WAVE 3 MERGED — audit remediation lanes: f52b254 (job-record
  system: `contract`, `prove`, `drift`, `why`, `recover`, `handoff`,
  `replay`; registered via `JobsTools` at
  `internal/agent/coordinator.go:818` and allowlisted at
  `internal/config/config.go:956-962`), dfc34fa (web wiring), c0aa0c5
  (admin client; routes read from `server /platform.js`, auth key open),
  d9ebe14 (cloud devcontainer and installer; temp-prefix run on macOS),
  5a2f153 (plan mode and job-tools activation), a051e7b (add-dir, theme,
  experiments). [VERIFIED: tool names by grep; commits by `git log`]
- 2026-10-19: WAVE 4 MERGED WITH OPEN ITEMS — integration checkpoint
  1d15945. Build exit 0 and targeted `-race` tests green on `fix/house` for
  jobs, agent/tools, commands, and megafloyd/skills; full `go test -race
  ./...` exit 0 (67 ok, 36 no test files, 0 FAIL); `gofumpt -l .` clean.
  OPEN: admin auth key verification (owner key), `/desktop` target,
  Codespaces push (owner authorization), Linux installer paths
  (Docker/VM), live provider session, cassette re-record. [VERIFIED for the
  gates; open items tracked in progress.md]
- 2026-10-19: Owner approved P1-P6; process rules promoted into §5.4.
- 2026-10-31: `/swarm on` fixed. Swarm mode (session-metadata `swarm.active`,
  consumed by `acquireRuntimeTask` to gate subagent parallelism) had no TUI
  entry: `/swarm <text>` only fanned the text out as a task, so `/swarm on`
  dispatched the literal word "on". Added `Workspace.Swarm`/`SetSwarm`
  (local via `agent.RuntimeSwarm`, client/server via
  `/v1/workspaces/{id}/sessions/{sid}/swarm`), the subcommands
  `on|off|status|parallel N` plus `run <task>` for the old fan-out, and a
  `swarm` status pill refreshed per session.
  [VERIFIED: `go test ./internal/ui/model ./internal/client
  ./internal/workspace -run Swarm` exit 0; new tests in
  `ui/model/swarm_command_test.go`, `client/runtime_swarm_test.go`,
  `workspace/swarm_test.go`. NOT verified: driving the interactive TUI end
  to end. Pre-existing failures in `internal/backend`, `internal/cmd`,
  `internal/workspace` (compact-mode) reproduce on the unmodified tree.]

### E. Full skill mandate [OWNER-DIRECTIVE 2026-10-19]

Every named command from the owner's 2026-10-19 harness-research document
becomes a real skill in megafloyd, triggered by its name:

/btw /compact /context /rewind /branch /fork /plan /loop /remote-control
/effort /fast /mcp /doctor /bisect /handoff /arena /race /invariants
/redteam /shadow /blast-radius /freeze /thaw /checkpoint /restore
/spec-sync /route /retro /contract /prove /recover /budget /drift
/reproduce /replay /why /compare /promote /learn /test /lint
/security-review /debug

Combining rule: when two skills' work overlaps 90%+, build ONE skill that
answers to both names (e.g. /branch + /fork). No skill may be replaced by
"something roughly equivalent" — the named trigger must do the named job.


- 2026-10-19 wave-1 fixes merged and runtime-verified: skills install at
  startup (46 files in a fresh data dir: 41 + 2 aliases + 3 ralph); CLI
  subcommands registered (doctor/resilience/scoreboard help exit 0);
  binary presents as megafloyd (version d077441); output-style engine
  injected into the kernel (tests green); tool set locked at 20 with
  duplicate/description assertions; full race suite green on main.


## 2026-10-31 advertised TUI and CLI repair verification

Owner outcome: make the supplied advertised command and interaction behaviors
work end to end. Local source and an isolated runnable candidate are verified;
production installation and new publication were not performed. This supersedes
the earlier `/swarm` note's unverified terminal status for the repaired candidate.

- Requirement mapping: [tui-repair-20261031](plans/tui-repair-20261031.md).
- Result, exact commands, evidence scope and candidate identity:
  [repair evidence](evidence/tui-repair-20261031.md).
- Full Go and race suites, final changed-package race checks, static checks,
  flagged build and instruction-protection checks passed. Real local/server
  terminal, process, storage, question, recovery and clipboard paths were tested.
- Candidate: `.tmp/tui-repair-20261031/candidate/megafloyd`, SHA-256
  `465678ffb38d763a82260fd72148a93c33805d5c82cc67a49d2377112942f550`.
- Task-private evidence, isolated fixtures and 16 preserved original working-tree
  backups: `.tmp/tui-repair-20261031/`. Clipboard backups contain private data and
  remain ignored. The original baseline and failures remain available.
- Canonical project record now lives at `docs/MEGAFLOYD_SSOT.md`; `SSOT.md` retains
  its consumers through a relative symlink. Approved policy bytes are unchanged.
- Evidence invalidators: changed source/build, workspace/account configuration,
  external provider behavior, or installation of a different executable. These
  observations do not establish that the existing production app runs this build.


## 2026-10-31 — Remaining package and suite verification

Owner requested testing the 36 packages previously without direct tests and verifying the whole MegaFloyd suite. Checked: all 36 now have 76 named behavior tests; full Go and race suites pass all 118 packages; vet/build pass; web/SDK tests pass 16,778 with 54 explicit skips; desktop tests pass 57/57. Actual signed-candidate CLI/web/desktop shared-session flow and 22-step TUI flow pass with isolated fixture models. Production app and approved instruction fingerprint are unchanged. Source remains local and uncommitted.

Evidence: [package and suite verification](evidence/suite-verification-20261031.md). Previous SSOT SHA-256 before this append: `75f252fb8ecd7bfcee462ce665409e09415e672b76c98f719a6e37ae3ac27ca9`. Evidence invalidators: changes to tested source, packaged web/desktop assets, configuration, platform, or candidate binary. Live paid-provider/company-service behavior is outside this local fixture verification.


## 2026-10-31 — Publication, actual installation and PR 11 review

The owner explicitly authorized commit/push, opening a pull request (corrected
from dictation), Codex review, stopping MegaFloyd processes and an actual Mac mini
desktop installation with icons and working terminal scripts. This supersedes
the prior installation exclusion and the earlier local-only evidence status.

Checked: commit `3019aab9a7b946b0283f811616a7b2930e229ad8` is published on
`codex/megafloyd-modern-hooks`; [PR 11](https://github.com/CaptainPhantasy/MEGAFLOYD/pull/11)
is open. The corresponding signed desktop release is installed and its normal
user interface was launched. Seven subsequent Codex findings were reproduced
or established from platform API behavior and corrected with focused coverage.
The next committed build and fresh review remain separate verification steps.

[Review correction evidence](evidence/pr11-review-20261031.md) records the fixes,
platform limits, retained data and separate CodeQL assessment. Previous SSOT
SHA-256 before this append: `63127941d12b12df6eba9264ecf15a50c10e9c02d3619cece0e1ca068c24fb9a`. Detailed private evidence remains ignored.


## 2026-11-20 — PR #20 merged; release prep, steward audit, and dry run

Checked: PR #20 squash-merged as `d2e5cdf`; no open PRs. The installed `2026.11.11`
package still embeds the Nov 15 hand-patched media binary and lacks the rest of PR #20
and PR #19; the live server was a Nov 18 dev build predating `f928d73`. Local prep
branch `chore/retire-floyd-md` at `46077d8` retires `FLOYD.md`, files and sanitizes the
Nov 15 handoff, ignores local scratch trees, and adds the engine-signing release step.

Go gates: build/vet/gofmt clean; targeted tests pass; the full suite is 116 packages ok
with 5 environment-dependent failures reproduced on `d2e5cdf`; CI on `d2e5cdf` is 9/9
SUCCESS. TypeScript: the account-global `core.hooksPath` injects hooks into the tower
temp repos and produced 67 hook-timeout failures; with
`GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1` the tower subset passes 288/288.
The remaining local failures are ambient-state (live server, credentials, config), and
the merged tree's CI is green. git-steward audit: no secrets, no private identifiers,
clean scope, CI syntax valid.

Dry run `2026.11.20-dryrun-20261120T114500Z`: signed engine and app, 2,069-entry
package, archive `381a0a7c…`, verifier 5/5, zero model calls, source commit `46077d8`,
dirty false, no scratch in the payload. Not done: canonical install and restart, held
for the owner.

## 2026-11-28 — Default models, subagent model and the model list

Owner's words (2026-11-28, conversation; a task record, not a §0 directive):
"I want the default large model to be glm-5.4 and the default small model to be
the deepseek flash model 1017", "Use the GLM coding endpoint", "Small model is
used as subagent", "I only want configured providers displayed and when I add a
new provider then it can be displayed in the list", and the DeepSeek name must
follow `https://api-docs.deepseek.com/quick_start/pricing/`.

**Checked facts (Mac-mini.local, account `floyd`, 2026-11-28 00:50–01:42 EST −0500)**

| Fact | Class | Evidence |
|---|---|---|
| GLM-5.4: 1M context, 128K maximum output, video/image/text/file input, on every GLM Coding Plan plan; no per-token price published | checked | `docs.z.ai/guides/llm/glm-5.4`, `/devpack/overview`, `/guides/overview/pricing` |
| DeepSeek serves the name `deepseek-flash` with DeepSeek-V4.1-Flash-1017 (1M context, 384K output); `deepseek-v4-flash` is a retired name still accepted | checked | `api-docs.deepseek.com/quick_start/pricing` |
| Coding-plan keys and standard keys are not interchangeable; the plan also requires the coding base URL | checked | `docs.z.ai/devpack/quick-start`, `/devpack/faq` |
| `glm-5.4` answered HTTP 200 on both the `open.bigmodel.cn` and the `api.z.ai` coding path with the configured key; both provider entries hold the same key | checked | python urllib, 2026-11-28 05:55–06:01 UTC |
| The installed build ran every subagent on the selected large model; `agents.task.model` had no effect on the `agent` tool | checked | `floyd-go/internal/agent/coordinator.go` `buildAgent` before this edit; private-server runs, sessions `0c374c91` and `9d1b027e` |
| Two 429 answers from the GLM account ("您的账户已达到速率限制") stopped runs at 01:18:56 and 01:24:24 EST after two attempts each | checked | `~/.megafloyd/cache/server-unix____var_folders_*/floyd.log` |
| Installed release is `2026.11.28-megafloyd-20261128T065434Z` from `08e0397`, dirty false; `current` points at it | checked | `readlink current`, `current/release.json`, `install-receipt.json` 2026-12-06 (corrects the 052115Z/6ee4e30 build that was superseded within the same day) |
| Servers 65850 and 90395 run release 2026.11.22; the 2026.11.28 client (pid 98281) is served by them, and its shutdown requests are refused while workspaces are live | checked | `ps`, server log "Client/server version mismatch" |

**Source (uncommitted on `main` `6ee4e30`)**

- `floyd-go/internal/config/curated_models.go`, wired in `provider.go`: `glm-5.4` (1,000,000 / 131,072) on `zhipu-coding` and `zai`, each entry's default large model; `deepseek-flash` = DeepSeek-V4.1-Flash-1017 (1,000,000 / 384,000) as DeepSeek's default small model; `deepseek-v4-flash` removed from the catalog list.
- `floyd-go/internal/agent/coordinator.go`: `buildAgent` runs an agent on the small model when the agent says so. `floyd-go/internal/config/config.go`: the `task` agent defaults to the small model.
- `floyd-go/internal/ui/dialog/models.go`: the Switch Model list shows configured providers only; `ctrl+a` shows the rest so one can be added; first-run setup lists all. `floyd-go/internal/cmd/models.go`: configured providers only, `--all` for the rest.

**Live config `~/.megafloyd/data/floyd.json` (written 2026-11-28 01:03 and 01:33 EST)**

`models.large` = `zhipu-coding/glm-5.4`; `models.small` = `deepseek/deepseek-flash`; `agents.task.model` = `small`; the DeepSeek list is `deepseek-v4-pro`, `deepseek-flash`. Backups beside the file (mode 0600): `floyd.json.20261128T060300Z.bak-glm54-default` (before any change) and `floyd.json.20261128T063317Z.bak-before-task-small`.

**Requirements**

| R | Requirement | Check | Status | Evidence |
|---|---|---|---|---|
| R1 | Source defines `glm-5.4` at 1,000,000 / 131,072 on both coding entries and makes it their large default | unit tests | PASS | `TestWithCuratedModelsAddsGLM54AheadOfCatalog`, `TestWithCuratedModelsKeepsCatalogEntry` |
| R2 | Source defines `deepseek-flash` as the 1017 build and DeepSeek's small default, and drops the retired name | unit tests; built binary | PASS | `TestWithCuratedModelsDefinesDeepSeekFlash1017AsDefaultSmall`, `TestWithCuratedModelsRetiresRenamedModelsWithoutTouchingTheCaller`; `megafloyd models` on the built code lists `deepseek-flash`, `deepseek-v4-pro` |
| R3 | A saved choice naming the curated models resolves without being rewritten | unit test | PASS | `TestCuratedModelsResolveWithoutFallback` |
| R4 | Live config holds the same entries and the selection | read-back and comparison | PASS | python comparison against the two backups |
| R5 | Installed app answers through `glm-5.4` with no model flag | real run on release 2026.11.28 | PASS | session `c9f523ed`; server log 01:07:27 EST |
| R6 | Subagents run on the small model | unit test; real run on the fixed code | PASS in source; NOT in the installed release | `TestBuildAgentRunsOnTheAgentsModel`; built code: parent `zhipu-coding/glm-5.4`, subagent `deepseek/deepseek-flash`, sessions `e7780773` and `efc0e764` |
| R7 | Model list shows configured providers only, with a way to add one | unit test; built binary | PASS in source; NOT in the installed release | `TestModelsDialogListsOnlyConfiguredProviders`; `megafloyd models` lists 14 providers, `--all` 47 |
| R8 | Build and tests | gofmt, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` | PASS | 119 packages ok, 0 fail, 01:40 EST |
| R9 | The fixes are in the installed release and its servers | release provenance | FAIL | `current/release.json` source `6ee4e30`; the changes are uncommitted; servers 65850 and 90395 run 2026.11.22 |
| R10 | Owner's live check of a subagent on the small model | owner's session | NOT_RUN | owner testing since 01:17 EST |
| R11 | Switch Model list exercised in a live terminal | terminal session | NOT_RUN | this session has no terminal |

**Open items**

- [x] Commit the source above and cut, install and restart a release (R9). Closed 2026-11-28 01:58 EST; see the update below.
- [x] The 2026.11.22 servers host live workspaces and refuse to stand down; the owner decides when those sessions end. The owner chose "You stop them"; closed 2026-11-28 01:58 EST.
- [x] Pull request and CI for the branch named below: pushed 2026-11-29 as pull request 28 with green CI and Codex's thumbs-up. Merge is listed under "2026-11-29 — Pull request 28 and the Codex review".
- [ ] Owner's live check of a subagent on the small model (R10) and of the Switch Model list in a terminal (R11).

**Update 2026-11-28 01:59 EST (−0500): committed, installed and running**

- Owner's words: "The secrets are NOT to be commited and I do NOT use minimax china. That is another old baked in error.", "Regardless where it comes from, my subscription is not the China subscription", and for the old servers "You stop them".
- Cause: the catalog reads `MINIMAX_API_KEY` for both MiniMax platforms (`~/.megafloyd/cache/providers.json`, checked), so an international key switched on `minimax-china`. Fix: `withCuratedModels` points `minimax-china` at `MINIMAX_CHINA_API_KEY` (`TestWithCuratedModelsKeepsMiniMaxChinaOffTheInternationalKey`).
- Branch `fix/model-defaults-subagents-configured-providers` on top of `main` `6ee4e30`: `d05756b` catalog and default models, `45ead25` subagents on the small model, `08e0397` configured-only model list. Not pushed. Only source and test files are committed; this file, `.quarantine/` and `docs/evidence/harness-bash-gate-20261127.md` are not. The repository's secret scanner reported "No secrets have been found" on each commit.
- Installed release `2026.11.28-megafloyd-20261128T065434Z`: `current` points at it, source `08e0397`, dirty false, installed 01:57:13 EST, `runtime_restarted: false` in the receipt at install time. Package verification passed 5 of 5 with zero model calls. On `08e0397`: `go vet ./...` clean, `go test -count=1 ./...` 119 packages ok. Build record: `.tmp/release-2026.11.28-megafloyd-20261128T065434Z/`.
- Runtime: processes 65840, 65850 and 65884 (release 2026.11.22 and 2026.10.31) stopped with a terminate signal between 01:57 and 01:58 EST; 90395 and 98281 had already exited. The shared server is pid 64571 on the new release since 01:58:09 EST.
- Status changes: R6 PASS (installed app through its own server: parent `zhipu-coding/glm-5.4`, subagent `deepseek/deepseek-flash`, sessions `f8be3e25` and `63d7f9f3`); R7 PASS for `megafloyd models`, which lists 13 providers and no `minimax-china`; R9 PASS. R10 and R11 stay NOT_RUN: they are the owner's to exercise.
- Still outside git: the live-config backups `~/.megafloyd/data/floyd.json.20261128T060300Z.bak-glm54-default` and `…T063317Z.bak-before-task-small` hold credentials and never enter the repository.

## 2026-11-29 — Pull request 28 and the Codex review

Owner's words (2026-11-29, conversation; a task record, not a §0 directive): "open the PR and watch and fix any issues the CODEX agent finds until it gives the thumbs up signifying it's found all the items that it is going to comment on".

**Checked facts (2026-11-29 13:40–14:19 EST −0500)**

| Fact | Class | Evidence |
|---|---|---|
| The GitHub repository is public, so the pull request and its comments are public; they carry no machine names, account names, local paths or internal addresses | checked | `gh repo view CaptainPhantasy/MEGAFLOYD --json visibility` |
| Branch `fix/model-defaults-subagents-configured-providers` is pushed: `d05756b`, `45ead25`, `08e0397`, `a2f413d` on top of `main` `6ee4e30` | checked | `git push` exit 0; `git ls-remote` |
| Pull request 28 is open, not a draft, mergeable, merge state clean | checked | `gh pr view 28` at 14:19 EST |
| Codex's first pass on `08e0397` raised two P2 findings, both in the model picker: hiding a provider without credentials let the history cleanup drop its recent models, and the add-provider toggle dropped the typed search. Its security review found nothing | checked | Codex review on pull request 28, 2026-11-29T18:49:19Z |
| Both are fixed in `a2f413d`, each with a test that fails without the fix | checked | `go test ./internal/ui/dialog/ -run TestModelsDialog`, with each fix removed and restored, 2026-11-29 |
| Codex's second pass on `a2f413d` completed with no findings and none unresolved; Codex reacted with a thumbs-up on the pull request at 14:06:09 EST | checked | `gh api repos/CaptainPhantasy/MEGAFLOYD/issues/28/comments` and `…/issues/28/reactions` |
| CI on `a2f413d`: 9 checks pass, none pending or failed | checked | `gh pr checks 28` at 14:19 EST |
| Local gates on `a2f413d`: `go vet ./...` clean, `golangci-lint --new-from-rev=origin/main` 0 issues, `go mod tidy -diff` empty, `go test -count=1 ./...` 119 packages ok, coverage 47.7% against a 40% floor | checked | run in `floyd-go`, 2026-11-29 |

**Requirements**

| R | Requirement | Check | Status | Evidence |
|---|---|---|---|---|
| R12 | Branch pushed and pull request opened | `git push`, `gh pr create` | PASS | exit 0 for both; pull request 28 |
| R13 | Every Codex finding fixed until it signals it is finished | Codex summary state and reactions | PASS | two findings fixed in `a2f413d`; second pass no findings; thumbs-up 14:06:09 EST |
| R14 | CI green on the final commit | `gh pr checks 28` | PASS | 9 pass, 0 pending, 0 failed |

**Open items**

- [ ] Merge pull request 28 (the owner's decision).
- [ ] The installed release `2026.11.28-megafloyd-20261128T065434Z` was built from `08e0397`, before the two picker fixes in `a2f413d`. Rebuild and reinstall from the merged commit when the owner wants them installed.
- [ ] Build and install a release that carries the 2026-12-09 desktop-bootstrap
  and config-audit repairs. The installed `2026.11.28-megafloyd-20261128T065434Z`
  bundle still ships the old `app.asar` and engine from `08e0397`; the desktop
  build needs `desktop/desktop/vendor/Kimi-3.2.17-arm64.app`, which is absent.
- [ ] Merge `fix/model-defaults-subagents-configured-providers` (or run the
  remote installer with `--ref <that branch>`), because
  `scripts/install-megafloyd.sh` defaults to `--ref main`, which does not
  contain the 2026-12-09 repairs.
- [ ] This file stays out of the public repository while it holds internal addresses.

## Changelog — strict (America/Indiana/Indianapolis, DST observed)

This table records revisions to this SSOT, not every project event. Append only;
correct a prior row with a new row. Times are local to
`America/Indiana/Indianapolis` (EST UTC−05:00 in winter, EDT UTC−04:00 in
summer) unless marked UTC. Earlier revisions remain recoverable with
`git log --follow -- docs/MEGAFLOYD_SSOT.md`; from 2026-11-22 forward every edit
appends a row here.

| Timestamp (Indianapolis) | Host / actor | Change | Prior version | Evidence | Invalidators |
|---|---|---|---|---|---|
| 2026-10-18 23:53:48 EDT (−0400) | Mac-mini.local / owner + agent | Created the owner-ratified SSOT and feature list. | new file | commit `83ac5f4` | source or owner directive change |
| 2026-10-19 05:21:05 EDT (−0400) | Mac-mini.local / agent | Logged waves 3–4 and review caveats. | `9bc8695` | commit `bf0c5e8` | later wave evidence |
| 2026-10-31 12:42:44 EDT (−0400) | Mac-mini.local / agent | Recorded review fixes, terminal repairs, and verification evidence. | `3019aab` | commit `14e5121` | changed source or candidate |
| 2026-11-20 19:00:42 EST (−0500) | Mac-mini.local / agent | Retired `FLOYD.md`, filed the media handoff, added engine signing. | `14e5121` | commit `2ea8718` | new release or policy change |
| 2026-11-22 23:57 EST (−0500) | Mac-mini.local / opencode | Added the session-start protocol and current snapshot; read and acknowledged the full fleet briefing; corrected Wave 2 status; recorded the installed-release gap, stale-document register, and open items. | `2ea8718` | `go build ./...` exit 0; three targeted tests PASS; `git fetch`/`gh` probes; `current/release.json`; onboarding receipt `2026-11-23T04:53:23Z`; ack `2026-11-23T04:55:06Z` | any later commit to this file; new release; new briefing snapshot; changed source or installed runtime |
| 2026-11-27 16:59:29 EST (−0500) | Mac-mini.local / zlaude agent | Repaired the Bash deletion gate in source: it steps aside with a one-line note where the approval service cannot run, and the classifier no longer reads `git -C …` read-only subcommands, a relative redirect after `cd … &&`, unforced `rm` / `rm -r`, or a move into a directory the command creates as permanent deletion. Left uncommitted on `main` `ff0dd0c`; the installed `2026.11.22` is unchanged. Added the owner-decision open item. | uncommitted 2026-11-22 protocol edits, SHA-256 `70e5576e…`, copy in `.quarantine/harness-fix-bak-20261127T213551Z` | `go build ./...` and `go vet ./...` exit 0; `go test -count=1 ./...` 119 packages ok; repro cases fail on the unfixed classifier; [evidence](evidence/harness-bash-gate-20261127.md) | a release built from a later commit; a change to `floyd-go/internal/deletionguard`, `internal/agent/deletion_guard.go` or `internal/backend/agent.go`; the owner's answer to the open item |
| 2026-11-28 01:41:49 EST (−0500) | Mac-mini.local / zlaude agent | Made glm-5.4 and DeepSeek-V4.1-Flash-1017 (name `deepseek-flash`) the default large and small models in source and in the live config; made subagents run on the small model; limited the model list to configured providers; marked the 2026-11-22 installed-release, runtime and git rows superseded. Source is uncommitted on `main` `6ee4e30`; the installed release is unchanged. | uncommitted 2026-11-27 edits, SHA-256 `8b14e558…`, copy in `.quarantine/model-defaults-bak-20261128T060300Z` | gofmt clean; `go build ./...` and `go vet ./...` exit 0; `go test -count=1 ./...` 119 packages ok; the runs recorded in the 2026-11-28 section | a release built from a later commit; the owner's restart of the 2026.11.22 servers; a catalog release listing `glm-5.4` or `deepseek-flash`; the owner's live subagent check |
| 2026-11-28 01:59:02 EST (−0500) | Mac-mini.local / zlaude agent | Committed the fixes on a branch (`d05756b`, `45ead25`, `08e0397`; not pushed), added the MiniMax China key fix, built, verified and installed release `2026.11.28-megafloyd-20261128T065434Z`, stopped the 2026.11.22 runtime as the owner directed, and recorded the running state. | 01:41 edits, SHA-256 `20907c8e…`, copy in `.quarantine/model-defaults-bak-20261128T060300Z` | package verification 5 of 5; `go vet ./...` clean; `go test -count=1 ./...` 119 packages ok; a run through the installed app's server put the subagent on `deepseek/deepseek-flash`; `megafloyd models` lists 13 providers | the branch's merge; the owner's live checks (R10, R11); a later release |
| 2026-11-29 14:19:38 EST (−0500) | Mac-mini.local / zlaude agent | Pushed the branch, opened pull request 28, fixed both Codex P2 findings in `a2f413d` and reached Codex's thumbs-up with green CI; recorded it here. The pull request is not merged. | 01:59 edits, SHA-256 `40bc40c8…`, copy in `.quarantine/model-defaults-bak-20261128T060300Z` | `gh pr checks 28`: 9 pass, 0 pending, 0 failed; Codex state for `a2f413d`: no findings; thumbs-up reaction 14:06:09 EST | the pull request's merge; a later commit; the owner's live checks (R10, R11) |
| 2026-12-08 19:53:38 EST (−0500) | Mac-mini.local / MegaFloyd agent | Repaired the desktop launch refusal and the config audit in source. Desktop: `routeSession` now resolves the store from the engine's reported `data_dir`, and a session no store owns is dropped from `navigation.json` instead of failing every launch. TUI: the config audit lists the files MegaFloyd actually loads (system, global, global shell, global data, project, workspace data), computes duplicate MCP names from them, and reports only a legacy `~/.floyd/mcp.json` instead of calling other applications' config "orphaned". `MEGAFLOYD_HOME`/`MEGAFLOYD_*_DIR` must now be absolute. Installer: same-second backups no longer nest, the installed binary's version is checked against the build, a `build-receipt.json` records source/commit/checksum, and its temp directory is cleaned wherever `TMPDIR` points. Stopped three test suites from reading the operator's live config or writing to the live projects registry. Repaired the live stale session pointer. Not installed: no release was built. | 2026-11-29 edits, SHA-256 `c596605a…`, copy in `.quarantine/MEGAFLOYD_SSOT.md.bak-bootstrap-audit-20261209T005338Z` | [evidence](evidence/desktop-bootstrap-config-audit-2026-12-09.md); desktop tests 60/60 pass; `go build ./...` exit 0; `go test ./...` completes with no failing package; real installer run into `/tmp/mf-install-test` wrote a valid receipt | a desktop release built from a later commit; the branch's merge; a change to `session-store.mjs`, `config_audit.go`, `dirs.go` or `install-megafloyd.sh` |
| 2026-12-09 07:21:13 EST (−0500) | Mac-mini.local / MegaFloyd agent | Built, verified and installed release `2026.12.9-megafloyd-20261209T121854Z` from source `a4fbf55`: rebuilt and signed the Go engine, rebuilt the desktop bundle (using the installed canonical app as base because `desktop/desktop/vendor/` is absent), packaged it, passed the 5-check package proof, and installed it at prefix `/Volumes/SanDisk1Tb/MEGAFLOYD`. The previous 2026.11.28 release is retained as a backup. The running process still serves the old bundle until restarted. | 2026-12-08 19:53 edits, SHA-256 `c596605a…`, copy in `.quarantine/MEGAFLOYD_SSOT.md.bak-bootstrap-audit-20261209T005338Z` | `release.json` (engine sha `5df6f3ea…`, policy sha `5bf0bb4a…`); `codesign --verify --deep --strict` pass; `verify-megafloyd-package.py` 5/5; `current/bin/megafloyd --version` = `MegaFloyd version 2026.12.9`; [evidence](evidence/desktop-bootstrap-config-audit-2026-12-09.md) | the owner restarts the app; a later release; a change to the build inputs |

### Changelog lines (operator contract §10 format)

The table above is this file's own record. The line below is the same edit in
the operator contract's exact format: date, time, what changed, why, how verified.

2026-11-27 17:05 EST | Recorded the Bash deletion gate repair in this file: in source the gate now steps aside with a one-line note where the approval service cannot run, and the classifier no longer reads git -C read-only subcommands, a relative redirect after cd, unforced rm and rm -r, or a move into a directory the command creates as permanent deletion; added the owner-decision open item and this line | A yolo session could not run those ordinary commands because every gated command failed closed with the approval-authority error, and this file did not record the repair in the §10 format | go build ./... and go vet ./... exit 0; go test -count=1 ./... 119 packages ok and 0 fail; the repro cases fail on the unfixed classifier; details in docs/evidence/harness-bash-gate-20261127.md

2026-11-28 01:41 EST | Made glm-5.4 (1M context, 128K output) on the Zhipu coding entry and deepseek-flash (DeepSeek-V4.1-Flash-1017) the default large and small models, moved subagents to the small model, limited the model list to configured providers, and recorded here what is in source, what is in the live config and what is not yet in the installed release | The owner asked for these defaults on 2026-11-28; subagents on glm-5.4 drew 429 rate-limit answers that stopped runs, and the installed build still offered a retired DeepSeek name | go build ./... and go vet ./... exit 0; go test -count=1 ./... 119 packages ok; a run of the fixed code put the subagent on deepseek/deepseek-flash; the installed release answered through zhipu-coding/glm-5.4 with no model flag

2026-11-28 01:59 EST | Committed the model fixes on a branch, installed release 2026.11.28-megafloyd-20261128T065434Z, stopped the old runtime and recorded the running state here | The owner asked for the fixes to reach the installed app and said the MiniMax subscription is not the China one | package verification 5 of 5; go vet clean; go test 119 packages ok; a run through the installed app's own server put the subagent on deepseek/deepseek-flash

2026-11-29 14:19 EST | Opened pull request 28 for the model fixes, answered both Codex findings in a2f413d, and reached Codex's thumbs-up with green CI | The owner asked to open the pull request and fix what Codex finds until it signals it is finished | git push exit 0; Codex's summary for a2f413d shows both reviews completed with no findings and a thumbs-up reaction at 14:06:09 EST; gh pr checks 28 shows 9 passing checks with none pending or failed
2026-12-06 04:00 EST | Audited the predecessor session's recorded state against live probes and corrected the stale present-tense rows: Git (branch/HEAD/tree), Main (origin/main now 3f36180; branch 4 commits ahead), Installed release and provenance (now 2026.11.28-megafloyd-20261128T065434Z from 08e0397), Release gap (closed), Go source (local toolchain now go1.26.6), Fleet broker (standby active since 2026-12-04 06:29:42 UTC), the 2026-11-28 section's installed-release row (it still named the superseded 052115Z build), and the stale-data register row about the room Reach paragraph (corrected in the room file today). Prior version preserved at .quarantine/MEGAFLOYD_SSOT.md.bak-audit-20261206T0400Z. The predecessor's engineering claims were re-verified, not re-asserted: TestPortedAgentToolCount (20 tools), TestBuildToolsRegistersCompleteToolSet, TestBuildToolsHasNoDuplicateNames, TestGitOptionsNeedABuiltInSubcommand, TestUnprovenDirectoryChangesStayGated and TestDestructiveCommandFollowsTheSelectedMode all PASS on the current tree, and commits 90b47c8 / 99e8e09 exist | The snapshot rows were written on 2026-11-22 and had drifted from the installed release, the branch and the toolchain; a reader would have relied on them as current | go test -run <named tests> -count=1 -v on 2026-12-06 (deletionguard and internal/agent packages, all PASS); git fetch --prune, git log -1, readlink current, current/release.json, install-receipt.json, sw_vers, go version; systemctl is-active/show and ss -ltn on inference; docs/evidence/floyd-guide-verification-2026-12-02.md holds the receipts

2026-12-08 19:53 EST | Repaired the desktop startup refusal (the store the session check consults now comes from the engine handshake, and a dead session pointer is forgotten instead of refusing on every launch), rewrote the TUI config audit to report only the files MegaFloyd loads and to compute duplicate MCP names, required absolute home overrides, and hardened the installer's backups, post-install version check, build receipt and temp-directory cleanup | The desktop refused session ed8b81b0-8be6-46e3-b489-6234e4f10336 at every boot with "no chassis database found" because the store lookup was never given a data directory, and the config audit showed a path the binary did not resolve and warned about files MegaFloyd never reads | desktop test suite 60/60; go build ./... exit 0; go test ./... completes with no failing package; installer build and receipt verified in /tmp/mf-install-test; details in docs/evidence/desktop-bootstrap-config-audit-2026-12-09.md

2026-12-09 07:21 EST | Built, verified and installed release 2026.12.9-megafloyd-20261209T121854Z from source a4fbf55 so the desktop-bootstrap and config-audit repairs actually run, and left the package artifacts ready for the owner's publish step | The installed 2026.11.28 bundle predated the repairs and the owner asked for a release build | Go engine rebuilt and signed; desktop bundle rebuilt and signed; package proof 5 of 5; installed current/release.json, launcher version and app.asar contents checked; details in docs/evidence/desktop-bootstrap-config-audit-2026-12-09.md

# Punchlist — fix the 50 pending items, stop them coming back, and make the room the resource it was meant to be

Owner: floyd · Hosts: inference (100.78.109.105) = "the server"; mac-mini = "the Mac"
Working docs: `docs/plans/room-issues-fix-prompt.md` (procedure), `docs/plans/room-pending-critical-2026-12-06.json` (item list)
Labelling: **checked** = probed in this session with the command shown · **reported** = another party's audit, re-confirm before acting · **inferred** = reasoning, not observation.

Work top to bottom. Each item ends with a check you can run and a line you can paste into the evidence file. Do not mark an item done because a change was made — only when its check passes.

---

## Part 0 — Before touching anything

| # | Action | Check | Notes |
|---|---|---|---|
| 0.1 | Read `/srv/organized/SERVER-MODEL.md` and the room's `AGENTS.md` in full | `wc -l` both; note the date read | Law first. Both are on the server. |
| 0.2 | Onboard through the documented path | `python3 scripts/onboard-check.py --harness <id>` → `RECEIPT passed=yes` | From the room dir on the server. |
| 0.3 | Capture the starting state | `node .../environment-runner/src/cli.mjs scan --quiet`, then `get_pending_critical` via the gateway | Save raw JSON to `evidence/room-pending-start.json`. 50 items expected. |
| 0.4 | Capture the gateway's live reachability | `list_servers` through the server-side gateway | Expect 68 servers, 32 reachable cached, 36 not. This is the baseline for Part 3. |
| 0.5 | Record what is healthy so you can prove you broke nothing | broker `/health` on loopback + tailnet; `GET /health` with `Host: secretbroker`; sentinel `heartbeat.json`; `systemctl is-active` for the 11 room units | checked 2026-12-06: broker 200 on loopback and tailnet, standby serving since 2026-12-04 06:29:42 UTC, primary inactive since 2026-12-02 03:02:57 UTC. |
| 0.6 | Make a dated copy of everything you may touch | `cp -p` registry, product catalog, adapter sources, harness configs into `.quarantine/room-fix-<UTC>/` with a RESTORE-NOTE | Record sha256 of each before the copy. |

---

## Part 1 — Fix the 50 pending items

The room's own code decides when an item is fixed. `promoteEvidence()` in
`environment-ecosystem/packages/knowledge-core/src/index.mjs` promotes only when all six gates pass:
`source_complete`, `tests_passed`, `installed_runtime_verified`, `end_to_end_verified`, `authority_satisfied`, `privacy_passed`.
When any gate fails the record stays `PENDING_CRITICAL` and carries a `missing` list — **that list is the acceptance report for a failed item. Quote it.**

### 1A — The 38 MCP servers (Tier A): promotion path already exists

| # | Action | Check |
|---|---|---|
| 1A.1 | For each `mcp:<id>` in the inventory, read its registry entry: command, transport, owner, tools, and whether it has a `verification` block | `registry/mcp.registry.json` |
| 1A.2 | Probe it live through the server-side gateway | `health_check {server}` → `reachable:true, live:true, tools>0` |
| 1A.3 | Exercise one read-only tool of it | record the actual result, not the schema |
| 1A.4 | Only if 1A.2 and 1A.3 both passed, write the verification block into that entry | `verification: {state:"verified", receipt:"<path that exists>", checkedAt:"<UTC>"}` |
| 1A.5 | Write mode-preserving | dated `cp -p` backup → in-place write → `chown --reference` + `chmod --reference` from the backup → clone ACL → re-parse JSON → confirm consumer/server counts unchanged and inode/mode/owner match the backup |
| 1A.6 | Re-scan and confirm the item left the pending list | `scan` then `get_pending_critical` |

Do not fabricate 1A.3. If the server cannot be reached or has no usable tool, that is a **Part 3** problem — fix it there, then come back. If it is genuinely not fixable here, mark it BLOCKED with the verbatim error.

### 1B — The 10 products (Tier B): the promotion path does not exist yet

The product collector calls `createEvidence` and never calls `promoteEvidence`, so these items **cannot** clear today. That is the structural reason the backlog never shrinks. Fix the code first.

| # | Action | Check |
|---|---|---|
| 1B.1 | Extend `collectProductCatalogEvidence` in `packages/source-adapters/src/index.mjs` to promote a product entry when it carries the same `verification` block Tier A uses | code + test |
| 1B.2 | Record what the room's own risk register demands, as separate fields: source, resolved executable, version, identity, health (risk B-004) | fields present in the promoted record |
| 1B.3 | Tests: complete block → `VERIFIED_CRITICAL`; one missing gate → `PENDING_CRITICAL` with that gate in `missing`; executable that does not exist → stays pending | `node --test tests/` in `environment-ecosystem` (read `package.json` first for the runner) |
| 1B.4 | Verify each of the 10 products for real: resolve command, check it exists and is executable, run `--help`/`--version`, complete one real operation | receipts per product |
| 1B.5 | Write the `verification` block into `SSOT/PRODUCT_CATALOG.json`, mode-preserving as 1A.5 | same checks |
| 1B.6 | Re-scan; each `product:<id>` must leave the pending list | pending count must drop by exactly the number claimed |

### 1C — The 2 governance files (Tier C): promotion needs a human, by design

`/Users/floyd/AGENTS.md` and `/Users/floyd/.codex/AGENTS.md` are hashed by the room's scanner. A changed file stays pending until a person records a review receipt — this is correct behavior, not a bug.

| # | Action | Check |
|---|---|---|
| 1C.1 | Implement a governance promotion path requiring a review receipt: reviewed sha256, reviewer, date, checks performed. The code, not the model, decides | code + tests |
| 1C.2 | Tests: valid receipt → promoted; missing receipt → pending with `authority_satisfied` in `missing`; receipt sha ≠ file on disk → pending | `node --test tests/` |
| 1C.3 | Do not rewrite the governance files as part of this task. Report exactly which receipt is needed and who signs it | — |
| 1C.4 | If the owner has signed a receipt for the current files, apply it and re-scan | pending count drops by 2 |

---

## Part 2 — The registry and the broker (fix before promoting anything)

These cause outages, not just pending items. The room's own list calls items 1–3 in §4 of its AGENTS.md; they are still open.

| # | Action | Check |
|---|---|---|
| 2.1 | Six consumers reference a server id that does not exist: `megafloyd`, `claude`, `claudx`, `kimi`, `dlaude`, `zlaude` → `opencode-api-key` (reported; re-confirm) | `node scripts/validate-registry.mjs` → 6 `E_REFERENCE` errors |
| 2.2 | Decide each consumer's credential the right way: does it need a lease at all, or does the gateway read `raw`? Do not widen lease scope by accident — six consumers' scope changes at once | decide, then write; record which consumer got which scope |
| 2.3 | The registry generator still calls a broker script at a path that no longer exists, and asks for a 7-day lease that exceeds seven consumers' limits (reported; re-confirm) | `scripts/mcp-registry.mjs:358` |
| 2.4 | Make `/health` read the registry, or add a separate readiness check that does | **Drill**: make the registry unreadable in a test copy → health must go red, not stay `ok: true`. Room open item 1. |
| 2.5 | Make every registry write preserve owner/group/mode by construction, and add a periodic mode check that alerts | **Drill**: write a candidate → `mcpbroker` can still read it → mode matches the backup. Room open item 2. This is the 2026-09-21 outage class (3 h 32 min). |
| 2.6 | One writer for the registry; a candidate is validated and proven readable **before** it replaces the live file | the serving standby keeps serving during the whole test |
| 2.7 | Broker is served by the standby since Dec 4 while the primary has been inactive since Dec 2 with no known cause | find the cause before failback; do not fail back blind |
| 2.8 | Failover and failback: readiness must gate the decision, one writer only; then run a controlled failback drill | drill passes; the room's §4 item 3 stays open until then |
| 2.9 | Broker must not start before the network is up (Nov 2026 boot race: `tailscale0` missing at bind time) | unit ordering after `network-online` + `tailscaled`; bind failure must be loud, not just an audit line |

---

## Part 3 — The 28 live connection failures

Baseline from 0.4. The failure classes below are **reported** by the 2026-12-06 audit; re-confirm each before fixing.

| # | Failure class | Count | Cause | Fix | Acceptance |
|---|---|---|---|---|---|
| 3.1 | External connectors rejected on auth: airtable, atlassian-rovo, canva, clickup, cloudflare, consensus, datadog, dropbox, figma, github, granola, higgsfield, linear, monday-com, notion, posthog, sentry, slack, stripe, supabase, vercel, zoom | 22 | missing / rejected / malformed credential for this gateway | For each: provider OAuth where the provider requires it, broker-managed scoped credential where supported; GitHub's header format is a separate bug | initialize + tool list + one harmless read, each with its intended identity. Connectors awaiting consent show **Needs authorization**, not "broken". |
| 3.2 | Z.ai Web Search / Web Reader | 2 | upstream returns HTTP 200 with a JSON auth error; the gateway parses it as MCP and reports a protocol error | detect the auth-error body and report it as auth, not protocol | both return a real result or a clear auth message |
| 3.3 | Sophia, MissionControl Echo | 2 | registry launch commands point at macOS executables that exist on the Mac, not on the server | host placement must be explicit per entry: shared tools on the server, Mac-only tools on the Mac, generated config validated on the machine that runs it | both start from their correct host |
| 3.4 | Floyd Labs | 1 | key rejected (invalid/inactive/expired) | rotate or re-issue through the provider | handshake passes with the new credential |
| 3.5 | VoxPod AI | 1 | configured Mac endpoint refused the connection | give it a verified endpoint on its real host, or mark it not-in-use | handshake passes, or the entry is marked retired in the registry |
| 3.6 | Harness configs pointing at the dead SMB share `/Volumes/organized` on the Mac | claude (confirmed), plus any others found | the share was removed 2026-11-28 | move each harness to the host-key-checked SSH route the same way Crush and dlaude were moved; validate the config on the Mac | each harness starts and lists tools |

---

## Part 4 — Stop it coming back

| # | Action | Check |
|---|---|---|
| 4.1 | The gateway's cached health summary called 8 servers unreachable that were actually reachable. Separate live checks from cached inventory in every report | a report shows both numbers and labels them |
| 4.2 | Refresh the environment-ecosystem snapshot on a schedule and show its age everywhere it is used | the pending list stops serving a September 21 snapshot |
| 4.3 | The onboarding count was a page length, not the total. Report totals and page counts separately | count matches the full list |
| 4.4 | Every harness config is generated from the one registry, then validated on the machine where the command runs | no hand-edited harness configs remain |
| 4.5 | No per-host copies of the gateway. One room on the server; every harness reaches it the same way | `ps` on the Mac shows no local gateway copy of the room's gateway |
| 4.6 | The dead `mac-mini-SanDisk1Tb` automount must not silently become an empty folder again: systemd gave up after failed starts on Dec 2. Give the automount a real failure alert, and let AD users mount user-side (AppArmor currently blocks it) | alert fires when the mount is missing; a user can mount without root |
| 4.7 | The server's own law copies have drifted: `/home/douglas/AGENTS.md` (15303 bytes) and `/home/floyd/AGENTS.md` (20682 bytes) no longer match the canonical `/srv/organized/SERVER-MODEL.md` (16162 bytes), though the law requires byte-identical copies | `sha256sum` of all three matches |
| 4.8 | Off-box backup must be proven by a restore drill, not by a log line | restore drill passes |
| 4.9 | A test alert must reach a human, not just return HTTP 200 from the push service | owner confirms receipt |

---

## Part 5 — What "success" looks like for the room

The room was meant to be the one shared resource every harness uses. These are the checks that prove it is:

1. Every harness — Codex, Crush, Kimi Code, OpenCode, JCode, floyd-code, plus Claude Code and MegaFloyd — reaches the same server-side catalog, and its own file names the same room.
2. `get_pending_critical` returns 0 items, or every remaining item is BLOCKED with a cause, an owner and a next action.
3. `list_servers` reports every enabled server reachable, and the live count matches the cached count.
4. The registry validates with 0 errors; `mcpbroker` can read it; the broker's health reflects registry readability.
5. A lease → use → revoke probe passes on the running broker, and a controlled failback drill has been run.
6. The room's `AGENTS.md`, `OPERATIONS.md` and this punchlist carry the current truth, with dated change-log entries and restore paths for everything replaced.
7. The Environment Ecosystem snapshot is current, its age is visible, and onboarding from any harness passes.
8. The owner has a test alert and a restore drill on record.

---

## Evidence contract

One row per item, this format:

`<item id> | <what was checked> | <command or probe> | <expected> | <actual> | <missing gates or error> | <receipt path> | <host> | <UTC date>`

A failed check is recorded with its output. Never write a pass without an actual result behind it. When the count of pending items does not move by the number you claimed, find out why before continuing.

## Order of work

0. Safety → 1A (38 servers, cheapest and largest) → 2 (registry/broker) → 3 (live failures) → 1B (products, needs code) → 1C (governance, needs a human receipt) → 4 (prevention) → 5 (success checks).

Reason for that order: 1A clears most of the backlog with no code change and no risk to the running room; 2 and 3 are what make the cleared items stay cleared; 1B and 1C need code and a person, so they come after the room is stable.

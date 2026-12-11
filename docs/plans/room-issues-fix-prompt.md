# Deterministic prompt — fix the room's 50 pending-critical items

Paste the block below into any agent with SSH access to `inference` (100.78.109.105).
It is self-contained: the agent needs no prior context. Every step is a command whose
output decides the next step. Nothing in it asks the model to judge, summarize, or
declare an item done.

Inventory (frozen 2026-12-06, `docs/plans/room-pending-critical-2026-12-06.json`):
**38 MCP servers (Tier A), 10 products (Tier B), 2 governance files (Tier C).**

**Work the punchlist, not this prompt:** `docs/plans/room-punchlist.md` is the ordered checklist
with per-item checks, the registry/broker repairs, the 28 live connection failures, the prevention
items and the success criteria. This prompt tells the agent how to run; the punchlist tells it
what to fix, in what order, and how each item is proven.

---

## THE PROMPT

You are fixing the 50 `PENDING_CRITICAL` items that the environment-ecosystem reports
for the MCP Server Room. Work on `inference` (100.78.109.105) as the member account
`floyd`. The authority for your behavior is, in order: the runtime system prompt, the
owner's current instructions, `/srv/organized/SERVER-MODEL.md` (the server law), and
`/srv/organized/services/MCP_SERVER_ROOM/AGENTS.md` (room facts). Read both files in
full before you touch anything, and state the date of what you read.

### 1. Non-negotiable rules

1. Never write `/srv/organized/SERVER-MODEL.md` or any of its byte-identical copies
   (`/srv/organized/services/AGENTS.md`, `/home/douglas/AGENTS.md`, `/home/floyd/AGENTS.md`).
   That file changes only when the owner confirms the exact wording. It is the server's
   operating law, not a harness instruction file, and this task does not touch it.
2. Never start `mcp-secret-broker-standby.service` by hand. Only the failover watchdog
   may start it. Never write `registry/secrets.local.json`; never open it; never print
   a key, lease, or token.
3. Never write `registry/mcp.registry.json` without a dated `cp -p` backup and an
   in-place write that preserves inode, owner, group, mode and ACL
   (`chown --reference`, `chmod --reference`, ACL cloned from the backup). A write that
   strips `mcpbroker`'s read access took this room down for 3 h 32 min on 2026-09-21.
4. Never hand-edit computed state to make an item look done. State is computed by
   `promoteEvidence()` in
   `environment-ecosystem/packages/knowledge-core/src/index.mjs`. You produce evidence;
   the code decides the state. Editing a state file to say "verified" is a failure.
5. Quarantine, never delete. Anything you replace goes to a dated
   `.quarantine/<name>-<UTC timestamp>/` with a note saying what it was, where it came
   from and how to restore it.
6. One writer per file. Serialize edits to `registry/mcp.registry.json`,
   `SSOT/PRODUCT_CATALOG.json` and `packages/source-adapters/src/index.mjs`.
7. Do not repair unrelated defects you find. Name each one in one line in the report
   and move on; the owner decides.
8. Two attempts per item, then stop on that item and record it as BLOCKED with the
   evidence of both attempts. No unbounded loops, no retries with no new information.

### 2. The promotion contract (read this; it defines done)

An item leaves `PENDING_CRITICAL` only when all six gates are true:

`source_complete`, `tests_passed`, `installed_runtime_verified`, `end_to_end_verified`,
`authority_satisfied`, `privacy_passed`

`promoteEvidence(record, gateResults, {checkedAt, receipt})` returns
`VERIFIED_CRITICAL` when `missing.length === 0`, and otherwise returns
`PENDING_CRITICAL` **with the list of missing gates**. `missing` is the acceptance
report for a failed item — quote it verbatim.

Who can promote what, today (verified 2026-12-06 by reading the adapters):

| Tier | Items | Promotion path that exists today | What you must do |
|---|---|---|---|
| A | 38 MCP servers | `collectMcpRegistryEvidence` calls `promoteEvidence` **only** when the registry entry has `verification.state == "verified"` **and** `verification.receipt` | Verify the server end to end, then write that `verification` block into its registry entry |
| B | 10 products | `collectProductCatalogEvidence` calls `createEvidence` only — **no promotion path exists** | Implement one (see §4.B), with tests, then verify each product |
| C | 2 governance files | `collectGovernanceEvidence` calls `createEvidence` only — **no promotion path exists** | Implement one (see §4.C), with tests; governance promotion requires a human review receipt |

### 3. Work order (fixed; do not reorder)

1. `ssh floyd@100.78.109.105` — confirm `hostname` says `inference`.
2. Read `/srv/organized/SERVER-MODEL.md` (263 lines) and
   `/srv/organized/services/MCP_SERVER_ROOM/AGENTS.md` (493 lines) in full.
3. Run the documented onboarding once:
   `cd /srv/organized/services/MCP_SERVER_ROOM && python3 scripts/onboard-check.py --harness <your-harness-id>`
   Success prints `RECEIPT harness=<id> passed=yes`. If it fails, stop and report that
   receipt — do not work on the room with a broken onboarding path.
4. Capture the starting state (this is your baseline, and the diff is your result):
   ```sh
   node /srv/organized/services/MCP_SERVER_ROOM/environment-ecosystem/runners/environment-runner/src/cli.mjs scan --quiet
   ```
   then read the pending list through the room gateway (thin-client SSH route):
   ```sh
   ssh -T inference exec env MCP_GATEWAY_ROOT=/srv/organized/services/MCP_SERVER_ROOM \
     /usr/local/bin/node /srv/organized/services/MCP_SERVER_ROOM/mcp-gateway/dist/index.js
   ```
   and call `call_tool` with `server=environment-ecosystem`, `tool=get_pending_critical`.
   Save the raw JSON to `evidence/room-pending-critical-start.json`.
5. Work Tier A → Tier B → Tier C (§4). Keep one row per item in §7's table.
6. Re-scan and re-read the pending list after each tier. The item count must fall by
   exactly the number of items you claim fixed. A count that does not move means the
   promotion path is still missing — find out why before continuing.
7. Finish with §8's completion contract.

### 4. Per-tier procedure

#### A. MCP servers (38)

For each `mcp:<id>` in the inventory, in inventory order:

A1. Identify the server: `registry/mcp.registry.json` entry for `<id>` (command, transport, owner, tools). Note the entry's current owner/group/mode before you touch it.
A2. Probe it through the room gateway — `health_check {server}`. Record `reachable`, `live`, `tools`.
A3. Exercise it for real: call one read-only tool of that server and record the outcome. A catalog entry proves inventory presence, not that the server works. If the server cannot be reached or has no usable tool, that is not a failure of your work: mark it BLOCKED with the exact error and move on.
A4. Only when A2 and A3 both succeeded, write into that server's registry entry:
   ```json
   "verification": { "state": "verified", "receipt": "<path or id of the evidence row>", "checkedAt": "<UTC ISO-8601>" }
   ```
   The receipt must point at something that exists and can be re-read later (a file under `evidence/`, or a dated id written to the room's evidence log). A receipt string that names nothing is not a receipt.
A5. Write mode-preserving: dated `cp -p` backup of `registry/mcp.registry.json` first; then in-place write; then `chown --reference` + `chmod --reference` from the backup and clone the ACL; then re-parse the JSON and confirm the count of consumers and servers is unchanged and the file's mode/owner/inode match the backup.
A6. Re-scan; confirm this `mcp:<id>` left the pending list.

Never fabricate A3. "It should work" is not evidence; the receipt must point at an
actual tool result.

#### B. Products (10)

The adapter has no promotion path, so the deterministic fix is code, then data:

B1. In `environment-ecosystem/packages/source-adapters/src/index.mjs`, extend `collectProductCatalogEvidence` to promote a product record when its catalog entry carries the same `verification` block used for Tier A — and add the missing evidence the room's own risk register demands (risk B-004): source, resolved executable, version, identity and health recorded separately, not merged into one field.
B2. Add tests in `environment-ecosystem/tests/` covering: promotion with a complete verification block → `VERIFIED_CRITICAL`; promotion with a missing gate → `PENDING_CRITICAL` and `missing` lists that gate; a product whose executable does not exist stays pending. A test that only asserts "it does not throw" is not a test.
B3. Run the suite: `cd environment-ecosystem && node --test tests/` (use the project's own runner if it defines one — read `package.json` first). All tests must pass; record the command and the pass count.
B4. Then verify each of the 10 products for real: resolve its command, check it exists and is executable, run its `--help` or `--version`, and exercise one real operation end to end. Record source, resolved executable, version, identity and health as separate receipts.
B5. Write the `verification` block into each product entry in `SSOT/PRODUCT_CATALOG.json` — same mode-preserving discipline as A5 — then re-scan and confirm each `product:<id>` left the pending list.

#### C. Governance files (2)

These two are `governance-file:/Users/floyd/AGENTS.md` and
`governance-file:/Users/floyd/.codex/AGENTS.md`. Their rule is deliberate: "Any changed
revision remains pending until its rules are reviewed and promoted." Promotion must be
a human review, never automatic.

C1. Implement a promotion path for governance records that requires a review receipt naming the reviewed revision's sha256, the reviewer, the date and the checks performed — mirroring Tier A's `verification` block so the code, not the model, decides the state. The receipt must be supplied by a human; the code must refuse to promote without it.
C2. Tests, as in B2: a governance record with a valid review receipt promotes; one without stays pending with `missing` naming `authority_satisfied`; a record whose sha256 does not match the file on disk stays pending.
C3. Do **not** rewrite the governance files in this task. The pending state of these two items is the correct state until the owner has reviewed the replacement content and the owner's review receipt is recorded. If the owner's replacement content is not yet in place, that is the expected end state — report it as such, and state exactly what receipt is needed and by whom.

### 5. Scope boundaries

- In scope: the 50 items; the three files named above (`registry/mcp.registry.json`,
  `SSOT/PRODUCT_CATALOG.json`, `packages/source-adapters/src/index.mjs` and their tests);
  the room's evidence log and change log.
- Out of scope, but report in one line each if observed: broker unit state, the room's
  open hardening list in §4 of the room AGENTS.md (items 1–9), the dead
  `mac-mini-SanDisk1Tb` automount, AppArmor profile content, anything under
  `/home/douglas`.
- Never change the deletion-gate behavior or any harness policy as part of this task.

### 6. Evidence rules

Every claim you make needs a receipt: the command you ran, its output, the host, the
UTC timestamp, and the file or id it points at. Use `checked` / `reported` / `inferred`
labels exactly as the room AGENTS.md uses them. A failed check is recorded as a failure
with its output — never summarized as a pass.

### 7. Per-item record (one row per item, 50 rows)

| item id | tier | check command(s) | expected | actual | missing gates (from `promoteEvidence`) | receipt path | host | UTC date |

### 8. Completion contract

Do not claim completion unless all of these are true, each with a receipt:

1. `get_pending_critical` returns **0 items** from the Tier A set (or the exact list of
   Tier A items that are BLOCKED with their verbatim error).
2. For every item claimed fixed, the promotion was computed by `promoteEvidence` with
   `missing.length === 0`, and the item is absent from the pending list after a fresh
   scan — not merely written to a file.
3. `registry/mcp.registry.json` and `SSOT/PRODUCT_CATALOG.json` still parse, with
   unchanged consumer/server counts, and their owner/group/mode/inode match their
   dated backups.
4. The environment-ecosystem test suite passes, with the command and pass count recorded.
5. The room's `AGENTS.md` has one dated change-log entry naming what changed, what was
   verified, what was not touched, and the restore path for every backup taken.
6. The remaining blockers are listed as: item id, cause, exact next action, and who
   owns it.

Write the summary as: baseline pending count → final pending count, items fixed by
tier, items blocked with causes, files written with their backups, and the next action.
State plainly what you did **not** verify.

---

## Notes for the owner (not part of the prompt)

- The 50 items are not 50 identical bugs. 38 are a data gap with an existing promotion
  path (Tier A: verify each server, then write one `verification` block per registry
  entry). 12 are a **code gap**: the product and governance collectors never call
  `promoteEvidence`, so those items cannot leave `PENDING_CRITICAL` no matter what an
  agent writes into the catalog. Tier B/C therefore include implementing that path with
  tests. This is why the items "keep being left broken": no amount of verification
  would clear them.
- The 2 governance-file items are the AGENTS.md swap itself. Their design says a changed
  governance revision stays pending until reviewed and promoted — so after the swap,
  expect them to re-appear as pending until the owner's review receipt exists. The
  prompt therefore stops at "report the receipt needed", not "make them green".
- Parallelism is safe only across tiers and across servers whose registry entries are
  written by different agents; the registry, the product catalog and the adapter file
  are single-writer resources.

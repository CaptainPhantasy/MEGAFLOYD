# Room campaign — status 2026-12-06 21:35Z

## Done and verified

| Item | Result | Receipt |
|---|---|---|
| Part 0 backups | 4 files copied with sha256 | `/srv/organized/backup-local/room-campaign-20261206T213040Z/` |
| Tier A sweep | 38 servers probed live: 16 reachable, 22 auth-blocked | `evidence/room-campaign-20261206/tierA-sweep.json` on the server |
| Tier A promotion | 8 servers verified with real tool results and promoted (verification blocks, mode 674 and owner preserved; consumers 52 / servers 89 unchanged; 11 verification blocks total) | registry write 21:34Z |
| Pending drop | the 8 promoted items left the pending list; verifiedCount rose to 16 | scan snapshot-b51164198304df32 |
| True backlog size | **99 pending**, not 50 — the 50 the agents kept quoting is one page of the list | scan + get_pending_critical |
| `claude` harness on the Mac | repointed from the dead `/Volumes/organized` SMB path to the SSH thin-client route; handshake verified (`mcp-gateway 2.0.0`) | backup `.claude/mcp.json.bak-claude-gateway-ssh-20261206T163504Z` |

Promoted (8): gemini-echo-mcp, floyd-supercache-server, floyd-terminal-server, context-singularity-v2, floyd-safe-ops-server, floyd-http-server, plugin-xcodebuildmcp, plugin-codex-security.

## Blocked, with cause

| Class | Servers | Cause | Next action |
|---|---|---|---|
| auth | 22 external connectors (airtable … zoom) | credential missing/rejected/malformed for this gateway | owner/provider OAuth or broker-managed scoped credential |
| OAuth missing | gmail, google-calendar | Google returned "Request is missing required authentication credential" | OAuth consent per connector |
| tool-name drift | google-drive, shopify, openai-api-key-local-confirmation | registry tool names no longer match the live servers (`UNKNOWN_TOOL`, `-32602 Tool not found`) | regenerate those entries from live tool lists |
| needs valid args | creative_production_mcp, dataAnalyticsWidgets, floyd-devtools-server | tools reject the placeholder args used in the sweep | call with real arguments, then promote |

## Needs root (all commands in one batch for the owner)

1. Tier B/C promotion code: `packages/source-adapters/src/index.mjs` and POSIX-visible tests are root-owned (root:root 674). The patch is prepared; it needs root to install.
2. `SSOT/PRODUCT_CATALOG.json` and `SSOT/VERIFIED_BASELINE.json` — same ownership.
3. Broker: `/health` reading the registry; write-path permission preservation; unit ordering after tailscaled. All root-owned service code.
4. `systemctl` actions: primary broker restart, failback drill.
5. `/home/floyd/AGENTS.md` (root-owned, 20682 bytes) and `/home/douglas/AGENTS.md` (douglas-owned, 15303 bytes) drifted from the canonical 16162-byte law.

## Needs an owner decision

1. **Dangling credential id.** `opencode-api-key` is referenced by six consumers but no longer exists. Removing it empties the scope of `kimi`, `dlaude` and `zlaude`, whose only entry it is. Choose the real credential id for each: megafloyd, claude, claudx, kimi, dlaude, zlaude.
2. **Lease TTL.** The registry generator requests 604800 s; consumers cap at 900–3600 s (validator warns on every one). Set the generator to the smallest consumer TTL, or raise the caps deliberately.

## Verified facts this campaign confirmed

- The gateway's cached summary disagrees with live checks (32 of 68 cached-reachable; live sweep adds 8).
- The pending count is a page length (50) of a 99-item backlog.
- The broker's tailnet listener is up; its root path 404s while `/health` answers 200 on the Caddy vhost.
- The registry is writable by floyd; the environment-ecosystem and broker code are not.


## Update 2026-12-06 21:57Z

Numbers: pending **99 → 82**, verified **16 → 33**. Promoted 25 items total: 10 servers (batch 1), 9 servers (batch 2), 6 products.

Root access: works through the owner-primed `~/.askpass-value` with `SUDO_ASKPASS=$HOME/askpass.sh sudo -A`.

Code installed (root, mode 674 and inode preserved, 20 tests pass):
- `collectProductCatalogEvidence` now promotes when a product carries a `verification` block (receipt-based; does not depend on the product's path existing on the server).
- `collectGovernanceEvidence` now promotes only when `SSOT/GOVERNANCE_REVIEWS.json` holds a review whose sha256 matches the file on disk and names a reviewer. No review, no promotion — by design.

Products verified on mac-mini (6 of 10): casper, qglm, terminalone (`t1`), ff, cursem-ide, codebase-cartographer. Catalog paths corrected to the real binaries. Not verified: aterm, cohort, oracle (not present at the catalog path or standard bin dirs on mac-mini), legacyai-space (no path; it is a service).

Remaining 82 pending, by cause:
- 22 MCP servers: auth rejected/missing (external connectors) — needs provider credentials or OAuth consent.
- 14 MCP servers: reachable, but no read-only tool name and no safe default arguments found in the registry, the harvested index or `search_tools` — needs one known-good call per server.
- Remaining registry servers: not reachable from the server gateway (Mac-only or offline).
- 4 products: aterm, cohort, oracle, legacyai-space.
- 2 governance files: awaiting the owner's review receipt (correct state).
- Baseline items: unchanged.

Evidence written under `/srv/organized/services/MCP_SERVER_ROOM/evidence/room-campaign-20261206/` (`tierA-sweep.json`, `products.json`, `mcp-batch2.json`). Backups under `/srv/organized/backup-local/room-campaign-20261206T213040Z/` with `SHA256SUMS`.

# FLOYD.md guide verification — evidence record

Host of record: mac-mini (Mac-mini.local). Date: 2026-12-02. Source document: /Volumes/SanDisk1Tb/MEGAFLOYD/FLOYD.md (guide) → corrected edition written to /Volumes/SanDisk1Tb/MEGAFLOYD/TempAgents.md. AGENTS.md and claude.md left untouched (owner instruction, cmp-verified identical to each other before and after).

One row per check. "not re-probeable" rows carry their cause; they retain the 2026-11-16 evidence from the guide and are not upgraded to current truth.

| Claim (rule/map) | Command or observation | Output excerpt | Host | Date |
|---|---|---|---|---|
| mac-mini hostname | `hostname` | `Mac-mini.local` | mac-mini | 2026-12-02 |
| mac-mini tailnet IP (map said 100.91.82.106) | `tailscale ip -4` | `100.108.186.18` (stale documented value) | mac-mini | 2026-12-02 |
| MagicDNS names | `tailscale status --json` | Self DNS `mac-mini.tail58d565.ts.net.`; peer `inference.tail58d565.ts.net. True` | mac-mini | 2026-12-02 |
| inference online/direct | `tailscale status` | `100.78.109.105 inference ... active; direct 192.168.1.39:41641` | mac-mini | 2026-12-02 |
| Internal-drive space (rule 18 said 23 GB) | `df -H /System/Volumes/Data` | `494G 386G 80G 83%` | mac-mini | 2026-12-02 |
| Design Studio entry (map) | `ls /Volumes/Storage/Legacy_Design_Studio/README.md` | path exists | mac-mini | 2026-12-02 |
| Workshop dir (map) | `ls -d /Volumes/SanDisk1Tb/FLOYD-Capability-Workshop` | path exists | mac-mini | 2026-12-02 |
| /srv only on inference (rule 17) | `ls /srv` | `No such file or directory` | mac-mini | 2026-12-02 |
| Mac launchers are symlinks into /opt/clitools-cache (rule 17) | `stat -f %HT` + `readlink` per launcher | six symlinks → `/opt/clitools-cache/<TOOL>/...`; qglm regular; lgcy ABSENT | mac-mini | 2026-12-02 |
| Mac launcher --help (rule 17) | `--help` loop | exit 0 for all seven installed | mac-mini | 2026-12-02 |
| Mac ports 3000–3010 empty (rule 49) | `lsof -nP -iTCP:3000-3010 -sTCP:LISTEN` | no output, exit 1 | mac-mini | 2026-12-02 |
| Docker = OrbStack (rule 51) | `docker context show; docker info --format ...` | `orbstack`; `server=29.4.0 os=OrbStack` | mac-mini | 2026-12-02 |
| Secret broker direct (rule 50 said dead since 2026-11-15) | python urllib GET http://100.78.109.105:9717/health | HTTP 200 `{"ok": true, "registryPath": "/srv/organized/services/registry/mcp.registry.json", ...}` | mac-mini→inference | 2026-12-02 |
| Secret broker vhost route (rule 50 said alive) | python urllib GET http://100.78.109.105/ with `Host: secretbroker` | HTTP 404 Not Found | mac-mini→inference | 2026-12-02 |
| /srv/organized/services exists on inference | via broker response field | `registryPath: /srv/organized/services/registry/mcp.registry.json` | inference (reported by broker) | 2026-12-02 |
| 3001 identity (rule 49) | HTTP GET :3001 | 200, title `Uptime Kuma` | mac-mini→inference | 2026-12-02 |
| 3002 identity (rule 49) | HTTP GET :3002 | 200, title `Karakeep` | mac-mini→inference | 2026-12-02 |
| 3003 listens (rule 49) | python socket connect + HTTP GET | TCP connect OK; plain HTTP → TLS alert internal error | mac-mini→inference | 2026-12-02 |
| 3005 listens (rule 49) | python socket connect + HTTP GET | TCP connect OK; GET / times out (no plain HTTP answer) | mac-mini→inference | 2026-12-02 |
| 10511 identity (rule 49) | HTTP GET :10511 | 200, title `Floyd Desktop` | mac-mini→inference | 2026-12-02 |
| Inference→Mac mounts (rule 19) | `ls /Volumes/floyd/mounts` (inference home share on Mac) | mac-mini, mac-mini-applebottom, mac-mini-SanDisk1Tb, mac-mini-STABLE, mac-mini-STABLE-Data, mac-mini-Storage, macbook-air, macbook-pro | inference (via share) | 2026-12-02 |
| SanDisk1Tb mount on inference (rule 52 hazard) | `ls /Volumes/floyd/mounts/mac-mini-SanDisk1Tb/` | empty (only . and ..) while Mac-side workshop exists | inference (via share) | 2026-12-02 |
| Storage mount reads correctly | `ls /Volumes/floyd/mounts/mac-mini-Storage/` | populated (Legacy_Design_Studio visible) | inference (via share) | 2026-12-02 |
| claude.md is alias of AGENTS.md | `cmp -s claude.md AGENTS.md` | IDENTICAL | mac-mini | 2026-12-02 |
| environment-ecosystem briefing route (rules 11/13/14) | gateway health_check | BACKEND_CONNECT_FAILED, MCP error -32000 Connection closed | via gateway | 2026-12-02 |
| skill-loader backend (rule 15) | gateway health_check | BACKEND_CONNECT_FAILED, Connection closed | via gateway | 2026-12-02 |
| prompt-library-server backend (rule 16) | gateway health_check | BACKEND_CONNECT_FAILED, Connection closed | via gateway | 2026-12-02 |
| Gateway catalog itself | gateway list_servers | 50 servers listed | via gateway | 2026-12-02 |
| Inference CLI launchers incl. lgcy (rule 17, inference half) | not re-probeable | ssh blocked by harness tool policy; no /srv share on Mac | inference | last 2026-11-16 |
| Room /srv subpaths (map: instructions, env index, gateway dist, onboard-check, skill-loader, prompt-library, CLITOOLS, PORT_REGISTRY.md, agent-memory) | not re-probeable | same cause as above; standing 2026-11-16 evidence retained | inference | last 2026-11-16 |
| Inference Node path (map) | not re-probeable | /home/linuxbrew/.linuxbrew/bin/node is outside the floyd home share; no route | inference | last 2026-11-13 |

## Findings that changed the guide (fixed in TempAgents.md, change record 2026-12-02)

1. mac-mini tailnet IP changed: 100.91.82.106 → 100.108.186.18.
2. Secret broker routes reversed: direct :9717 alive (200), Caddy vhost dead (404). Rule 50 and map rewritten.
3. Rule 18 space figure stale: now 80G available on the Data volume; external-drive rule unchanged.
4. Rule 49 identities re-probed and confirmed; 3003 speaks TLS, 3005 answers TCP only.
5. New data: eight inference→Mac mounts (mac-mini root, applebottom, SanDisk1Tb, STABLE, STABLE-Data, Storage, macbook-air, macbook-pro).
6. Defect: inference's view of mac-mini-SanDisk1Tb is empty (stale mount) while the Mac side is intact. Repair = remount on inference. Nothing quarantined; nothing deleted.
7. Route failures recorded for environment-ecosystem, skill-loader, prompt-library-server through this harness's gateway; recorded as route state, not service death (shared system).

## Appendix — 2026-12-06 receipts (onboarding, route fix, mount root cause)

All commands run over the floyd-terminal SSH session to floyd@100.78.109.105 (session inference-fix, pid 88707) unless marked Mac-side. Host clock: inference reported Sun Dec 6 07:46 UTC 2026.

| Claim | Command or observation | Output excerpt | Host | Date |
|---|---|---|---|---|
| Onboarding completed (rules 11–14) | `python3 scripts/onboard-check.py --harness crush` | `[OK] x6 … RECEIPT harness=crush passed=yes finished=2026-12-06T07:49:06+00:00`; briefing snapshot=snapshot-3c683643f64694c7, ack 2026-12-06T07:49:06.314Z | inference | 2026-12-06 |
| Room instructions current (map) | `wc -l …/MCP_SERVER_ROOM/AGENTS.md` + read in full (3 chunks) | `493` lines; §3 Reach + §4/§5 audited | inference | 2026-12-06 |
| Fleet law read | `sed -n '1,263p' /srv/organized/SERVER-MODEL.md` | 263 lines, RATIFIED 2026-09-25 | inference | 2026-12-06 |
| Crush gateway defect (why room backends failed) | Mac-side: read ~/.config/crush/crush.json | mcp-gateway = local `/Users/floyd/.local/share/mcp-fleet/…`, env MCP_SECRETS_FILE=/Volumes/organized/… (dead share), MCP_SECRET_BROKER_URL=http://secretbroker (dead vhost) | mac-mini | 2026-12-06 |
| Crush gateway route fix | python rewrite of crush.json mcp-gateway entry → `/usr/bin/ssh -T … inference exec env MCP_GATEWAY_ROOT=… node …/dist/index.js` | backup `crush.json.bak-crush-gateway-ssh-20261206T025537Z`; mode 755 preserved; JSON re-parse OK | mac-mini | 2026-12-06 |
| New route verified live | spawn exact configured command; JSON-RPC initialize + tools/call list_servers | `initialize -> mcp-gateway 2.0.0`; `list_servers -> 68 servers`; environment-ecosystem / skill-loader / prompt-library-server all in catalog | mac-mini→inference | 2026-12-06 |
| Room Reach correction + change log | python in-place patch of room AGENTS.md | `WROTE mode=674 size=66803 (was 65510) inode_changed=False`; second entry `WROTE mode=674 size=68278`; backup `AGENTS.md.bak-crush-onboard-20261206T0755Z` | inference | 2026-12-06 |
| SanDisk1Tb automount dead | `systemctl status 'home-floyd-mounts-mac\x2dmini\x2dSanDisk1Tb.automount'` | `Active: inactive (dead) (Result: mount-start-limit-hit) since Wed 2026-12-02 09:07:16 UTC; 3 days ago` | inference | 2026-12-06 |
| Mount unit identity | `systemctl cat` (fstab-generated) | `What=floyd@Mac-mini.local:/Volumes/SanDisk1Tb … Type=fuse.sshfs` with IdentityFile/allow_other/uid=2000 | inference | 2026-12-06 |
| ssh to Mac works | `ssh -o BatchMode=yes -i id_ed25519 floyd@Mac-mini.local true` | `SSH-TO-MAC OK` | inference→mac-mini | 2026-12-06 |
| User-side mount blocked (4 variants) | sshfs with fstab options; ± allow_other; bash -lc; USER/LOGNAME env | all: `fusermount3: could not determine username`, exit 1 | inference | 2026-12-06 |
| Root cause of mount block | `journalctl -k … grep apparmor` | `apparmor="DENIED" operation="connect" profile="fusermount3" name="/run/samba/winbindd/pipe" fsuid=0` (×2, 07:53:46Z) | inference | 2026-12-06 |
| sudo boundary | `sudo -n true` | `sudo: interactive authentication is required`, exit 1 | inference | 2026-12-06 |
| polkit boundary | `systemctl start <automount>` as floyd | `Access denied … requires interactive authentication`; empower.rules = group `empower` only; `getent group empower` empty | inference | 2026-12-06 |
| Fuse2 fallback failed | shim `fusermount3` → `exec /usr/bin/fusermount` | same `fusermount3: could not determine username` (sshfs invokes fusermount3 regardless); shim removed after test | inference | 2026-12-06 |

Named root remedy (not executable by this session): `systemctl reset-failed 'home-floyd-mounts-mac\x2dmini\x2dSanDisk1Tb.automount' && systemctl start 'home-floyd-mounts-mac\x2dmini\x2dSanDisk1Tb.automount'`.

Harness tooling defect (observed, worked around): floyd-terminal interact_with_process prepends a stray character to sent input (remote bash logged `nhostname`, `nsed`); leading-newline workaround used throughout. Owner of that MCP server decides the fix.

## Fix verification — SanDisk1Tb mount (2026-12-06 08:49 UTC)

Owner executed the named root remedy from their Mac: `ssh -t inference 'sudo systemctl reset-failed "home-floyd-mounts-mac\x2dmini\x2dSanDisk1Tb.automount" && sudo systemctl start …'`. Verified from inference via the floyd-terminal SSH session (inference-verify, pid 12722):

| Check | Output excerpt | Date |
|---|---|---|
| automount state | `Active: active (running) since Sun 2026-12-06 08:48:15 UTC; 54s ago` (Invocation f7e1f936fc9c4a6ab9c29cfd8cad5636) | 2026-12-06 |
| mount trigger live | `findmnt` → `/home/floyd/mounts/mac-mini-SanDisk1Tb systemd-1 autofs rw,relatime,fd=243,…` | 2026-12-06 |
| listing populated | `317Plumber-Evidentiary-Dossier-2026-11-27 … ATerm, Applications, BLEED, BOUNTYHUNTER, BUILT_SITES …` | 2026-12-06 |
| workshop path present | `/home/floyd/mounts/mac-mini-SanDisk1Tb/FLOYD-Capability-Workshop` (ls -d exit 0) | 2026-12-06 |

TempAgents.md updated to fixed (map entry, rule 52 case history, verification table, 2026-12-06 change record). Remaining open item: optional AppArmor durability for user-side fuse mounts (named in rule 52).

## AppArmor user-mount repair — receipts (2026-12-06)

| Step | Command | Result | Host | Date |
|---|---|---|---|---|
| Owner attempt 1 | append 2 rules via `>> /etc/apparmor.d/fusermount3` + reload | rules landed AFTER closing brace; `Job for apparmor.service failed` | inference | 2026-12-06 08:54 |
| Script v1 (sudo bash fix-fusermount3-apparmor.sh) | python moves rules inside braces, cp -p backup, reload | `PROFILE FIXED` then reload failed again | inference | 2026-12-06 08:55 |
| Parse check without root | `apparmor_parser -Q -r /etc/apparmor.d/fusermount3` | exit 0 — profile valid; reload failure therefore elsewhere | inference | 2026-12-06 08:56 |
| Root diagnostic (script v2) | parse + targeted load + all-profiles check | `OUR PROFILE PARSES OK`, `PROFILE LOADED`; only broken file = `/etc/apparmor.d/fusermount3.bak-winbind-allow-20261206T085448Z` (contains attempt 1's stray lines; service parses every file in that dir) | inference | 2026-12-06 |
| Live user-mount test | `sudo -u floyd sshfs … floyd@Mac-mini.local:/Volumes/Storage /home/floyd/tmp-fuse-test.*` | `USER MOUNT OK`; listing shows Storage contents (11labs, A-TEAM, ACE API TOOLS) | inference | 2026-12-06 |
| Test unmount | `fusermount3 -u` | `Device or resource busy` (script aborted on set -e); agent cleaned via `fusermount3 -uz` + rmdir → `CLEANED` | inference | 2026-12-06 08:57 |
| Pending owner step | `sudo mv /etc/apparmor.d/fusermount3.bak-winbind-allow-…Z /root/repair-backups/ && sudo systemctl reload apparmor` | expected `RELOAD OK`; kernel already runs the fixed profile via targeted load | inference | pending |

Security pre-check recorded before the change: no new data access (same SSH keys reach the same files), no new root power (sudo/polkit/empower untouched), identity lookups were never privileged, mounts forced to safe defaults (nosuid/nodev), mountpoints restricted to the invoking user's own directories.

Process defects recorded honestly: root commands requested before self-validating the parse (apparmor_parser -Q needs no root); non-root all-profiles loop produced cache-denial noise marking every file broken — root diagnostic identified the single true offender.

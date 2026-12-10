# Desktop bootstrap refusal and config audit repair — 2026-12-09

Host: Mac-mini.local (macOS 27.3), account `floyd`, project root
`/Volumes/SanDisk1Tb/MEGAFLOYD`. Times UTC unless noted.

## 1. Reported symptom

MegaFloyd desktop 2026.11.28 (Electron 43.7.3, engine 2.0.2) showed this banner
on every launch instead of opening the app:

> Could not verify which store owns session
> ed8b81b0-8be6-46e3-b489-6234e4f10336: no chassis database found. Refusing to
> open a possibly empty transcript.

The same session was refused at every boot: `desktop.log` records
`deep link session refused … owner=unknown engine=missing chassis=unknown` on
2026-12-02 (six times), 2026-12-07 and 2026-12-09.

## 2. Root causes (checked)

1. **The desktop never told the store check where the store is.**
   `desktop/desktop/src/main.mjs` called
   `chassisDbCandidates({ workspace, home })` with no data directory.
   `chassisDbCandidates` returns `[]` without one
   (`desktop/desktop/src/session-store.mjs:12`), so `dbPath` was always `null`
   and `lookupChassisSession` returned `unknown / no chassis database found`.
   The Go engine had already reported the real store in its handshake
   (`runtime.data_dir` = `…/data/workspaces/0eab…/floyd.db`), but nothing read
   it. Result: every engine miss was reported as "ownership unknown", never as
   "not found".
2. **The dead session id was saved permanently.** `navigation.json` still named
   session `ed8b81b0…`; the desktop only rewrites navigation after a successful
   open, so the refusal repeated on every launch.
3. **The session itself no longer exists.** The workspace store
   `…/data/workspaces/0eab…/floyd.db` contains one session (`55e35285…`,
   created 2026-12-02T09:02:50Z) and no `ed8b81b0…` row; no `floyd.db` under
   `~/.megafloyd` contains it as a live row. The store was recreated at
   09:02:50Z, which is exactly when the refusals began.

## 3. Repairs

Desktop (`desktop/desktop/src`):

- `session-store.mjs` gains `resolveChassisDb({ runtime, dataDir })`. The
  engine-reported `data_dir` wins; a requested data dir is only a fallback;
  a relative report is rejected.
- `main.mjs` `routeSession` uses that function, so the second store is really
  inspected.
- `main.mjs` gains `forgetSavedSession(id)`: a session that no store can
  produce (`owner = none`) or that provably belongs to the CLI store
  (`owner = chassis`) is dropped from `navigation.json`, so a dead link fails
  once instead of forever. An `unknown` result (transient engine fault) keeps
  the pointer for a retry.
- The refusal log line now includes `db`, the store that was checked.

TUI (`floyd-go`):

- `internal/ui/dialog/config_audit.go` now audits only what MegaFloyd loads, in
  load order: system, global config, global shell rc, global data, project
  configs, and the workspace data file. It reports each path with an existence
  state, lists the MCP servers each JSON file defines, and reports duplicates
  only when one name is defined in more than one loaded file.
  It no longer calls another application's `~/.claude/mcp.json` or
  `~/.config/claude-code/mcp.json` "orphaned": only a leftover
  `~/.floyd/mcp.json` is reported, as a legacy file with a merge hint.
  The summary counts duplicates from the real files instead of asserting
  "0 duplicate servers" unconditionally.
- `internal/ui/model/ui.go` passes the workspace working directory and the
  resolved data directory; the old single-file project lookup is gone.
- `internal/megafloyd/dirs.go` rejects a non-absolute `MEGAFLOYD_HOME` or
  `MEGAFLOYD_*_DIR` override instead of silently binding state to the process
  working directory, and `internal/cmd/root.go` prints that error before any
  command runs.

Installer (`scripts/install-megafloyd.sh`):

- `backup_if_exists` no longer moves a second same-second backup inside the
  first backup directory.
- `verify_install` checks that the installed binary reports the version that
  was built, not just that it answers.
- `write_build_receipt` writes `<prefix>/libexec/megafloyd/build-receipt.json`
  with ref, commit, dirty flag, target, binary SHA-256 and install time, so a
  remote operator can tell which source is installed.
- `cleanup` removes its own temp directory wherever `TMPDIR` points
  (previously it only cleaned `/tmp` and `/var/tmp`, so macOS runs leaked a
  directory per install).

Test hygiene: `go test ./...` failed on this machine for reasons unrelated to
the code paths under test, because tests read the operator's live config and
registry through inherited `FLOYD_*` overrides.

- `floyd-go/internal/cmd/projects_test.go` wrote a `/test/project` row into the
  real `~/.megafloyd/data/projects.json`; it now clears `FLOYD_GLOBAL_DATA`.
- `floyd-go/internal/backend/backend_test.go` (`xdgIsolated`) and
  `floyd-go/internal/workspace/multiclient_integration_test.go` (`xdgIsolate`)
  inherited `FLOYD_GLOBAL_CONFIG`, so `TestFirstWinsMismatch_NoLogWhenIdentical`
  and `TestClientWorkspace_ConfigChangedRefreshesSiblingCache` failed or passed
  depending on the operator's config. Both helpers now clear the
  `FLOYD_*`/`MEGAFLOYD_*` overrides after isolating `HOME` and the XDG dirs. The wrongly written row was removed from the live registry; the file
before removal is preserved at
`/Users/floyd/.megafloyd/data/projects.json.bak-test-pollution-20261209T005008Z`.

Live state repair: `~/.megafloyd/desktop/navigation.json` no longer contains
`session_id`; the prior bytes are preserved at
`~/.megafloyd/desktop/navigation.json.bak-stale-session-20261209T005058Z`.

## 4. Verification (checked)

- `desktop/desktop`: `node --experimental-vm-modules --test test/*.test.mjs`
  → 60 tests, 60 pass. New cases: the store comes from the engine handshake;
  a session no store can produce is refused once and forgotten; an unknown
  result keeps the pointer.
- `floyd-go`: `go build ./...` exit 0; `go vet` clean on the changed packages;
  `go test ./internal/config/... ./internal/megafloyd/... ./internal/megafloydweb/... ./internal/ui/...`
  all ok; `go test ./internal/cmd/` ok; `go test ./...` completes with no
  failing package (the two environment-dependent failures above are fixed).
- Installer: `bash -n` clean; `--dry-run` completes and removes its temp
  directory on macOS; a real install into `/tmp/mf-install-test` downloaded Go
  1.26.6, built `a2f413d-dirty`, installed the binary and launcher, and passed
  its own version check. The receipt it wrote:
  `{"product":"megafloyd","version":"a2f413d-dirty","source":"checkout",
  "ref":null,"branch":"fix/model-defaults-subagents-configured-providers",
  "commit":"a2f413d54214e066f7980222d05252c9c04ceb2b","dirty":true,
  "target":"Darwin-arm64","binary_sha256":"5f67f633…","installed_at":
  "2026-12-09T00:53:24Z"}` (validated with `python3 -m json.tool`).
- The desktop fix is not in the installed bundle: the running release
  `2026.11.28-megafloyd-20261128T065434Z` was built from `08e0397` and ships
  the old `app.asar`. A new release build is required for the code fix to run;
  the live `navigation.json` repair stops this particular error on the next
  launch of the current build.

## 5. Not done / open

- Releasing: `make -C desktop build` needs `desktop/desktop/vendor/
  Kimi-3.2.17-arm64.app`, which is not present, and the release requires a
  matching rebuilt web bundle and provenance. The code fix is complete and
  tested but is not installed until that build is produced.
- The remote installer builds `--ref main`. These fixes live on
  `fix/model-defaults-subagents-configured-providers`; they reach a remote
  install only after the branch is merged (or the installer is run with
  `--ref <that branch>`).
- The audit screenshot also showed the global config path as
  `/w/Users/floyd/.megafloyd/config/floyd.json`. That prefix could not be
  reproduced: the installed binary's `config path` prints
  `/Users/floyd/.megafloyd/config/floyd.json`, `/w` does not exist on this
  host, and `MEGAFLOYD_HOME` and `FLOYD_GLOBAL_CONFIG` are absolute. If the
  line reappears with the fixed build, the display now names a relative or
  missing path as such instead of showing a check mark.

## 6. Release built, verified and installed

Release identity: `2026.12.9-megafloyd-20261209T121854Z` (version `2026.12.9`,
build id `megafloyd-20261209T121854Z`, source commit
`a4fbf55c0e106276beb8dfb0717d4dc5b288245b`).

Build inputs used: the Go engine was rebuilt from this checkout
(`scripts/build-megafloyd.sh --host`), signed with the persistent identity
(`scripts/sign-megafloyd-engine.mjs`), and embedded in a desktop bundle built by
`desktop/desktop/scripts/build.mjs`. The pinned Kimi base app
(`desktop/desktop/vendor/Kimi-3.2.17-arm64.app`) is absent from this machine, so
the builder used the installed canonical `MEGAFLOYD.app` as its base; the build
script supports that path and re-checked the bundle identifier before mutating.

Artifacts (`/Volumes/SanDisk1Tb/MEGAFLOYD/.tmp/release-megafloyd-20261209T121854Z/out`):

| File | SHA-256 |
|---|---|
| `megafloyd-darwin-arm64.tar.gz` (189,051,798 bytes) | `8876458eca5b40bdefe90a7c398acef1aa26ca70f5d8d302063af3303247b9a6` |
| `manifest.json` | `afc5ce8a4892412ab5c0f24e6a309f05892131a21f610302a43c4fe915c94e6c` |
| `install.sh` | `99966f72071723b68a76875bfe5f714bf367086811c710c0d930c8333a4ad9c2` |

Verification:

- `scripts/verify-megafloyd-package.py`: 5 of 5 checks pass (clean install,
  install validation, corruption rejection, post-switch rollback, `update`
  delegation).
- Installed bundle: `codesign --verify --deep --strict` passes; embedded
  `megafloyd --version` prints `MegaFloyd version 2026.12.9`; the packed
  `app.asar` contains `resolveChassisDb` and `forgetSavedSession`;
  `current/release.json` records engine SHA-256 `5df6f3ea…` and policy
  `5bf0bb4a…`.
- Installed at prefix `/Volumes/SanDisk1Tb/MEGAFLOYD`: `current` →
  `releases/2026.12.9-megafloyd-20261209T121854Z`, `MEGAFLOYD.app` →
  `current/MEGAFLOYD.app`, previous release kept as
  `current.20261209T122045153137Z.bak-release`.
- Activation not yet exercised: the running app (PID 3489) still serves the
  2026.11.28 bundle, and `install-receipt.json` records
  `runtime_restarted: false`. A restart is the remaining step.
- The package contains only `darwin-arm64`; `megafloyd-release.py package`
  refuses other targets ("this desktop package currently builds on
  darwin-arm64"), so a Linux artifact must come from a Linux build host.

## 7. Ubuntu install: `/web` and the browser client

Reported: on the Ubuntu host `/web` did not work, and the admin pane, plugin
catalog and other browser features were unusable; no Electron desktop package
was installed there.

Reproduced on the inference host (`floyd@100.78.109.105`, Linux 7.0.0, binary
`6ee4e30`):

    $ cd /tmp/webtest && megafloyd --web
    Web handoff failed: canonical MegaFloyd installation was not found beside this executable.

Cause: `megafloydhandoff.installed()` only recognised the macOS `.app` layout.
A Linux prefix install has `<prefix>/bin/megafloyd` and
`<prefix>/libexec/megafloyd/megafloyd`, which matched none of its branches, so
`/web` failed before it ever looked for a browser client. The installer also
installed no web assets and no node runtime, so even a matching layout would
have had nothing to serve.

Repair:

- `installed()` now recognises the prefix layout and the web handoff resolves
  node, the server and the bundle through the normal discovery
  (`MEGAFLOYD_WEB_*`, PATH, repository layout) instead of hard-coding paths
  that may not exist.
- `scripts/install-megafloyd.sh --with-web` checks Node >= 24.15, builds
  `floyd-code`, deploys it to `<prefix>/libexec/megafloyd/web`, links the node
  runtime at `<prefix>/libexec/megafloyd/bin/node`, and exports
  `MEGAFLOYD_WEB_NODE`, `MEGAFLOYD_WEB_SCRIPT` and `MEGAFLOYD_WEB_BUNDLE` from
  the launcher. `--node PATH` selects a specific runtime.

Verified on the inference host by running the fixed installer from branch
`fix/harness-and-linux-web` (`723688b`) with `--with-web --no-service-user
--prefix ~/.local`. It built and installed `MegaFloyd version 723688b`, the
web tree (`dist/main.mjs`, `dist-web/index.html`) and `bin/node`. A handoff in
a configured isolated home then succeeded:

    $ MEGAFLOYD_HOME=/tmp/mfhome MEGAFLOYD_WEB_PORT=58999 megafloyd --web
    Web UI: http://127.0.0.1:58999/sessions/81b09559-…
    $ python3 -c 'urllib.request.urlopen("http://127.0.0.1:58999/")'
    200, <!doctype html>…

Open finding on that host: a `megafloyd server` process started on 2026-12-08,
before this repair, is still serving the user's session and is reused by the
client even though its build differs, so that session's `/web` still reports
the old failure until the session or its server is restarted. The client's
current behaviour is to reuse a version-mismatched server while it has active
workspaces; changing that means choosing when it is acceptable to stop a live
server, which needs an owner decision.

There is no Linux desktop package: `megafloyd-release.py package` refuses any
target other than `darwin-arm64` ("this desktop package currently builds on
darwin-arm64"). On Ubuntu the browser client is the equivalent surface; a Linux
Electron bundle would need a Linux base app and a platform-aware packager.

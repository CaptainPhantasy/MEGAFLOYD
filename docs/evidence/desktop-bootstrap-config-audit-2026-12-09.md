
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

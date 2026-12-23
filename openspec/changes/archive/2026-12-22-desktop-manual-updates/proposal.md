# Proposal

## Why

Desktop users cannot see when a new Databasus release is available, and upgrading or removing Desktop while it is running fails on both Windows and Linux.

1. The frontend already checks `https://api.github.com/repos/databasus/databasus/releases/latest` and shows a green status dot in the lower left footer that links to the latest GitHub release. In Desktop, `desktop/src/window.js` blocks every request outside `http://127.0.0.1/` and routes all protocols through the local Go backend proxy, so the release lookup always fails. In addition, the frontend checks GitHub only once per session, whereas Desktop stays open in the system tray for days or weeks.
2. Closing the Desktop window hides it in the tray rather than quitting the application. On Windows, running executables are locked, so running a new NSIS installer over a running installation fails and asks the user to quit Databasus first. On Linux, replacing `/opt/databasus` while Desktop runs turns the running PostgreSQL binary's `/proc/<pid>/exe` target into `... (deleted)`; `desktop/src/platform/linux.js` then rejects it as an unknown owner, causing shutdown of the old version to fail with an orphaned `postgres` process and blocking startup of the newly installed version.

## What Changes

1. **Allow the Desktop window to check for updates and poll hourly.**
   - **BREAKING** (`desktop-window`): Remove the `onBeforeRequest` block on external subresource requests from `desktop/src/window.js` while keeping the Chromium sandbox, context isolation, disabled Node integration, denied permissions, blocked popups, and restricted frame navigation.
   - Narrow Electron's session proxy rules (`proxyRules: "http=" + address`, `proxyBypassRules: "*,<-loopback>,[::1],localhost"`) so only IPv4 loopback HTTP (`http://127.0.0.1/`) goes to the local backend while HTTPS and non-loopback/localhost HTTP endpoints connect directly.
   - Poll GitHub Releases once per hour in `frontend/src/app/model/useIsNewGitHubVersionAvailable.ts` (including while hidden in the tray) so long-running Desktop and browser sessions detect new releases without a reload. Clicking the green dot continues to open `https://github.com/databasus/databasus/releases/latest` in the system browser.

2. **Let the Windows installer stop a running Desktop before replacing or removing files.**
   - **BREAKING** (`desktop-distribution`): Replace the Windows NSIS refusal when Desktop is running with stopping processes whose executable resides inside `$INSTDIR\`.
   - In `desktop/setup.nsi`, before invoking the existing `Uninstall.exe` in `Section` and at the start of `Section "Uninstall"`, stop the Electron app (`Databasus.exe`) from `$INSTDIR\` first. Exiting `Databasus.exe` closes the Go backend's (`databasus.exe`) stdin pipe so it shuts down gracefully; setup then waits briefly for the backend to exit and stops any remaining processes from `$INSTDIR\`, such as `databasus.exe`, `postgres.exe`, or helpers. Leave launching the installed app to the ordinary user instead of starting it from the elevated installer. On the next launch, Desktop's existing `recoverPostgres()` replays PostgreSQL's WAL cleanly if PostgreSQL was stopped forcefully.

3. **Stop a running Linux Desktop cleanly before package upgrade or removal and cover it in Linux E2E.**
   - Add `desktop/stop-running.sh` and wire it into `scripts/desktop/nfpm.yaml` (`preinstall` and `preremove` across DEB, RPM, and Pacman) and `desktop/apparmor.sh` (for DEB removal before unloading AppArmor).
   - Target only processes whose `/proc/<pid>/exe` starts with `/opt/databasus/`: send `SIGTERM` to the main `databasus-desktop` process first so Electron runs `before-quit`, drains the Go backend, and runs `pg_ctl stop -m fast` while `/opt/databasus` files are still intact; fall back to `SIGTERM` and `SIGKILL` on any remaining `/opt/databasus/` processes, and abort if any remain.
   - Extend `scripts/desktop/installation.py` and `scripts/desktop_e2e_linux.py` to keep Desktop running (`--autostart`) alongside an unrelated process outside `/opt/databasus/` during both the `0.0.1 -> 0.0.2` upgrade and package removal.

## Capabilities

### New Capabilities

### Modified Capabilities

- `desktop-window`: Allow external requests from the sandboxed window (matching normal browser behavior) while keeping sandbox, context isolation, local frame navigation, denied permissions, blocked popups, and trusted HTTPS link opening.
- `frontend-application`: Poll GitHub Releases hourly so long-running sessions display the new-version link when a newer release appears.
- `desktop-distribution`: Stop running Windows and Linux Desktop processes from the installation directory before replacing or removing the installation, leaving unrelated processes untouched and preserving user data.

## Impact

Change baseline: 54ada03eb87fc730a1307e5685aa1bb2091676f5

Owned paths:
- desktop/src/window.js
- desktop/setup.nsi
- desktop/stop-running.sh
- desktop/apparmor.sh
- desktop/tests/window.test.js
- scripts/desktop/nfpm.yaml
- scripts/desktop/installation.py
- scripts/desktop_e2e_linux.py
- scripts/desktop_e2e_windows.ps1
- frontend/src/app/model/useIsNewGitHubVersionAvailable.ts
- frontend/src/app/ui/ApplicationStartup.test.tsx
- docs/testing.md

Estimated size: ~240 handwritten lines total (~5 in `desktop/src/window.js`, ~10 in `desktop/setup.nsi`, ~40 in Linux package stop scripts and `nfpm.yaml`, ~10 in frontend polling, ~170 in frontend, Desktop, Windows E2E, and Linux E2E tests, ~5 in testing documentation).

This change answers to root `AGENTS.md` and `frontend/AGENTS.md`. No Electron lifecycle (`main.cjs`), backend API, OpenAPI contract, database schema, or `desktop.json` format changes.

Out of scope:
- Automatic downloading or self-updating inside Desktop.
- Pre-upgrade cluster snapshots or automated migration rollback.
- Launching Desktop automatically from elevated installers or root package scripts after setup finishes.
- Windows cross-version `0.0.1 -> 0.0.2` upgrade CI (remains deferred until a published installer exists) and interactive Windows 11 UAC/SmartScreen checks.

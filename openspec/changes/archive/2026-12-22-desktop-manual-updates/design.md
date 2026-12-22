# Design

## Context

See `proposal.md` for motivation. Relevant current state:

- `desktop/src/window.js:12-14` installs `session.webRequest.onBeforeRequest` cancelling every request outside `http://127.0.0.1/` and `blob:http://127.0.0.1/`.
- `desktop/src/window.js:52` configures `session.setProxy({ proxyRules: address, proxyBypassRules: "<-loopback>" })`, which sends all protocols (including HTTPS) to the local Go backend on `127.0.0.1:<port>`.
- `desktop/src/preload.cjs:1-18` and `desktop/src/window.js:20-25` already forward trusted user clicks on `https:` links to `shell.openExternal` while blocking frame navigation (`will-frame-navigate`) and popups (`setWindowOpenHandler`).
- `frontend/src/app/model/useIsNewGitHubVersionAvailable.ts:1-25` fetches `https://api.github.com/repos/databasus/databasus/releases/latest` once per session when `APP_VERSION !== 'dev'`; `ApplicationScreen.tsx:240-255` renders the green dot linking to `https://github.com/databasus/databasus/releases/latest`. No UI layout, dialog, or visible copy changes.
- `backend/cmd/databasus/desktop.go:37` watches `os.Stdin` for EOF and initiates graceful backend shutdown when the parent `Databasus.exe` process exits.
- `desktop/src/postgres.js:76-78` already runs `recoverPostgres()` (`postgres --single`) on every launch, replaying PostgreSQL's write-ahead log (WAL) and clearing stale `postmaster.pid` files after any sudden termination.
- `desktop/src/platform/linux.js:137` verifies the running PostgreSQL owner by checking `fs.readlinkSync("/proc/" + pid + "/exe") === join(bin, "postgres")`. Replacing `/opt/databasus` on disk while Desktop runs causes the kernel to append ` (deleted)` to `/proc/<pid>/exe`, breaking both shutdown of the running version and startup of the new version until the orphaned `postgres` process is killed manually.
- `desktop/setup.nsi:40-52,78-99` runs the existing `$INSTDIR\Uninstall.exe` before installing new files and fails if any executable under `$INSTDIR` is locked by a running process.
- `scripts/desktop/nfpm.yaml` packages DEB, RPM, and Pacman installs under `/opt/databasus`, with DEB overriding `postinstall` and `preremove` to run `desktop/apparmor.sh`.

Architecture and module rules constraining this design:
- `frontend/AGENTS.md`: keep `useFixedQueryPolling` from `@/shared/api` and respect TanStack Query polling rules in `docs/architecture.md:380-388`.
- `docs/architecture.md:330-347`: keep Desktop's installation read-only for ordinary users and keep Desktop launching as the ordinary user rather than administrator.

## Goals / Non-Goals

**Goals:**
- Let the Desktop frontend reach external endpoints (including GitHub Releases) directly without breaking the stable `http://127.0.0.1/` local origin or relaxing window navigation, popup, permission, or sandbox protections.
- Detect new releases in long-running sessions (including tray sessions) via hourly polling.
- Let Windows NSIS setup/removal and Linux DEB/RPM/Pacman package upgrade/removal stop running processes from the installation directory before replacing or removing files, leaving unrelated processes untouched.

**Non-Goals:**
- Changing the visible UI, link destination, or copy of the update indicator.
- Modifying `desktop/src/main.cjs` or adding cross-session IPC/marker-file shutdown protocols.
- Automatic downloading, in-app self-updating, pre-upgrade cluster snapshots, or relaunching Desktop from elevated installers or root package scripts.

## Decisions

### 1. Remove `onBeforeRequest` external blocking and restrict `setProxy` to IPv4 loopback HTTP

In `desktop/src/window.js`, delete the `session.webRequest.onBeforeRequest` external-URL cancel handler in `restrictPage` (keeping the shutdown cancel handler in `window.js:75` so page access is still revoked when the backend exits). Change `session.setProxy` at `desktop/src/window.js:52` from `{ proxyRules: address, proxyBypassRules: "<-loopback>" }` to `{ proxyRules: "http=" + address, proxyBypassRules: "*,<-loopback>,[::1],localhost" }`. Because `proxyRules` binds only the `http` scheme and `proxyBypassRules` bypasses all hosts (`*`), subtracts loopback (`<-loopback>`), and re-bypasses `[::1]` and `localhost`, `http://127.0.0.1/` continues to reach the local Go backend while every `https://` endpoint (including `https://api.github.com/...`), non-loopback `http://` endpoint, and `http://localhost:<port>` test listener connects directly.

*Alternatives rejected:*
- **`mode: "pac_script"` with a `data:` URL:** Chromium rejects `data:` PAC URLs and falls back to `DIRECT` for all requests, breaking `http://127.0.0.1/` navigation.
- **Check GitHub Releases in the Electron main process and pass the version over `preload.cjs` IPC:** Adds IPC surface, caching, and a second release-check implementation just to duplicate what `useIsNewGitHubVersionAvailable.ts` already does in the browser.
- **Keep `proxyRules: "http=" + address` with only `proxyBypassRules: "<-loopback>"`:** Still sends external `http://` requests (and `http://localhost:<port>` test requests) to the local Databasus backend instead of connecting directly.
- **Add a backend proxy endpoint in Go:** Expands `openapi.yaml` and changes server/Docker deployments where the server may have no outbound internet access while the administrator's browser does.

### 2. Poll GitHub Releases hourly with `useFixedQueryPolling`

In `frontend/src/app/model/useIsNewGitHubVersionAvailable.ts`, add `useFixedQueryPolling` with a 1-hour interval (`60 * 60 * 1000` ms), `isEnabled: APP_VERSION !== 'dev'`, and `shouldRunInBackground: true`, matching `frontend/src/app/model/useVersionCheck.ts:18-23`. Because `useFixedQueryPolling` skips ticks while `document.visibilityState === 'hidden'` when `shouldRunInBackground` is `false` and the shared query client sets `refetchOnWindowFocus: false`, enabling background polling ensures a Desktop window hidden in the system tray for days still detects a new release and shows the update dot immediately when reopened. One unauthenticated request per hour stays well under GitHub's 60 requests/hour rate limit.

*Alternatives rejected:*
- **Custom `setInterval` inside the hook:** Duplicates `useFixedQueryPolling` and risks polling inactive sessions or overlapping fetches.
- **Default `shouldRunInBackground: false` without a visibility listener:** Skips every hourly tick while Desktop is hidden in the tray, so reopening the window would wait up to another full hour before showing the update dot.

### 3. Stop running `$INSTDIR\` processes directly in `desktop/setup.nsi`

Add a small `!macro StopRunningDesktop` to `desktop/setup.nsi`, invoked both in `Section` (before `ExecWait` of the existing `Uninstall.exe`, so upgrading from older builds without the macro works immediately) and at the start of `Section "Uninstall"` (so removal from Windows Settings also works while Desktop runs). The macro runs a focused PowerShell command via `nsExec::Exec` that:
1. Queries `Get-CimInstance Win32_Process` and filters strictly to processes whose `ExecutablePath` starts with `$INSTDIR\` (case-insensitive). If none exist, exits 0 immediately.
2. Stops `Databasus.exe` processes under `$INSTDIR\` first (`Stop-Process -Force`). When `Databasus.exe` exits, Windows closes `databasus.exe`'s stdin pipe, triggering graceful Go backend shutdown (`backend/cmd/databasus/desktop.go:37`).
3. Waits up to 5 seconds for `databasus.exe` under `$INSTDIR\` to exit cleanly.
4. Stops any remaining processes under `$INSTDIR\` (`databasus.exe`, `postgres.exe`, or helpers) with `Stop-Process -Force` and waits up to 5 seconds.
5. Re-checks processes under `$INSTDIR\` and exits non-zero if any remain, causing NSIS to abort before modifying or deleting files.

On the next launch as the ordinary user, `desktop/src/postgres-owner.js` ignores the dead PID in `postmaster.pid`, and `desktop/src/postgres.js:76-78` runs `recoverPostgres()` (`postgres --single`), replaying PostgreSQL's WAL cleanly before starting PostgreSQL.

*Alternatives rejected:*
- **Admin-only `.updating` marker file + `fs.watch` in `desktop/src/main.cjs`:** Adds watcher lifecycle code, temporary files in `Program Files`, a 25-second wait loop, and a fallback force-stop path anyway, even though `recoverPostgres()` already handles forced PostgreSQL stops safely on every startup.
- **Send `WM_CLOSE` to the Electron window from NSIS:** `desktop/src/window.js:39-42` intercepts `close` to hide the window to the tray rather than quitting, and `PostMessage` does not cross from Session 0 into Session 1.
- **Match processes by name (`taskkill /IM postgres.exe`):** Risks terminating unrelated PostgreSQL servers or Electron applications running outside `$INSTDIR\`.

### 4. Stop running `/opt/databasus/` processes in Linux package `preinstall` and `preremove`

Add a POSIX `sh` script `desktop/stop-running.sh` using only `/proc`, `readlink`, `kill`, and `sleep` (avoiding `pgrep`/`pkill`/`lsof`, which are absent in minimal distribution containers). Wire it in `scripts/desktop/nfpm.yaml` as top-level `preinstall` and `preremove`, plus `archlinux.scripts.preupgrade` (covering RPM `%pre`/`%preun`, Pacman `pre_install`/`pre_upgrade`/`pre_remove`, and DEB `preinst`). Because DEB overrides `scripts.preremove` with `desktop/apparmor.sh`, also ship `desktop/stop-running.sh` at `/usr/share/databasus/stop-running.sh` for DEB and invoke it from `desktop/apparmor.sh` on `remove` before unloading the AppArmor profile.

When invoked, `desktop/stop-running.sh`:
1. Scans `/proc/[0-9]*/exe` (skipping its own PID, and falling back to `argv[0]` from `/proc/<pid>/cmdline` when `/proc/<pid>/exe` is unreadable without `CAP_SYS_PTRACE`, such as inside unprivileged containers) for targets beginning with `/opt/databasus/`. If none exist, exits 0 immediately.
2. Sends `SIGTERM` first to main `/opt/databasus/databasus-desktop` processes (those whose `/proc/<pid>/cmdline` has no `--type=` child-process flag). Electron handles `SIGTERM` by emitting `before-quit`, closing the window, draining the Go backend, and running `pg_ctl stop -m fast` while `/opt/databasus` files are still intact on disk.
3. Waits up to 10 seconds for all `/opt/databasus/` processes to exit.
4. Sends `SIGTERM` to any remaining `/opt/databasus/` processes and waits up to 5 seconds, then `SIGKILL` and waits up to 5 seconds for any stragglers.
5. Re-scans `/proc/[0-9]*/exe` and exits non-zero if any `/opt/databasus/` process remains, causing the package manager to abort before changing `/opt/databasus`.

*Alternatives rejected:*
- **Leave Linux Desktop running during package upgrade and relax `getServerPid` to accept ` (deleted)`:** Does not fix upgrading from already-built `0.0.1` (whose `platform/linux.js` still rejects ` (deleted)` on quit, leaving an error dialog and orphaned `postgres`), and adopting an unlinked `postgres` binary would keep running the old server binary after upgrade.
- **Match processes by executable name (`pkill -x postgres`):** Not available in minimal containers and would terminate unrelated PostgreSQL servers or Electron applications outside `/opt/databasus/`.

## Risks / Trade-offs

- **External requests from the renderer bypass OS HTTPS proxy when Electron uses fixed `proxyRules`** → Acceptable trade-off for simplicity; if a corporate proxy blocks direct access to GitHub, the release lookup fails silently and shows no dot, without affecting local backup operations.
- **Removing `onBeforeRequest` allows subresource requests from the page** → Matches Databasus's existing web/Docker security model in a standard browser while keeping Chromium's sandbox, `contextIsolation`, `nodeIntegration: false`, denied permissions, blocked popups, and restricted local frame navigation.
- **Internal PostgreSQL stops forcefully rather than via `pg_ctl stop -m fast` when replaced while running on Windows (or if graceful shutdown times out on Linux)** → PostgreSQL is WAL-logged and `desktop/src/postgres.js:76-78` already runs `recoverPostgres()` on every launch; an active backup running at that moment is marked failed on next startup, matching sudden exit behavior.
- **Elevated Windows installer and root Linux package scripts do not relaunch Desktop** → Deliberate: launching from an elevated or root process violates `docs/architecture.md:344`. Users reopen Desktop from the Start menu, desktop menu, or sign-in autostart.

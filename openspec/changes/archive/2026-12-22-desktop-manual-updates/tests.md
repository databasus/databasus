# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `frontend/src/app/model/useIsNewGitHubVersionAvailable.ts` | `frontend/src/app/ui/ApplicationStartup.test.tsx` | Hourly release polling changes when the new-version status dot appears and how GitHub release lookups are scheduled. |
| `desktop/src/window.js` | `desktop` (`desktop/tests/window.test.js` and unpacked Desktop startup/shutdown) | Narrowing `setProxy` rules and removing `onBeforeRequest` external blocking could misroute local backend traffic or weaken window isolation. |
| `desktop/setup.nsi`, `scripts/desktop_e2e_windows.ps1`, `docs/testing.md` | NSIS build, `desktop_e2e_windows.py` and standalone Windows E2E | A broken `StopRunningDesktop` macro could block silent replacement/direct removal, leave Desktop running, or terminate unrelated processes outside `$INSTDIR\`. |
| `desktop/stop-running.sh`, `desktop/apparmor.sh`, `scripts/desktop/nfpm.yaml`, `scripts/desktop/installation.py`, `scripts/desktop_e2e_linux.py` | `desktop-e2e-debian-12`, `desktop-e2e-fedora-45`, and `desktop-e2e-arch` | Package maintainer scripts run on DEB (`apt`), RPM (`dnf`/`zypper`), and Pacman (`pacman`) upgrades and removals; a script bug could fail installation, leave `/opt/databasus/` processes running, break AppArmor cleanup, or kill unrelated processes. |

### Windows installer verification

Run `VITE_APP_VERSION=0.0.2 mise run desktop:build win32-x64 && mise run desktop:nsis && python scripts/desktop_e2e_windows.py` on Ubuntu to verify NSIS compilation and kit preparation. On a disposable Windows x64 host (or CI Windows job), run `scripts/desktop_e2e_windows.ps1` to verify both silent replacement (`/S`) and direct uninstaller removal (`$app\Uninstall.exe /S`) while Desktop runs as an ordinary user—confirming Desktop stops, no elevated Desktop instance runs, a benign process with a matching executable name (such as `postgres.exe`) outside `$app` remains alive (and is cleaned up in `finally`), and profile, WAL recovery, and backups are preserved.

## Not selected

- Backend Go packages and database engine suites (`backend/...`): no Go code, HTTP API contract, database migration, or bundled client tool changes.
- Other frontend pages, widgets, features, and `suite browser-ui`: only the app-level release-check polling hook changes; UI markup, styles, and translations are untouched.
- Remaining Linux distribution variants (`desktop-e2e-debian-13`, `desktop-e2e-ubuntu-*`, `desktop-e2e-rocky-10`, `desktop-e2e-almalinux-10`, `desktop-e2e-centos-stream-10`, `desktop-e2e-opensuse-tumbleweed`): `desktop-e2e-debian-12`, `desktop-e2e-fedora-45`, and `desktop-e2e-arch` exercise all three package formats (`deb`, `rpm`, `pacman`) and all maintainer script hooks (`preinst`/`prerm`/`postinst`, `%pre`/`%preun`, `pre_upgrade`/`pre_remove`) using POSIX `sh` and `/proc`.
- `suite scripts`: no unit tests under `scripts/` cover `scripts/desktop/installation.py`, `scripts/desktop/nfpm.yaml`, or `scripts/desktop_e2e_linux.py`, which are exercised directly by the selected `desktop-e2e-*` suites.
- Server image, `suite upgrade`, `suite e2e-browser`, `suite e2e-unit`, `suite lifecycle`, and `suite review-hooks`: server Docker deployment, browser E2E harness, and review-gate plugin are untouched.

## Selection

```tests
frontend src/app/ui/ApplicationStartup.test.tsx
suite desktop
suite desktop-e2e-debian-12
suite desktop-e2e-fedora-45
suite desktop-e2e-arch
```

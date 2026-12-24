# Test plan

## Impact

- `scripts/desktop/release_baseline.py`, `scripts/desktop_build.py`, `scripts/desktop_e2e_linux.py`, `scripts/desktop/installation.py`, `scripts/desktop_session_gnome.py`, `scripts/desktop_e2e_windows.py`, `scripts/desktop_package_check.py`, `scripts/testing/desktop_runs.py` and `.github/workflows/ci-release.yml` (`build-desktop` baseline removal and `test-desktop-windows` timeout update): can break release-baseline discovery, candidate version resolution, GNOME `.deb` candidate lookup, package verification or release-gate/native-runner assertions; covered by `suite scripts` (including `release_baseline_test.py`, `desktop_session_gnome` candidate-lookup unit test, `release_gate_test.py`, `native_runner_selection_test.py`).
- `scripts/check_image.sh`: changes container smoke verification to register an initial administrator via `POST /api/v1/users`, check `--list-admins`, rotate the password via `--new-password` and verify `POST /api/v1/sessions` behavior; covered by `suite scripts` (`scripts/release/tests/check_image_test.py`).
- `desktop/tests/workspace.mjs`, `desktop/tests/installed.mjs`, `desktop/tests/local-s3.mjs`, `desktop/tests/local-s3.test.js` and deletion of `desktop/tests/windows.mjs`: change shared Desktop test helpers, UI-driven candidate flows, installed CLI checks and the local S3 server; covered by `suite desktop` (including `local-s3.test.js` exercising `local-s3.mjs` against the real Databasus backend) and `suite desktop-e2e-debian-12` (full real-package upgrade from the latest GitHub Release, UI-driven candidate restore/archive/recovery, and installed CLI `--list-admins`/`--new-password` verification on Linux).
- `docs/testing.md`: documentation update only; cannot break automated tests.

## Not selected

- Other `desktop-e2e-*` Linux distribution suites (`fedora-45`, `rocky-10`, `opensuse-tumbleweed`, `arch`, etc.): they execute the same `scripts/desktop_e2e_linux.py` and `desktop/tests/installed.mjs` journey verified on `desktop-e2e-debian-12`; full 21-distro coverage and the Windows Server 2022 runner (`test-desktop-windows`) run in CI.
- `suite desktop-session-gnome`: runs `scripts/desktop_session_gnome.py` and `scripts/desktop/gnome_session_check.py` inside a QEMU/KVM Ubuntu 24.04 GNOME VM; its guest autostart/tray check is unchanged, and the updated candidate `.deb` path lookup in `scripts/desktop_session_gnome.py` is covered directly by the new unit test and `native_runner_selection_test.py` in `suite scripts`.
- Backend Go tests, frontend Vitest/browser-UI tests, `suite e2e-browser`, `suite lifecycle`, and `suite upgrade`: no Go backend code, database migrations, React components, browser E2E scenarios, or Docker upgrade tests change.

## Selection

```tests
suite scripts
suite desktop
suite desktop-e2e-debian-12
```

# Proposal

## Why

Databasus now publishes all six versioned Desktop installers on GitHub Releases starting with `v3.85.0` (Windows x64 `.exe`, Linux `amd64`/`arm64` `.deb` and `.rpm`, and Linux `amd64` `.pkg.tar.zst`). Despite that milestone, end-to-end verification across Linux Desktop, Windows Desktop and Docker images still has four gaps:

1. **Synthetic Linux upgrade baseline and missing Windows upgrade.** Linux package checks rebuild a fake `0.0.1` installer from a hardcoded commit (`BASELINE_REVISION`) and upgrade it to `0.0.2`. Windows checks never test an upgrade from a previous release at all; they only reinstall `0.0.2` over itself.
2. **Windows Desktop E2E lags behind Linux.** Linux package checks back up PostgreSQL 17 to S3 (MinIO), remove the running package, verify remote objects survive, and recover Databasus plus the original backup in a second clean container. Windows checks write only to local storage and recover inside the same user profile after reinstallation, which cannot prove cross-profile recovery of an existing backup.
3. **Desktop E2E bypasses the UI for core workflows.** After sign-up, `desktop/tests/installed.mjs` and `desktop/tests/windows.mjs` create the workspace, storage, database, backup schedule and restore through direct `/api/v1/...` `fetch` calls instead of clicking through the Electron interface.
4. **Installed CLI commands are not exercised end to end.** Neither installed Linux Desktop packages nor installed Windows Desktop builds run the installed `databasus` binary for `--list-admins` or `--new-password` using the default user profile. On Docker, `scripts/check_image.sh` invokes `./main --list-admins` on an empty database with no administrator, so it never confirms admin output or password rotation.

## What Changes

This is change `01` of a two-part series (`01-unify-desktop-docker-e2e` -> `02-streamline-ci-workflow-and-critical-path`). It brings Linux Desktop, Windows Desktop and Docker end-to-end checks to a shared verification standard before change `02` restructures and parallelizes `.github/workflows/ci-release.yml`.

- **Upgrade from the latest published GitHub Release installer on Linux and Windows.** **BREAKING** for the synthetic `0.0.1` baseline helpers: delete `BASELINE_REVISION`, `BASELINE_VERSION` and `build_baseline` from `scripts/desktop_build.py` and `scripts/desktop_e2e_linux.py`. Instead, fetch the latest published GitHub Release installers (`v*` with all six Desktop assets), verify each release package's `build.json` against the release tag's commit SHA and version, and assign the candidate build a strictly higher numeric version (such as `<latest_major + 1>.0.0`) so package managers (`apt`, `dnf`, `zypper`, `pacman`) and NSIS execute a real upgrade rather than a downgrade.
- **Drive candidate Desktop E2E journeys through UI clicks.** On the candidate build (both Linux and Windows), execute sign-up, sign-in, verifying the workspace, storage, schedule and backup in the UI, local storage creation for Databasus archives, Databasus archive creation and download, the restore dialog, re-exporting the master key on reinstall and onboarding recovery import through visible interface controls. Pre-upgrade seeding on the *previous* published release (creating the initial workspace, S3 storage, PostgreSQL database and scheduled backup, plus exporting the initial master key) stays on HTTP API calls after UI sign-up so future UI copy changes on `HEAD` do not break against the older release.
- **Verify installed CLI commands end to end on Desktop and Docker.**
  - On installed Linux and Windows Desktop packages, run the installed `databasus` binary at the end of the `recover` stage while Desktop and its embedded PostgreSQL server are running, as the ordinary user without `--desktop-profile`: confirm `--list-admins` prints the registered administrator email, run `--new-password` for that account, and verify through the Desktop window that the old password fails and the rotated password signs in.
  - On Docker (`scripts/check_image.sh`), register an initial administrator via `POST /api/v1/users` on the smoke container, confirm `docker exec ... ./main --list-admins` prints that address, rotate the password via `--new-password`, and verify `POST /api/v1/sessions` rejects the old password and accepts the new password. This keeps `e2e/browser/` strictly black-box (interacting only over HTTP and the browser, without `docker exec`).
- **Bring Windows x64 Desktop E2E to 1-to-1 parity with Linux and share one UI driver.**
  - Delete `desktop/tests/windows.mjs` and run both Linux and Windows through `desktop/tests/installed.mjs`.
  - Stage both the latest published Windows release `.exe` and the candidate `.exe`, upgrading while Desktop is running, restoring the S3 backup into an empty `upgraded` database, and comparing it against the `desktop/tests/orders.sql` snapshot.
  - Run a lightweight, disk-backed local S3 HTTP server (`desktop/tests/local-s3.mjs`) via the already-staged `node.exe` outside both Windows user profiles (no Docker or WSL2 required on Windows Server 2022). Store the encrypted PostgreSQL backup in that S3 server and verify its objects remain untouched across removal and reinstallation.
  - During upgrade and uninstall while running, keep the decoy check that verifies setup stops only Databasus processes and leaves an unrelated `postgres.exe` running. After uninstall and reinstall checks on the first ordinary Windows user, create a **second clean ordinary Windows user** on the same host. That second user registers a temporary administrator, imports only the saved `.dbbackup` archive and master key through the onboarding recovery UI, signs in as the original owner, restores the S3 backup into `recovered` matching the full `orders.sql` snapshot, and finishes with the installed CLI password-rotation check.

### Out of Scope

- Consolidating `build-storage-image` with `build-image`, reorganizing `.github/workflows/ci-release.yml` sections, or sharding `test-e2e-browser-lifecycle` (owned by `02-streamline-ci-workflow-and-critical-path`).
- Adding `win32-arm64`, macOS Desktop, or interactive Windows 11 UAC checks.
- Changing `e2e/browser/` scenarios or weakening its black-box isolation rules.

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `desktop-package-e2e`: Switch Linux and Windows upgrade checks to the latest published GitHub Release installers, require UI-driven candidate workflows, require installed CLI `--list-admins` and `--new-password` verification on both platforms, and replace the legacy local-storage Windows check with full Linux parity (upgrade while running, S3 backup preservation, and clean second-user recovery with full `orders.sql` comparison).
- `ci-pipeline`: Require `build-image` smoke checks (`scripts/check_image.sh`) to verify `--list-admins` output and `--new-password` login rotation on a registered administrator, and require CI Desktop E2E preparation to pair the latest published GitHub Release installers with the commit's candidate installers instead of rebuilding a synthetic `0.0.1` baseline.

## Impact

Change baseline: 9e73cc30daa5b422f6a3825d6c78dd5632c8b623

Owned paths:
- scripts/desktop/release_baseline.py
- scripts/desktop/tests/release_baseline_test.py
- scripts/desktop/tests/session_gnome_test.py
- scripts/desktop_build.py
- scripts/desktop_e2e_linux.py
- scripts/desktop/installation.py
- scripts/desktop_session_gnome.py
- scripts/desktop_e2e_windows.py
- scripts/desktop_e2e_windows.ps1
- scripts/desktop_package_check.py
- scripts/testing/desktop_runs.py
- scripts/check_image.sh
- .github/workflows/ci-release.yml
- desktop/tests/installed.mjs
- desktop/tests/workspace.mjs
- desktop/tests/windows.mjs
- desktop/tests/local-s3.mjs
- desktop/tests/local-s3.test.js
- scripts/release/tests/check_image_test.py
- scripts/release/tests/release_gate_test.py
- scripts/testing/tests/native_runner_selection_test.py
- docs/testing.md
- **Module guides answered to:** root `AGENTS.md` (no Go production modules, React components, or website copy are modified; Desktop test scripts and repository Python/shell scripts follow `.agents/skills/code-shape/SKILL.md` and `docs/testing.md`).
- **Build and verification prerequisites:** `mise run doctor` passing, pinned tools installed, access to GitHub Releases for `v3.85.0`+ Desktop assets, rootful Docker + Xvfb for Linux package checks, and `scripts/check_image.sh` unit tests. Full Windows runner execution happens on Windows Server 2022 in CI (local Ubuntu verification covers script/unit tests, `check_image_test.py`, `release_gate_test.py`, `native_runner_selection_test.py`, `desktop` tests including `local-s3.test.js` against the real backend, and Linux package E2E).
- **Affected files:** `scripts/desktop/release_baseline.py` (new), `scripts/desktop_build.py`, `scripts/desktop_e2e_linux.py`, `scripts/desktop/installation.py`, `scripts/desktop_session_gnome.py`, `scripts/desktop_e2e_windows.py`, `scripts/desktop_e2e_windows.ps1`, `scripts/desktop_package_check.py`, `scripts/testing/desktop_runs.py`, `scripts/check_image.sh`, `.github/workflows/ci-release.yml` (`build-desktop` baseline removal and `test-desktop-windows` timeout update), `desktop/tests/installed.mjs`, `desktop/tests/workspace.mjs`, `desktop/tests/windows.mjs` (deleted), `desktop/tests/local-s3.mjs` (new), `desktop/tests/local-s3.test.js` (new), `scripts/release/tests/check_image_test.py`, `scripts/release/tests/release_gate_test.py`, `scripts/testing/tests/native_runner_selection_test.py`, `scripts/desktop/tests/`, `docs/testing.md`.
- **Estimated handwritten additions:** ~390 lines (with ~170 lines deleted across `build_baseline` and `desktop/tests/windows.mjs`).
- **Size rationale:** Bringing Linux Desktop, Windows Desktop and Docker image E2E onto one unified contract couples four small slices that share `desktop/tests/installed.mjs` and `workspace.mjs`: replacing the synthetic `0.0.1` baseline with GitHub Release installers (~75 lines), replacing direct API mutations on the candidate with UI clicks (~105 lines), adding installed CLI `--list-admins`/`--new-password` verification on Desktop and Docker (~55 lines), and adding the minimal disk-backed Node.js S3 server plus clean second-user recovery on Windows while deleting `desktop/tests/windows.mjs` (~155 lines). We already cut complexity by keeping pre-upgrade baseline seeding on API, deleting `windows.mjs` to share one driver, reusing `download_verified_artifact`, avoiding Docker/WSL2 on Windows Server 2022 via the staged `node.exe` S3 server, and extending `scripts/check_image.sh` instead of duplicating container exec logic in `e2e/browser/`. Cutting any remaining slice would either leave Windows without cross-user S3 recovery parity, keep the `0.0.2 < 3.85.0` downgrade problem, or leave installed CLI and UI flows unverified.

# Proposal

## Why

The release workflow in `.github/workflows/ci-release.yml` currently verifies only the installed Windows NSIS package (`test-desktop-windows`). Two core parts of the product have no CI coverage:
- **Native Windows backend (`*_windows_test.go`, bundled Windows database clients such as `pg_dump.exe`, process handling, local storage, API, Cloud S3, Neon, and logical backup/restore).** Go tests must compile and run natively on the Windows host (`GOOS=windows`) against Linux database and MinIO containers in WSL2 Docker Engine (running `go test ./...` inside WSL sets `GOOS=linux` and skips every `*_windows_test.go`).
- **Native Electron Desktop tests (`mise run test-group desktop`: `desktop` and `desktop-offline`) across all three target platforms.** `build-desktop` already produces unpacked applications for `linux-x64`, `linux-arm64`, and `win32-x64`, but does not pass them downstream; CI only tests the packaged installers.

The repository also carries two Windows-specific checks that add complexity without matching the single-user Desktop model:
- `TestPrivateFileAccess` on Windows (`backend/internal/lib/privatefiles/access_windows_test.go`, `reader_supervisor_windows_test.go`, and the `DATABASUS_READER_REPORTS` plumbing in `scripts/testing/test_execution.py`) requires a `S-1-5-32-544` (`BUILTIN\Administrators`) token owner and spawns a UAC supervisor to create a second local Windows user. Single-user Desktop does not need this check, and it breaks ordinary `go test` runs on Windows runners.
- The Windows cross-volume local-storage subtest (`backend/internal/modules/storages/internal/providers/local/filesystem_windows_test.go`) requires a second writable fixed drive (`DRIVE_FIXED`), which standard runners lack, causing either a `t.Skip("no second writable fixed drive")` or a synthetic VHDX mount for one test.

Finally, `.github/actions/read-mise-bootstrap` and `tools/dependencies/mise-bootstrap.json` only support Linux (`linux-x64` and `linux-arm64`) and invoke `/usr/bin/python3`, so Windows CI jobs cannot install pinned `mise.toml` tools with SHA-256 verification.

## What Changes

1. **Pinned `mise` bootstrap for Windows x64.** Add `windows-x64` and its official SHA-256 checksum to `tools/dependencies/mise-bootstrap.json`, allow `windows-x64` in `get_bootstrap()` in `scripts/read_mise_bootstrap.py` (invoked by `mise run verify-deps`), and add a built-in PowerShell Windows branch to `.github/actions/read-mise-bootstrap/action.yml` without requiring preinstalled Python. `platforms.windows-x64` entries in `mise.lock` are already verified by `scripts/environment/tests/native_runner_tools_test.py`.
2. **Remove unnecessary Windows tests and dead plumbing.**
   - Remove `backend/internal/lib/privatefiles/access_windows_test.go` and `backend/internal/lib/privatefiles/reader_supervisor_windows_test.go`, moving the `blockRename` Windows helper used by `replacement_test.go` into `backend/internal/lib/privatefiles/replacement_windows_test.go`. Remove the `DATABASUS_READER_REPORTS` / `reader-*.status` handling from `scripts/testing/test_execution.py` and `scripts/testing/tests/native_runner_lock_test.py`, and restrict `TestPrivateFileAccess` in `backend/internal/lib/testplatform/inventory_test.go` to Linux (preserving `access_unix_test.go` and `replacement_test.go`).
   - Remove `backend/internal/modules/storages/internal/providers/local/filesystem_windows_test.go` and move the cross-filesystem subtest from `storage_folder_test.go` into `filesystem_linux_test.go`, preserving Linux coverage while removing the unused Windows cross-volume test.
3. **Native Windows backend CI (`test-backend-windows`) on `windows-2025` with WSL2 Linux Docker Engine.**
   - Add `scripts/ci/windows_docker_wsl.ps1`. The script sets a `.wslconfig` memory limit (`8GB`), provisions a disposable `Ubuntu-24.04` WSL2 instance running Linux Docker Engine on loopback `tcp://127.0.0.1:2375`, creates bind-mounts `/c` -> `/mnt/c` and `/d` -> `/mnt/d`, checks `OSType == linux`, and exports `DOCKER_HOST` and `COMPOSE_CONVERT_WINDOWS_PATHS=1`.
   - Add the matrix job `test-backend-windows` (`fail-fast: false`, `timeout-minutes: 55`, groups `other-1-of-3`, `other-2-of-3`, `other-3-of-3`, `logical`, `storage-providers`). Go tests run natively under the runner's standard token without a de-elevation wrapper, so both symlink tests and NTFS permission-denial tests (which set an explicit `DENY Everyone` ACE) work directly.
   - Each leg installs pinned `go golangci-lint python`, runs preflight `python scripts/run_tests.py --prepare-job <group>`, starts the WSL2 Docker Engine, copies pinned Windows database clients via `python scripts/windows_clients.py`, and runs `mise run test-group <group>` with `-race`. `mise` loads `TEST_DATABASE_DSN` from `.env.example`, and `scripts/testing/backend_runs.py` lazily starts `backend-db-test` only in shards whose packages import `testdb`. Windows legs do not upload `backend-durations` artifacts because `scripts/shard_weights.py` reads only `arm64`.
   - Reuse `test-backend`'s `REQUIRED_TESTS` and scoped Neon (`logical`) / Cloud S3 (`storage-providers`) secrets via YAML anchors (`&backend-required-tests` and `&backend-test-env`), and extend `scripts/ci/tests/neon_secret_test.py` to cover `test-backend-windows`.
   - Set bounded Windows CI parallelism in `scripts/testing/backend_runs.py` (`-p=2 -parallel=2` for `other-*` and `logical`, `-p=1 -parallel=1` for `storage-providers`).
4. **Native Electron tests (`mise run test-group desktop`) on all three platforms.**
   - In `build-desktop`, after the single `mise run desktop:build` call, upload three unpacked build artifacts (`desktop-app-linux-x64` and `desktop-app-linux-arm64` as `tar.zst`, `desktop-app-win32-x64` directly as a directory, `retention-days: 1`).
   - Add `test-desktop-app-linux` (matrix `amd64` and `arm64` on Namespace Ubuntu 22.04 runners, `needs: [build-desktop]`, `fail-fast: false`), installing `bubblewrap` (`bwrap`), `xvfb`, and Electron runtime libraries, running `--prepare-job desktop`, and executing `mise run test-group desktop` with `DATABASUS_DESKTOP_APP`. On Linux, `desktop_runs.py` isolates Electron with `bwrap --unshare-pid`.
   - Add `test-desktop-app-windows` (`namespace-profile-4vcpu-8ram-windows-2022-x64`, `needs: [build-desktop]`), running `--prepare-job desktop` and executing `mise run test-group desktop` with `DATABASUS_DESKTOP_APP` via `scripts/desktop_app_windows.ps1` inside an interactive non-elevated Explorer session, because the GitHub Actions agent runs in Session 0 while `desktop_runs.py` and bundled `postgres.exe` require an interactive ordinary-user session.
5. **Release gate and documentation.** Add `test-backend-windows`, `test-desktop-app-linux`, and `test-desktop-app-windows` to `determine-version.needs` in `.github/workflows/ci-release.yml` so any failure blocks version selection and release publication, and update `docs/testing.md`.

Constraints and risks:
- Frontend tests (`frontend`) and browser suites (`browser-ui`, `e2e-unit`, `e2e-browser`, `lifecycle-*`) intentionally remain on Linux `amd64` and `arm64` in CI because the UI tests run against the same API and the browser suites run the Linux application image; Windows CI covers native backend and Desktop Electron (alongside the existing `test-desktop-windows` installer check).
- Linux-only groups (`physical`, `patroni`, `cnpg`, `physical-api`, `agent-e2e`, `upgrade`) are excluded on Windows by `groups.json`.
- Four practical items must be confirmed on the first live CI run after push:
  - actual runtime of `logical` on 4 vCPUs with `-race`;
  - memory headroom of 16 GiB RAM with WSL2 and Go `-race`;
  - whether Namespace Ubuntu 22.04 runners allow `bwrap --unshare-pid` under seccomp (fallback: a container with an explicit seccomp profile or a runner with user namespaces enabled);
  - absence of collisions when three platforms access shared Neon and Cloud S3 test resources in parallel.

## Capabilities

### New Capabilities

### Modified Capabilities
- `ci-pipeline`: add required native Windows x64 container-backed backend groups (`test-backend-windows` on `windows-2025` with WSL2 Linux Docker Engine and Neon/Cloud S3 secret scoping) and native `desktop` group checks on `linux/amd64`, `linux/arm64`, and `windows/amd64` (`test-desktop-app-linux`, `test-desktop-app-windows`) using unpacked artifacts from `build-desktop`, all gating `determine-version`.
- `dependency-maintenance`: pin the `windows-x64` `mise` bootstrap checksum and support reading it on Windows in `./.github/actions/read-mise-bootstrap` and `mise run verify-deps`.
- `local-development-workflow`: replace `Native test data isolation` with `Native single-user test data isolation`, removing host elevation and the separate Windows second-user check (`TestPrivateFileAccess` / `DATABASUS_READER_REPORTS`).

## Impact

Change baseline: 8c70103a32238a5f5818b95f02cfce748c1ddeec
Size rationale: All non-essential plumbing was already cut (mutual TLS, teardown, Windows backend-durations uploads, manual .env and backend-db-test setup, WINDOWS_TOOLS duplication; 58 secret lines were replaced by YAML anchors, and ~630 lines of unnecessary Windows tests were removed). Cutting below 300 added lines would require dropping either native Windows backend CI, native Windows Desktop CI, or CI gate and secret-boundary tests.

Owned paths:
- .github/actions/read-mise-bootstrap/action.yml
- .github/workflows/ci-release.yml
- tools/dependencies/mise-bootstrap.json
- scripts/read_mise_bootstrap.py
- scripts/ci/windows_docker_wsl.ps1
- scripts/desktop_app_windows.ps1
- scripts/testing/backend_runs.py
- scripts/testing/test_execution.py
- scripts/dependencies/tests/dependency_verification_test.py
- scripts/release/tests/release_gate_test.py
- scripts/ci/tests/frontend_ci_test.py
- scripts/ci/tests/frontend_lint_test.py
- scripts/ci/tests/neon_secret_test.py
- scripts/ci/tests/backend_ci_execution_test.py
- scripts/testing/tests/test_group_test.py
- scripts/testing/tests/native_runner_lock_test.py
- backend/internal/lib/privatefiles/access_windows_test.go
- backend/internal/lib/privatefiles/reader_supervisor_windows_test.go
- backend/internal/lib/privatefiles/replacement_windows_test.go
- backend/internal/lib/testplatform/inventory_test.go
- backend/internal/modules/storages/internal/providers/local/filesystem_windows_test.go
- backend/internal/modules/storages/internal/providers/local/filesystem_linux_test.go
- backend/internal/modules/storages/internal/providers/local/storage_folder_test.go
- docs/testing.md

- Workflows and actions: `.github/workflows/ci-release.yml` (`build-desktop`, `test-backend-windows`, `test-desktop-app-linux`, `test-desktop-app-windows`, `determine-version`), `.github/actions/read-mise-bootstrap/action.yml`.
- Scripts and pins: `tools/dependencies/mise-bootstrap.json`, `scripts/read_mise_bootstrap.py`, `scripts/ci/windows_docker_wsl.ps1`, `scripts/desktop_app_windows.ps1`, `scripts/testing/backend_runs.py`, `scripts/testing/test_execution.py`.
- Backend tests: remove `backend/internal/lib/privatefiles/access_windows_test.go`, `backend/internal/lib/privatefiles/reader_supervisor_windows_test.go`, and `backend/internal/modules/storages/internal/providers/local/filesystem_windows_test.go`; add `backend/internal/lib/privatefiles/replacement_windows_test.go`; update `backend/internal/modules/storages/internal/providers/local/storage_folder_test.go`, `filesystem_linux_test.go`, and `backend/internal/lib/testplatform/inventory_test.go`.
- CI and script tests: `scripts/release/tests/release_gate_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/frontend_lint_test.py`, `scripts/ci/tests/neon_secret_test.py`, `scripts/ci/tests/backend_ci_execution_test.py`, `scripts/dependencies/tests/dependency_verification_test.py`, `scripts/testing/tests/test_group_test.py`, `scripts/testing/tests/native_runner_lock_test.py`.
- Documentation: `docs/testing.md`.

# Design

## Context

See `proposal.md` (Why). The codebase already provides and verifies:
- `build-desktop` in `.github/workflows/ci-release.yml`, which calls `VITE_APP_VERSION=0.0.2 mise run desktop:build` once to produce `temp/desktop/linux-x64`, `temp/desktop/linux-arm64`, and `temp/desktop/win32-x64` with `build.json`, along with `test-desktop-windows` to verify the NSIS installer through `scripts/desktop_e2e_windows.ps1`.
- `scripts/testing/desktop_runs.py`, which runs `mise run test-group desktop` against a supplied unpacked build via `DATABASUS_DESKTOP_APP`, validates `build.json`, and executes both `desktop` and `desktop-offline`. On Windows, `check_host()` requires a non-elevated session (`not IsUserAnAdmin()`), and bundled `postgres.exe` also refuses to start as an administrator.
- `scripts/windows_clients.py`, which copies pinned Windows database clients from `assets/desktop/windows-x64/tools` into `assets/tools/windows-x64` offline.
- `mise.toml`, which loads `_.file = [".env.example", ".env"]`, and `scripts/testing/backend_runs.py` plus `backend/internal/lib/testdb/testdb.go`, which lazily start `backend-db-test` via `docker compose up -d --no-recreate --wait --wait-timeout 60 backend-db-test` only when a selected package imports `testdb`.
- `scripts/environment/tests/native_runner_tools_test.py`, which already checks `platforms.windows-x64` entries in `mise.lock` for `go`, `python`, `uv`, `node`, `pnpm`, and `golangci-lint` during `test-scripts`.
- In `backend/`, no remaining Windows Go test requires de-elevation: `testfiles.RefuseNewFiles` and `testfiles.RefuseRead` set an explicit `DENY Everyone` ACE that blocks administrators as well, and `os.Geteuid()` returns `-1` on Windows.

## Goals / Non-Goals

**Goals:**
- Support pinned `mise` installation on Linux and Windows through `./.github/actions/read-mise-bootstrap` and `mise run verify-deps`.
- Run every applicable container-backed Windows x64 backend group (`other-1..3`, `logical`, `storage-providers`) natively on `windows-2025` against a disposable WSL2 Linux Docker Engine with `-race` and Neon/Cloud S3 secret boundaries.
- Run `mise run test-group desktop` on `linux/amd64`, `linux/arm64`, and `windows/amd64` from one `build-desktop` output without rebuilding.
- Remove unnecessary Windows tests (`TestPrivateFileAccess` with its `DATABASUS_READER_REPORTS` plumbing and cross-volume `filesystem_windows_test.go`) so `test-backend-windows` runs directly without workaround scripts.

**Non-Goals:**
- Running frontend or browser suites on Windows in CI (`frontend`, `browser-ui`, `e2e-unit`, `e2e-browser`, `lifecycle-*` remain on Linux `amd64`/`arm64`).
- Uploading unused `backend-durations-windows-amd64-*` artifacts, adding a de-elevation wrapper for Go tests, mounting VHDX drives, tearing down WSL2 on disposable `windows-2025` VMs, or collecting custom memory/disk metrics.
- Splitting `build-desktop` into three jobs or sharding `logical`.

## Decisions

### 1. Cross-platform `read-mise-bootstrap` without duplicating pin checks
- **Decision:** Add `windows-x64` (the official `mise.exe` binary checksum for `2026.12.4` from `SHASUMS256.txt`, which `jdx/mise-action` verifies after extracting the zip) to `tools/dependencies/mise-bootstrap.json`. Extend `get_bootstrap()` in `scripts/read_mise_bootstrap.py` to require `{"linux-x64", "linux-arm64", "windows-x64"}` (automatically enforcing it through the existing `get_bootstrap(root)` call in `scripts/dependencies/tool_pins.py`) without adding dead Windows code to `main()`. Keep the Linux `/usr/bin/python3` step in `.github/actions/read-mise-bootstrap/action.yml` and add a PowerShell branch (`if: runner.os == 'Windows'`, `shell: powershell`) that reads the JSON via `ConvertFrom-Json`, validates the version and 64-hex SHA-256 format, and writes outputs with `-Encoding ascii`.
- **Why:** Windows runners may lack system Python before `mise` is installed, while built-in PowerShell is always available. `scripts/environment/tests/native_runner_tools_test.py` already verifies `platforms.windows-x64` in `mise.lock`, so duplicating `WINDOWS_TOOLS` in `tool_pins.py` adds no value.

### 2. Remove Windows `TestPrivateFileAccess` and `filesystem_windows_test.go`
- **Decision:**
  - Move the Windows `blockRename(t, destination)` helper (called by cross-platform `replacement_test.go`) from `access_windows_test.go` into `backend/internal/lib/privatefiles/replacement_windows_test.go`.
  - Delete `backend/internal/lib/privatefiles/access_windows_test.go` and `backend/internal/lib/privatefiles/reader_supervisor_windows_test.go`.
  - Remove `DATABASUS_READER_REPORTS` and `reader-*.status` waiting from `scripts/testing/test_execution.py`, simplify `scripts/testing/tests/native_runner_lock_test.py` (removing `test_interrupts_after_creating_the_temporary_windows_reader`, `check_interruption`, the `("done", "failed")` loop, `use_repository_backend`, and the `DATABASUS_READER_INTERRUPT_PROBE` branch while keeping profile cleanup and unrelated-process preservation checks), and update `backend/internal/lib/testplatform/inventory_test.go` so `TestPrivateFileAccess` applies only to `target.GOOS == "linux"`.
  - Delete `backend/internal/modules/storages/internal/providers/local/filesystem_windows_test.go` and move `writes a sub-path file directly when the data folder is on another filesystem` from `storage_folder_test.go` into `filesystem_linux_test.go`.
- **Why:** Desktop targets a single Windows user, so testing a second local Windows user via a UAC supervisor adds complexity without protecting a real deployment mode and breaks standard Windows runner runs. Keeping `blockRename` preserves `replacement_test.go` on Windows, and moving the cross-filesystem subtest into `filesystem_linux_test.go` keeps Linux coverage while eliminating the `no second writable fixed drive` skip and any need for a VHDX mount on Windows.

### 3. Direct `scripts/ci/windows_docker_wsl.ps1` (loopback `127.0.0.1:2375`) for `test-backend-windows`
- **Decision:** Invoke `scripts/ci/windows_docker_wsl.ps1` directly from `ci-release.yml` without a wrapper composite action or teardown step (`windows-2025` is a disposable single-job VM). The script:
  1. Verifies `PROCESSOR_ARCHITECTURE == AMD64` and WSL2 availability.
  2. Writes `$env:USERPROFILE\.wslconfig` with `memory=8GB` and `localhostForwarding=true` so WSL2 leaves room for Go `-race` within the host's 16 GiB RAM.
  3. Provisions a disposable `Ubuntu-24.04` WSL2 distribution with Linux Docker Engine listening on loopback `tcp://127.0.0.1:2375`, binds `/c` -> `/mnt/c` and `/d` -> `/mnt/d`, and starts a hidden keepalive process so WSL2 stays running between CI steps.
  4. Polls `docker -H tcp://127.0.0.1:2375 info --format '{{.OSType}}'` until `linux` (switching `$ErrorActionPreference` to `'Continue'` around native stderr redirections so PowerShell 5.1 does not abort on `NativeCommandError`) and exports `DOCKER_HOST=tcp://127.0.0.1:2375` and `COMPOSE_CONVERT_WINDOWS_PATHS=1` to `$env:GITHUB_ENV`.
- **Why loopback without mutual TLS:** `windows-2025` is a disposable single-user VM where every step runs as the same runner account that already has root access through `wsl.exe`. Loopback `127.0.0.1:2375` provides the same network boundary without fragile OpenSSL certificate generation and `wslpath` conversion.
- **Job setup, secret scoping, and execution:** `test-backend-windows` (`windows-2025`, `fail-fast: false`, `timeout-minutes: 55`, matrix `other-1-of-3`, `other-2-of-3`, `other-3-of-3`, `logical`, `storage-providers`) reuses `env: *backend-required-tests` from `test-backend` (`&backend-required-tests`), installs pinned `go golangci-lint python`, runs `python scripts/run_tests.py --prepare-job ${{ matrix.group }}`, runs `scripts/ci/windows_docker_wsl.ps1`, installs pinned Windows database clients via `python scripts/windows_clients.py`, and executes `mise run test-group ${{ matrix.group }}` with `env: *backend-test-env` (`&backend-test-env` from `test-backend`'s `Run Go tests` step). It skips manual `.env.example` copying, manual `backend-db-test` startup, and `backend-durations` uploads. `scripts/ci/tests/neon_secret_test.py` verifies that `test-backend-windows` references `*backend-test-env` only on the Go test step and exposes no secrets elsewhere.
- **Parallelism:** `scripts/testing/backend_runs.py` sets `packages, parallel = 2, 2` for `other-*` and `logical`, and `1, 1` for `storage-providers` when `os.name == "nt"` in CI (retaining `-race`, `-failfast`, `-timeout 35m`).

### 4. Unpacked artifacts from `build-desktop` and two native Desktop jobs
- **Decision:** In `build-desktop`, archive `temp/desktop/linux-x64` and `temp/desktop/linux-arm64` as `tar.zst` (preserving POSIX permissions and symlinks) to upload `desktop-app-linux-x64` and `desktop-app-linux-arm64`, and upload `temp/desktop/win32-x64` directly as `desktop-app-win32-x64` (matching `desktop-windows`), with `if-no-files-found: error` and `retention-days: 1`.
- Add two jobs with `needs: [build-desktop]`, both included in `determine-version.needs`:
  - **`test-desktop-app-linux`** (`fail-fast: false`, matrix `amd64` on `namespace-profile-8vcpu-16ram-ubuntu-22-x64` and `arm64` on `namespace-profile-8vcpu-16ram-ubuntu-22-arm`): checks architecture via `scripts/check_native_architecture.sh`, installs `go node pnpm python`, runs `--prepare-job desktop`, extracts its matching artifact, installs Electron/Xvfb/bubblewrap system packages, and runs `mise run test-group desktop` with `DATABASUS_DESKTOP_APP`. If Namespace Ubuntu 22.04 seccomp blocks `bwrap --unshare-pid`, the fallback without weakening Chromium sandboxing is an isolated container with a scoped seccomp profile (matching `scripts/desktop_e2e_linux.py`) or a runner with user namespaces enabled.
  - **`test-desktop-app-windows`** (`namespace-profile-4vcpu-8ram-windows-2022-x64`): verifies `AMD64`, installs `go node pnpm python`, downloads `desktop-app-win32-x64`, runs `--prepare-job desktop`, and invokes `scripts/desktop_app_windows.ps1`. Following `scripts/desktop_e2e_windows.ps1`, the script creates a temporary `Users` account, grants access to the checkout, `mise` directories, `DATABASUS_DESKTOP_APP`, and `RUNNER_TEMP`, configures `git safe.directory`, passes CI and `mise` environment variables into an interactive Explorer session, verifies `SessionId > 0`, `UserInteractive`, and non-administrator execution, streams `mise run test-group desktop` output as UTF-8 under `$ErrorActionPreference = 'Continue'`, and removes the scheduled task, account, profile, and staging directory in `finally`.

## Risks / Trade-offs

- **`logical` runtime and 16 GiB RAM headroom on `windows-2025` with `-race` and WSL2.** -> Bounded parallelism (`-p=2 -parallel=2`), `.wslconfig` `memory=8GB`, and `timeout-minutes: 55` reduce OOM and timeout risk; `logical` can be sharded later if live runs show it needs splitting.
- **Concurrent access from three platforms to shared Neon and Cloud S3 test accounts.** -> Existing tests already isolate database names and prefixes between `linux/amd64` and `linux/arm64`; live CI will confirm collision-free execution with `windows/amd64`.
- **Possible seccomp denial of `bwrap --unshare-pid` on Namespace Ubuntu 22.04.** -> Verified on the first live `test-desktop-app-linux` run; fallback is described in Decision 4.
- **Review size budget (500 added lines).** -> Removing unnecessary Windows tests and dead plumbing, sharing `REQUIRED_TESTS` and secret blocks via YAML anchors, and omitting mutual TLS, teardown, Windows duration uploads, and VHDX keep additions under the 500-line ceiling (`Size rationale:` in `proposal.md`).

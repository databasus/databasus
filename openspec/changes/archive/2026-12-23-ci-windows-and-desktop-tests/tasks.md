# Tasks

## 1. Pin Windows x64 `mise` bootstrap

- [x] 1.1 Add the official `windows-x64` SHA-256 checksum for `mise` `2026.12.4` to `tools/dependencies/mise-bootstrap.json`, allow `windows-x64` in `get_bootstrap()` in `scripts/read_mise_bootstrap.py`, add a built-in PowerShell Windows branch to `.github/actions/read-mise-bootstrap/action.yml`, and update tests in `scripts/dependencies/tests/dependency_verification_test.py`.

## 2. Remove unnecessary Windows tests

- [x] 2.1 Move the `blockRename` Windows helper from `backend/internal/lib/privatefiles/access_windows_test.go` to `backend/internal/lib/privatefiles/replacement_windows_test.go`, delete `access_windows_test.go` and `reader_supervisor_windows_test.go`, remove `DATABASUS_READER_REPORTS` and `reader-*.status` waiting from `scripts/testing/test_execution.py`, simplify `scripts/testing/tests/native_runner_lock_test.py` (removing `test_interrupts_after_creating_the_temporary_windows_reader`, `check_interruption`, the `("done", "failed")` loop, `use_repository_backend`, and `DATABASUS_READER_INTERRUPT_PROBE` while preserving profile cleanup and unrelated-process safety on interruption), and update `backend/internal/lib/testplatform/inventory_test.go` so `TestPrivateFileAccess` targets `target.GOOS == "linux"` only.
- [x] 2.2 Delete `backend/internal/modules/storages/internal/providers/local/filesystem_windows_test.go` and move `writes a sub-path file directly when the data folder is on another filesystem` from `storage_folder_test.go` into `filesystem_linux_test.go`.

## 3. Windows backend CI on `windows-2025` with WSL2 Linux Docker Engine

- [x] 3.1 Create `scripts/ci/windows_docker_wsl.ps1` to verify `AMD64` and WSL2, write `$env:USERPROFILE\.wslconfig` with `memory=8GB`, start a disposable `Ubuntu-24.04` WSL2 instance with Linux Docker Engine on `tcp://127.0.0.1:2375`, bind-mount `/c` -> `/mnt/c` and `/d` -> `/mnt/d`, verify `docker info --format '{{.OSType}}' == linux`, and export `DOCKER_HOST=tcp://127.0.0.1:2375` and `COMPOSE_CONVERT_WINDOWS_PATHS=1` to `$env:GITHUB_ENV`.
- [x] 3.2 Update `scripts/testing/backend_runs.py` to set `-p=2 -parallel=2` for `other-*` and `logical` and `-p=1 -parallel=1` for `storage-providers` when `os.name == "nt"` in CI (with `-race`, `-failfast`, `-timeout 35m`), and add unit tests in `scripts/ci/tests/backend_ci_execution_test.py`.
- [x] 3.3 Add YAML anchors `&backend-required-tests` and `&backend-test-env` in `test-backend` and add the `test-backend-windows` matrix job on `windows-2025` (`fail-fast: false`, `timeout-minutes: 55`, groups `other-1-of-3`, `other-2-of-3`, `other-3-of-3`, `logical`, `storage-providers`) in `.github/workflows/ci-release.yml` using `env: *backend-required-tests`, `AMD64` check, pinned `go golangci-lint python`, `--prepare-job`, `scripts/ci/windows_docker_wsl.ps1`, `python scripts/windows_clients.py`, and `mise run test-group` with `env: *backend-test-env` (without manual `.env` / `backend-db-test` setup or `backend-durations` uploads).

## 4. Native Electron tests on Linux x64, Linux arm64, and Windows x64

- [x] 4.1 Update `build-desktop` in `.github/workflows/ci-release.yml` to upload three unpacked build artifacts after the single `mise run desktop:build` call (`desktop-app-linux-x64` and `desktop-app-linux-arm64` as `tar.zst`, `desktop-app-win32-x64` directly as a directory, `if-no-files-found: error`, `retention-days: 1`).
- [x] 4.2 Add the `test-desktop-app-linux` matrix job (`amd64` and `arm64`, `needs: [build-desktop]`, `fail-fast: false`) and the `test-desktop-app-windows` job (`namespace-profile-4vcpu-8ram-windows-2022-x64`, `needs: [build-desktop]`) in `.github/workflows/ci-release.yml`, along with `scripts/desktop_app_windows.ps1` (interactive Explorer session under a temporary ordinary user with CI/`mise` environment forwarding, checkout/`mise`/`RUNNER_TEMP` permissions, `git safe.directory`, and `finally` cleanup), running `--prepare-job desktop` and `mise run test-group desktop` with `DATABASUS_DESKTOP_APP`.

## 5. Release gate, automated tests, documentation, and local verification

- [x] 5.1 Add `test-backend-windows`, `test-desktop-app-linux`, and `test-desktop-app-windows` to `determine-version.needs` in `.github/workflows/ci-release.yml`, and update local tests in `scripts/release/tests/release_gate_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/frontend_lint_test.py`, `scripts/ci/tests/neon_secret_test.py`, `scripts/ci/tests/backend_ci_execution_test.py`, and `scripts/testing/tests/test_group_test.py`.
- [x] 5.2 Update `docs/testing.md` (remove references to the deleted Windows `TestPrivateFileAccess` and second-drive checks, and document `test-backend-windows`, `test-desktop-app-linux`, and `test-desktop-app-windows` in CI).
- [x] 5.3 Run `mise run test-change ci-windows-and-desktop-tests`, cross-compile the affected Windows tests (`GOOS=windows go -C backend test -c -o /dev/null ./internal/lib/privatefiles ./internal/modules/storages/internal/providers/local`), and run `mise run backend:lint`, `mise run lint-workflows`, `mise run python:lint`, and `mise run verify-deps`, confirming every check passes.

## Workflow follow-up

- After pushing to a development branch, trigger a manual `workflow_dispatch` in GitHub Actions to observe live runs of `test-backend-windows`, `test-desktop-app-linux` (`amd64`, `arm64`), and `test-desktop-app-windows` (`amd64`), confirm `bwrap` works on Namespace Ubuntu 22.04, and measure `logical` duration on `windows-2025`.

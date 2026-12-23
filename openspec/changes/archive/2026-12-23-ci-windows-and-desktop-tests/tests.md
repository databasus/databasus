# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `tools/dependencies/mise-bootstrap.json`, `scripts/read_mise_bootstrap.py`, `.github/actions/read-mise-bootstrap/action.yml` | `suite scripts` (`scripts/dependencies/tests/dependency_verification_test.py`) | Bootstrap metadata and `get_bootstrap()` changes affect offline `verify-deps` pin checks and `mise` checksum resolution |
| `backend/internal/lib/privatefiles/*` (remove Windows access tests, move `blockRename` into `replacement_windows_test.go`), `backend/internal/lib/testplatform/inventory_test.go`, `scripts/testing/test_execution.py`, `scripts/testing/tests/native_runner_lock_test.py` | `backend ./internal/lib/privatefiles`, `backend ./internal/lib/testplatform`, `suite scripts` | Removing Windows `TestPrivateFileAccess` and `DATABASUS_READER_REPORTS` affects `testplatform` inventory, `privatefiles` build/execution, and runner interruption cleanup |
| `backend/internal/modules/storages/internal/providers/local/storage_folder_test.go`, `filesystem_linux_test.go` (remove `filesystem_windows_test.go`) | `backend ./internal/modules/storages/internal/providers/local` | Moving the cross-filesystem subtest into `filesystem_linux_test.go` must keep Linux coverage intact without breaking Windows test compilation |
| `scripts/testing/backend_runs.py`, `.github/workflows/ci-release.yml`, `scripts/ci/windows_docker_wsl.ps1`, `scripts/desktop_app_windows.ps1` | `suite scripts` (`scripts/release/tests/release_gate_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/frontend_lint_test.py`, `scripts/ci/tests/neon_secret_test.py`, `scripts/ci/tests/backend_ci_execution_test.py`, `scripts/testing/tests/test_group_test.py`) | New jobs, `build-desktop` artifacts, `backend_runs.py` flags, and `determine-version` dependencies affect release gating, secret boundaries, and workflow checks |
| `docs/testing.md` | `backend ./internal/lib/testplatform` | Platform documentation must stay aligned with `testplatform` |

## Not selected

- `suite desktop`: `desktop/`, `scripts/testing/desktop_runs.py`, and `scripts/desktop_build.py` are unchanged; `DATABASUS_DESKTOP_APP` and `--prepare-job desktop` validation are already covered in `suite scripts` (`scripts/testing/tests/runner_linux_test.py`).
- `frontend/...`, `suite browser-ui`, `suite e2e-unit`, `suite e2e-browser`, `suite lifecycle`, `suite upgrade`: frontend, browser controller, and server upgrade code are unchanged.
- Remaining `backend/...` packages: backend production code is unchanged; only test files in `privatefiles`, `providers/local`, and `testplatform` were edited (and Windows test cross-compilation for those packages is verified in Task 5.3).
- Live execution of Windows CI jobs (`windows-2025` with WSL2 and Namespace Windows) cannot run on the Linux development host; local runs verify workflow contracts, secret boundaries, `backend_runs.py`, `testplatform`, and the remaining Linux tests of the affected packages.

## Selection

```tests
backend ./internal/lib/privatefiles
backend ./internal/lib/testplatform
backend ./internal/modules/storages/internal/providers/local
suite scripts
```

# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `.github/workflows/ci-release.yml` | `suite scripts` (`scripts/release/tests/release_gate_test.py`, `scripts/release/tests/artifact_transfer_test.py`, `scripts/ci/tests/workflow_permissions_test.py`, `scripts/ci/tests/workflow_lint_test.py`, `scripts/ci/tests/ci_events_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/dependencies/tests/dependency_verification_test.py`) | Adding `build-desktop-release` and updating `release` touches release gating, permissions, action pinning, bounded artifact transfers, and the `Create GitHub Release` shell step (which is executed directly against a stub `gh` binary in `release_gate_test.py`). |
| `scripts/desktop_package.py` | `suite scripts` | Adding the `release <destination>` CLI branch modifies `scripts/desktop_package.py` without changing `package()`. |
| `scripts/release/tests/release_gate_test.py`, `scripts/release/tests/artifact_transfer_test.py` | `suite scripts` | New assertions verify release gating, read-only permissions on `build-desktop-release`, retry-transfer anchors, and real execution of the `Create GitHub Release` step for complete and missing-asset cases. |

## Not selected

- `suite desktop`, `suite desktop-e2e-*`, `suite desktop-session-gnome`: Electron runtime (`desktop/`), `scripts/desktop_build.py`, `scripts/desktop_nsis.py`, `scripts/desktop/nfpm.yaml`, and `package()` remain unchanged; the new CLI branch only loops over existing `package()` calls for the six release target/method pairs.
- `backend/...`, `frontend/...`, `suite browser-ui`, `suite e2e-unit`, `suite e2e-browser`, `suite lifecycle`, `suite upgrade`: backend, frontend, verification agent, browser suites, and server images are untouched.
- `suite review-hooks`: OpenCode review hooks and plugins are untouched.
- Live GitHub Actions execution and GitHub Releases upload cannot run locally without a push to `main`; local verification checks workflow syntax (`mise run lint-workflows`), tool pins (`mise run verify-deps`), workflow contracts (`suite scripts`), and live execution of the `Create GitHub Release` step with a stub `gh` binary.

## Selection

```tests
suite scripts
```

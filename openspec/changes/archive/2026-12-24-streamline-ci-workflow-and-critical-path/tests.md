# Test plan

## Impact

- `.github/workflows/ci-release.yml`, `scripts/release/tests/release_gate_test.py`, `scripts/release/tests/artifact_transfer_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/ci_events_test.py`, and `scripts/ci/tests/build_inputs_test.py`: consolidating `build-storage-image` and `build-image` into `build-docker-image` + `e2e-docker-image`, sharding `arm64` browser lifecycle jobs and reordering workflow sections can break release-gate, artifact-transfer, build-input and event assertions; covered by `suite scripts`.
- `scripts/run_tests.py`, `scripts/testing/test_selection.py`, `scripts/ci/ci_selection.py`, `scripts/testing/tests/test_group_test.py`, and `scripts/testing/tests/native_runner_selection_test.py`: adding `lifecycle-<group>-<index>-of-<count>` shard selection, CI preflight normalization and `--shard` argument forwarding can break group resolution, preflight validation or command dispatch; covered by `suite scripts`.
- `docs/testing.md`: documentation update only; cannot break automated tests.

## Not selected

- `suite e2e-unit` and `suite lifecycle-interruption-checks`: `e2e/browser/` is unchanged; `e2e/browser/unit/` does not import or invoke `scripts/run_tests.py`, `scripts/testing/test_selection.py` or `scripts/ci/ci_selection.py`, and `e2e/browser/lifecycle_interruption/test_lifecycle_interruption.py` invokes `mise run e2e:lifecycle` directly without `scripts/run_tests.py`, building the Docker image from scratch and exercising none of the workflow or runner dispatch changes.
- Backend Go packages (including `backend/internal/lib/testplatform`, since `groups.json` is unchanged), frontend React/browser-UI tests, `suite desktop`, `suite desktop-e2e-*`, `suite desktop-session-gnome`, `suite e2e-browser`, `suite lifecycle`, and `suite upgrade`: no application source code, Dockerfiles, Desktop package contents, browser E2E scenarios, or database engine code change; the change alters only CI job topology, merged Docker image job names and shard dispatch.

## Selection

```tests
suite scripts
```

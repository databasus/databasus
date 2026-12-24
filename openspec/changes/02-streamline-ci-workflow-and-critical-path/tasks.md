# Tasks

## 1. Support sharded browser lifecycle groups in the shared test runner

- [ ] 1.1 Extend `scripts/testing/test_selection.py`, `scripts/ci/ci_selection.py` and `scripts/run_tests.py` so `mise run test-group lifecycle-<group>-<index>-of-<count>` parses the shard, normalizes `lifecycle-<group>-<index>-of-<count>` to `lifecycle-<group>` during CI preflight validation (`get_job_selection`), enforces `DATABASUS_IMAGE` in CI, dispatches `mise run e2e:lifecycle <group> --shard <index>/<count>`, and rejects invalid shard syntax or out-of-bounds shards before starting services (relying on the lifecycle suite to fail when a valid shard collects no cases). Add unit tests in `scripts/testing/tests/test_group_test.py` and a full `--prepare-job` -> `--group` CI round-trip test (`GITHUB_ACTIONS=true`, `CI=true`) in `scripts/testing/tests/native_runner_selection_test.py`. Verify with `mise exec -- python3 -m unittest scripts/testing/tests/test_group_test.py scripts/testing/tests/native_runner_selection_test.py`.

## 2. Consolidate Docker builds, shard arm64 lifecycle and organize workflow sections

- [ ] 2.1 Update `.github/workflows/ci-release.yml` to replace `build-storage-image` and `build-image` with a single native `build-docker-image` (`amd64`/`arm64`) feeding parallel `e2e-docker-image`, `test-e2e-browser`, `test-e2e-browser-lifecycle` (with 2 shards per group on `arm64`, 30-minute timeout), `test-upgrade` and `test-filesystems`, and group jobs cleanly by layer with section comments while keeping all other working job IDs unchanged. Verify with `mise run lint-workflows`.

## 3. Update CI verification tests and testing documentation

- [ ] 3.1 Update workflow assertions in `scripts/release/tests/release_gate_test.py`, `scripts/release/tests/artifact_transfer_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/ci_events_test.py` and `scripts/ci/tests/build_inputs_test.py` to match `build-docker-image`, `e2e-docker-image` and the sharded `arm64` lifecycle matrix, and update `docs/testing.md`. Verify with `mise exec -- python3 -m unittest discover -s scripts -p '*_test.py'` and `mise run lint-workflows`.

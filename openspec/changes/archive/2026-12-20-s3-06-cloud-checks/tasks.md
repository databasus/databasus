# Tasks

## 1. Require verified results

- [x] 1.1 Reproduce and fix confirmed S3 defects with regression coverage. Repeat each failure live. Run `mise run backend:lint` and the nine-target command below. Record all thirteen results in tests.md. Any missing, skipped or inconclusive check blocks rollout.
- [x] 1.2 Require all thirteen children on both architectures in ci-release.yml. Include the separate AWS plain result and bucket setting. Scope secrets and the shared flag to the storage test step. Update docs/testing.md. Keep workflow and credential assertions in neon_secret_test.py. Remove its simulated Go process and event generator. Test child outcomes and process failure once in the existing native_runner_selection_test.py fixture. Run `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise exec -- python3 -m unittest discover -s scripts/testing/tests -t scripts -p 'native_runner_selection_test.py'` and `mise run lint`.

```sh
mise exec -- env TEST_IS_CLOUD_S3_REQUIRED=true \
  go -C backend test -v -count=1 -race -p=1 -parallel=1 -failfast -timeout 35m \
  ./internal/modules/storages/internal/providers \
  -run 'Test.*ObjectStorage'
```

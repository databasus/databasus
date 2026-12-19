# Tasks

## 1. Prepare test destinations

Live writes require the dedicated buckets, lock and expiry rules and scoped local credentials from design.md.

- [ ] 1.1 Document setup, rotation and manual cleanup in docs/testing.md. Comment settings in .env.example. Replace per-cloud S3 flags with `TEST_IS_CLOUD_S3_REQUIRED`. Share validation between the provider table and the R2 restart case before storage creation. Verify refusals and restart with `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages -run 'TestDecideObjectStorageRun|TestKeyRedactor|TestStorageFileCleanupCompliance'`.

## 2. Share the lifecycle

- [ ] 2.1 Inspect probes and complete inventories before teardown. Check each ordinary prefix again in shared teardown. Remove prefix timestamps, the Neon storage sweep and its tests, both diagnostic cases in tests.md and unused helpers. Keep overlapping MinIO cycles with explicit and discovered regions. Drop the standalone duplicate and the extra listings after both runs finish. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers -run 'TestGarageObjectStorage|TestNeonObjectStorageCycleOnContainer'`.
- [ ] 2.2 Add B2, AWS, Supabase and UpCloud to the cycle. Discover the UpCloud region and reject non-S3 endpoints before signing. Run the standard deletion preflight on Supabase before any write, preserve both clients' paths and limit independent retries. Verify locally with `go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages/internal/providers/s3 -run 'TestDecideObjectStorageRun|TestObjectStorageGateway|TestGateway|TestSaveFileRetries|TestDeleteFile|TestTestConnection'`.
- [ ] 2.3 Add four protection cases. Distinguish active retention in preflight and deletion, verify R2's exact refusal and reuse deferred cleanup tests. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages ./internal/modules/storages/internal/files -run 'TestMinIOObjectStorageProtection|TestCheckDeletion|TestDeleteFile|TestStorageFileCleanupProtection|TestClaimDue|TestRunPass'`.

## 3. Require verified results

- [ ] 3.1 Reproduce and fix confirmed S3 defects with regression coverage. Repeat each failure live. Run `mise run backend:lint` and the eight-target command below. Record all twelve results in tests.md. Any missing, skipped or inconclusive check blocks rollout.
- [ ] 3.2 Require all twelve children on both architectures in ci-release.yml. Scope secrets and the shared flag to the storage test step. Update docs/testing.md. Keep workflow and credential assertions in neon_secret_test.py. Remove its simulated Go process and event generator. Extend the existing required-child test in native_runner_selection_test.py to cover all child outcomes and a nonzero process exit after all tests pass. Run `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise exec -- python3 -m unittest discover -s scripts/testing/tests -t scripts -p 'native_runner_selection_test.py'` and `mise run lint`.

```sh
mise exec -- env TEST_IS_CLOUD_S3_REQUIRED=true \
  go -C backend test -v -count=1 -timeout 40m ./internal/modules/storages/internal/providers \
  -run 'Test.*ObjectStorage|TestKeyRedactor'
```

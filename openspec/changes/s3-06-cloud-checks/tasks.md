# Tasks

## 1. Prepare test destinations

Before live writes, verify the [bucket prerequisites](design.md#prepare-buckets-first) and [outstanding setup](tests.md#development-verification).

- [ ] 1.1 Document setup, rotation and manual cleanup in docs/testing.md. Comment settings in .env.example. Replace per-cloud S3 flags with `TEST_IS_CLOUD_S3_REQUIRED`. Require distinct AWS bucket names, including `TEST_AWS_S3_PLAIN_BUCKET`. Share table-driven settings validation with the R2 restart check before storage creation. Verify refusals and restart with `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages -run 'TestDecideObjectStorageRun|TestKeyRedactor|TestStorageFileCleanupCompliance'`.

## 2. Share the lifecycle

- [ ] 2.1 Check probes and report leftovers before cleanup. Reuse the final cancellation inventory as [designed](design.md#one-shared-cycle). Remove prefix timestamps and the Neon storage sweep. Adapt the old-prefix fixture to verify the object and upload survive both overlapping MinIO cycles with explicit and discovered regions. Drop sweep-only tests, the duplicate cycle, redundant listings, both excluded diagnostics and unused helpers. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers -run 'TestGarageObjectStorage|TestNeonObjectStorageCycleOnContainer'`.
- [ ] 2.2 Add B2, both AWS buckets, Supabase and UpCloud to the cycle. Confirm the plain AWS bucket has never been versioned before writing. Validate the UpCloud S3 endpoint before signing and discover its region. Check Supabase deletion before writing, preserve both clients' paths and cover [listing semantics](specs/managed-object-storage-tests/spec.md#requirement-supabase-uses-a-dedicated-test-bucket). Use SDK retries within the independent request budget where safe. Verify locally with `go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages/internal/providers/s3 -run 'TestDecideObjectStorageRun|TestObjectStorageGateway|TestGateway|TestSaveFileRetries|TestDeleteFile|TestTestConnection'`.
- [ ] 2.3 Add four protection cases. Distinguish active retention in preflight and deletion, verify R2's native refusal on deletion after an ordinary write and reuse deferred cleanup tests. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages ./internal/modules/storages/internal/files -run 'TestMinIOObjectStorageProtection|TestCheckDeletion|TestDeleteFile|TestStorageFileCleanupProtection|TestClaimDue|TestRunPass'`.

## 3. Require verified results

- [ ] 3.1 Reproduce and fix confirmed S3 defects with regression coverage. Repeat each failure live. Run `mise run backend:lint` and the nine-target command below. Record all thirteen results in tests.md. Any missing, skipped or inconclusive check blocks rollout.
- [ ] 3.2 Require all thirteen children on both architectures in ci-release.yml. Include the separate AWS plain result and bucket setting. Scope secrets and the shared flag to the storage test step. Update docs/testing.md. Keep workflow and credential assertions in neon_secret_test.py. Remove its simulated Go process and event generator. Test child outcomes and process failure once in the existing native_runner_selection_test.py fixture. Run `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise exec -- python3 -m unittest discover -s scripts/testing/tests -t scripts -p 'native_runner_selection_test.py'` and `mise run lint`.

```sh
mise exec -- env TEST_IS_CLOUD_S3_REQUIRED=true \
  go -C backend test -v -count=1 -race -p=1 -parallel=1 -failfast -timeout 35m \
  ./internal/modules/storages/internal/providers \
  -run 'Test.*ObjectStorage|TestKeyRedactor'
```

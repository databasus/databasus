# Tasks

## 1. Verify evidence

Before live writes, verify the [bucket prerequisites](../2026-12-20-s3-06-cloud-checks/design.md#prepare-buckets-first) and [setup checks](../2026-12-20-s3-06-cloud-checks/tests.md#development-verification).

- [x] 1.1 Exercise UpCloud location recovery, invalid inventory, unsafe preflights, transient recovery and refusal to replay unsafe operations with `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers -run TestObjectStorageGateway`.
- [x] 1.2 Add four protection cases with independent byte checks and bounded teardown on failure. Distinguish active retention in preflight and deletion, verify R2's native refusal on deletion after an ordinary write and reuse deferred cleanup tests. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages ./internal/modules/storages/internal/files -run 'TestMinIOObjectStorageProtection|TestCheckDeletion|TestDeleteFile|TestStorageFileCleanupProtection|TestClaimDue|TestRunPass'`.

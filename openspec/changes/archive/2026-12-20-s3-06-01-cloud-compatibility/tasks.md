# Tasks

## 1. Prepare cloud inspection

- [x] 1.1 Add commented settings, validate each service before signing and share R2 settings with the restart test. Resolve UpCloud once with a bounded read before creating the inspection and cleanup clients. Run `mise exec -- go -C backend test -count=1 ./internal/modules/storages -run TestStorageFileCleanupCompliance` and the [06.03 failure checks](../2026-12-20-s3-06-03-cloud-protection/tasks.md).
- [x] 1.2 Handle unset B2 policies, identify lock refusals and allow 30 seconds for the main probe while retaining separate two-second limits for failure cleanup and abort. Run `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run 'TestCheckDeletion|TestDeleteFile|TestTestConnection'`. Repeat live in the [combined check](../2026-12-20-s3-06-cloud-checks/tasks.md).

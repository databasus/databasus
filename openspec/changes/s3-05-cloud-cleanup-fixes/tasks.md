# Tasks

## 1. AWS policy evidence

- [ ] 1.1 Reproduce the two policy responses and unsafe lookalikes in the existing S3 fixtures before changing classification. Extend TestSaveFileCompliance to reject a requested minimum when the committed version returns an unset policy. Verify protected writes, preflight, exact deletion and retention across restart with `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages -run 'TestCheckDeletion|TestDeleteFile|TestStorageFileCleanupProtection|TestSaveFileCompliance'`. Repeat the [unlocked version deletion check](tests.md#development-verification) on AWS.

## 2. Concurrent Neon uploads

- [ ] 2.1 Reproduce the overlap in the TLS fixture before updating the obsolete foreign-upload expectation. Implement scoped filtering and pagination. Verify both operations, rejection boundaries and cleanup with `mise exec -- go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 ./internal/modules/storages -run 'TestCheckDeletion|TestDeleteFile|TestStorageFileCleanup' -skip '^TestStorageFileCleanupCompliance$/^keeps_cleanup_pending_after_clearing_the_minimum_on_R2$'`. Repeat the Neon check in tests.md and run `mise run backend:lint`.

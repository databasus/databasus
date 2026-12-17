# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Ordinary deletion and shared request fixture | TestDeleteFile, TestCheckDeletion, TestSaveFile and S3 package | Reproduce paired IDs and 501 before fixing. Require no batch or version discovery on success. Stop at the first marker even with 1,000 keys. Assert exact paths, marker and version headers, retries, pagination, refusals and cancelled writes. Preserve version batch and lock tests. |
| Pending work and recovery guidance | TestStorageFileCleanup, TestS3, TestTestStorage, TestRunPass and TestWriteFile | Check short leases, original address, worker restarts and older checkpoints. Check sequential success then refusal, queue release and no deletes next pass. Restart a legacy acknowledgement plus refusal with confirmed unversioned storage and version listing unavailable. Require zero version calls, only the remaining key deleted and queue release. For unresolved marker evidence require version discovery, recorded 501 failure, pending work and intact neighbors. |
| Ordinary checkpoint size | TestStorageFileCleanupRetry | In the existing 1,001-part journey inspect the committed PostgreSQL checkpoint during the first and thousandth individual DELETE. Require both in-flight records to contain no inventory entries or pending pages and to retain the destination and prior success where applicable. Interrupt before the next delete, restart and verify fresh discovery and only the last part removed. Reuse the lost-reply case to prove an empty in-flight record still requires version discovery. |
| Shared S3 file operations | TestFileOperations/S3 and managed cycles | MinIO and configured Neon use the same deletion and cancellation paths. |
| Held deletion proxy | TestAbandonStorageCleanup, TestDeleteStorageRegistrationRace and TestStorageCleanupLifecycle | Hold the claimed object deletion across concurrent abandonment, registration or storage changes. Keep both late success and refusal cases. Exclude multipart aborts. |
| Published MinIO copies | TestDeleteLogicalBackup and TestLogicalBackupRetention | Explicit and scheduled cleanup must remove discarded copies while retaining selected backups. |

## Not selected

- No schema, engine, UI or backup format changes. Published logical deletion and retention represent secondary, physical and instance copy removal through the same file worker. No scheduler, engine output or WAL selection changes. No mandatory external credentials. A skipped Neon test proves nothing about Neon.

## Selection

```tests
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/backups -run ^TestStorageCleanupLifecycle$
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage|^TestAbandonStorageCleanup$|^TestDeleteStorageRegistrationRace$
backend ./internal/modules/storages/internal/files -run TestRunPass|TestWriteFile
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
```

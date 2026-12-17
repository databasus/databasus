# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Verified R2 evidence and probes | S3 package including TestTestConnection, TestCheckDeletion and TestDeleteFile | For each upload require the issued ID read and its own 501 NotImplemented before reading that key. A 403 on the second ID must fail without a second key read. Inspect signing scope for omitted and explicit regions and normal location discovery elsewhere. Reject non-R2 ID fallback and R2 lookalikes including a gateway path and a nondefault port on an otherwise valid account host. Neither may authorize key readback or deletion based on the R2 errors. Change replies mid-operation and require fresh evidence before removal and final confirmation. Assert zero object DELETE requests for both R2 keys after successful readback of both uploads, on replacement or cancellation, and when the second upload or verification fails. Count aborts separately and preserve exact immutable-version cleanup elsewhere. |
| Same-status errors | TestTestConnection, TestCheckDeletion and TestDeleteFile | On a verified account return well-formed 400 InvalidArgument naming another parameter, then separately 501 with a different code on version listing or ID read. Deny key readback after each mismatch. For mismatched discovery deny key deletion and ordinary absence even with empty key listings. |
| Storage access and cleanup documentation | TestS3, TestTestStorage and TestStorageFileCleanup | Verify draft and saved outcomes, denied access, stale revisions, no leaked credentials and durable recovery after interruption. |
| Shared ordinary path | Garage, MinIO and Neon cycles and TestFileOperations/S3 | Retain the existing Garage identity tests, Neon-only missing multipart prefix and ordinary behavior on unknown hosts. Run the gateway scenarios from 03. |
| Shared S3 backup operations | TestRunPass, TestWriteFile, TestDeleteLogicalBackup and TestLogicalBackupRetention | Exercise registration, worker recovery and deletion of published MinIO copies while retained copies survive. These paths also serve physical and instance copies. |

## Not selected

- No real R2 credentials in release checks. The schedule belongs to 06. No engine-specific work, schema, UI or storage-type changes.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run TestRunPass|TestWriteFile
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

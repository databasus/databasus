# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared cycle | TestR2ObjectStorage, Neon, MinIO, Garage | Check both probes, lengths and SHA-256, preflights and independent listings before and after deletion and after cancellation. A wrong prefix must fail before teardown. |
| Settings and isolation | ObjectStorage cases, TestKeyRedactor | Check optional, partial, invalid, required and refused settings, redaction and host validation. On MinIO exercise overlapping runs, scoped aborts, individual deletes and failed cleanup. Stop R2 teardown on history, markers or uncertainty. |
| Saved and draft tests | TestS3, TestTestStorage | Check permissions, revisions, unchanged secrets and successful reads despite pending cleanup. |
| Probe verification | TestTestConnection, multipart and protection cases | Try both IDs independently. Cover missing IDs, structured 501, denied reads, timeouts, malformed errors, known history and Object Lock. Reject missing, duplicate or wrong response IDs, changed bytes and missing, swapped or replaced owners. Never delete key-verified or null probes, even after failure. |
| Discovery and transfers | S3 endpoint cases, TestFileOperations/S3, R2 | Check blank and explicit regions, nested keys and literal escapes. Exclude lookalikes, paths, other ports, HTTP and unverified TLS from the exception. |
| Inventory and retry | TestCheckDeletion, TestDeleteFile, TestStorageFileCleanup | Exercise R2 locally without extra location or version listings. Check read-only preflight, complete pages, per-key mode, intact neighbors and final absence. Reject unrelated errors, denials, malformed replies and changed evidence. Retry a native lock after partial removal and restart. Preserve mandatory scans after ambiguous responses and the Garage and Neon boundaries. |
| Published copies | TestRunPass, TestDeleteLogicalBackup, TestLogicalBackupRetention | Preserve lease checks, multi-storage deletion, blocked manual deletion with restore access and retention skips. |

## Not selected

- No changes to engines, UI, schema or release CI. Without R2 settings the live cycle and region discovery remain unverified.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

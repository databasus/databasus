# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared cycle | TestR2ObjectStorage, Neon, MinIO, Garage | Check both probes, lengths and SHA-256, preflights and independent listings before and after deletion and after cancellation. A wrong prefix must fail before teardown. Require the named R2 subtest to pass or explicitly skip for absent optional settings. An empty selection fails verification. |
| Settings and isolation | ObjectStorage cases, TestSweepAbandonedNeonObjectStoragePrefixes and TestKeyRedactor | Check optional, partial, invalid, required and refused settings, redaction and host validation. Exercise overlapping runs and scoped aborts on MinIO. Check zero batch calls and reject individual deletes in the existing proxy. Check that failed teardown names the key and a failed Neon sweep only logs it. Preserve listing failures and neighboring prefixes. Stop all further R2 removal on history, markers or uncertainty. Verify the isolated probe prefix is empty after teardown. |
| Discovery and transfers | S3 endpoint cases, TestFileOperations/S3, R2 | Check blank and explicit regions, nested keys and literal escapes. Exclude lookalikes, paths, other ports, HTTP and unverified TLS from the exception. |
| Original protection request | TestStorageFileCleanupCompliance, TestCheckDeletion and TestDeleteFile | Clear the minimum after a protected write fails. Restart and check that the stored request still precludes ordinary R2 cleanup even without a deadline. Refuse key deletion and absence on unavailable version evidence. Check the reverse edit on an ordinary file. Preserve holds, retention and whole-file deferral. |
| Inventory and retry | TestCheckDeletion, TestDeleteFile, TestStorageFileCleanup | Exercise R2 locally without extra location or version listings. Check read-only preflight, complete pages, per-key mode, intact neighbors and final absence. Distinguish the signed query response from header-authenticated 403, errors naming x-id, malformed replies and changed evidence. Retry a native lock after partial removal and restart. Preserve mandatory scans after ambiguous responses and the Garage and Neon boundaries. |
| Gateway cleanup after restart | TestS3GatewayCleanup | Changing the gateway path must invalidate the saved checkpoint even when the recorded destination matches the edited settings. |
| Published copies | TestRunPass, TestDeleteLogicalBackup, TestLogicalBackupRetention | Preserve lease checks, multi-storage deletion, blocked manual deletion with restore access and retention skips. |

## Not selected

- 04-01 covers saved and draft readback. No changes to engines, UI, schema or release CI. Without R2 settings the live cycle and region discovery remain unverified.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestStorageFileCleanup
backend ./internal/modules/storages -run ^TestS3GatewayCleanup$
backend ./internal/modules/storages/internal/providers -run ^TestR2ObjectStorage$/^saves,_reads_and_deletes_files_with_nothing_left_behind_on_R2$
backend ./internal/modules/storages/internal/providers -run ^Test(.*ObjectStorage.+|NeonObjectStorage|GarageObjectStorage|KeyRedactor)$
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

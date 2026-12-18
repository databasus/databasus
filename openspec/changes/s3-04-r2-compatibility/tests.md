# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved and draft checks | TestTestStorage and TestS3 | Verify both writes with missing IDs under denied, unsupported and inconclusive version inspection. Check stale revisions, permissions, unchanged settings and secret redaction. Pair a passing check with pending backup cleanup when history remains unknown. |
| Readback across services | TestTestConnection and multipart failures | On R2 and another host try each issued ID before a key read. Accept only a structured 501 NotImplemented or an absent ID. Reject a denied second ID read, timeouts, malformed errors, other 501 codes, known history and requested protection without fallback. Fail missing, swapped or replaced ownership and changed bytes. Retain null, immutable and protected cases. |
| Exact read identity | TestTestConnection, multipart failures and TestTestStorageProtection | Echo the committed ID and per-write owner in successful GET fixtures, including protected reads. Ignore versionId and return identical replacement bytes. Independently omit, duplicate or change the response ID and omit or change the owner. Require failure, no key retry and no delete of that probe. Verify positive removal targets only the original version. |
| Probe ownership | TestTestConnection | Count zero object deletes for two key reads, replacement, cancellation and second upload or verification failure after a first key read. Count scoped multipart aborts separately. Preserve exact immutable cleanup in mixed cases. |
| R2 scope and signing | S3 package and gateway from 03 | Check small and multipart transfers, cancellation and nested keys. Verify auto scope without location lookup only on verified R2, explicit regions and ordinary discovery elsewhere. Reject false matches on lookalikes, paths, other ports, HTTP and unverified TLS. |
| Ordinary cleanup and documentation | TestCheckDeletion, TestDeleteFile and TestStorageFileCleanup | Pair 400 InvalidArgument for X-Amz-Algorithm with 501 NotImplemented on version listing. Require failed preflight, no key deletion and pending work after restart despite successful readback or empty current listings. Vary parameter, code, host, malformed XML and 403. Restore complete version access and verify safe completion. Retain protection, mode changes and mandatory scans. |
| Shared ordinary path | Garage, MinIO and Neon cycles and TestFileOperations/S3 | Retain the existing Garage identity tests, Neon-only missing multipart prefix and ordinary behavior on unknown hosts. Run the gateway scenarios from 03. |
| S3 cleanup lease | TestRunPass/rejects_cleanup_progress_after_lease_expiry_and_reassignment | An expired claim cannot save progress or delete the object. The reassigned claim can finish. |
| Published S3 copies | TestDeleteLogicalBackup and TestLogicalBackupRetention | Check three-storage deletion, replacement refusal and retention of protected copies on MinIO. |

## Not selected

- No real R2 credentials in release checks. The schedule belongs to 06. No engine-specific work, schema, UI or storage-type changes.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

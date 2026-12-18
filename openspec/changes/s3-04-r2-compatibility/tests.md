# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Real R2 and shared cycle | TestR2ObjectStorage, Neon, MinIO and Garage | Check both probes, 1 KiB and 20 MiB transfers, length and SHA-256, both preflights and deletes, cancellation after a confirmed part and independent absence before teardown. Recheck the entire prefix. |
| Configuration, isolation and guide | ObjectStorage cases and TestKeyRedactor | Check absent, partial, invalid, required and refused settings, wrong host and redaction. On MinIO cover overlap, foreign keys, incomplete discovery, scoped aborts and individual cleanup after success or failure. Require the R2 test to fail without destructive cleanup on history, markers or uncertain mode. Preserve earlier failures. |
| Saved and draft checks | TestTestStorage and TestS3 | Confirm both writes despite unknown history, pending backup cleanup, permissions, stale revisions, unchanged settings and secret redaction. |
| Probe reads | TestTestConnection, multipart failures and TestTestStorageProtection | Reuse generic cases. Try each ID independently. Allow key reads only for missing IDs or structured 501 NotImplemented. Reject denied or timed-out reads, malformed errors, other codes and unsafe fallback with known history or protection. Preserve literal null handling. |
| Probe ownership | Same probe tests | Verify exact removal. Reject missing, duplicate or wrong response ID, changed bytes and missing, swapped or replaced owners even with identical content. No key retry on mismatch. Count zero deletes for key reads including cancellation and later failures. Separate scoped aborts and verified immutable cleanup. |
| Region discovery and transfers | S3 endpoint cases, TestFileOperations/S3 and R2 | Exercise ordinary discovery with blank region on R2, explicit region precedence, nested keys and literal percent escapes. Reject lookalikes, paths, other ports, HTTP and unverified TLS for R2 cleanup. |
| R2 deletion evidence | Real R2 cycle, TestCheckDeletion and TestDeleteFile | With blank provider region independently check the signed `auto` location, complete listings and actual saved keys before deletion. Reconfirm after deletion and cancellation. In shared inspection cases reject paired errors alone, other parameters or codes, denied or ambiguous location, incomplete pages, changed evidence, markers and mandatory scans after restart. |
| Local R2 clearance | TestCheckDeletion and TestDeleteFile in the existing inspection fixture | Without cloud settings cover the exact 400/501 pair, signed `auto` location and full object and upload pages. Require read-only preflight, no lock probes during cleanup, scoped individual deletes, intact neighbors and fresh final empty inventory with renewed confirmation. With multiple keys check location at the start and after the final listing, including on restart. Recheck mode per delete without intervening location requests or full listings. |
| R2 deletion refusal | TestDeleteFile in the same fixture | After one acknowledged delete, return 409 `ObjectLockedByBucketPolicy` for the next key. Require an error and no further deletes for that file. Resume from the saved checkpoint after release, rediscover remaining keys and verify absence. An ambiguous 409 still requires version discovery. |
| Backup cleanup | TestCheckDeletion, TestDeleteFile and TestStorageFileCleanup | Reuse failed inspection and listing cases, including malformed XML and 403. Require failed preflight, no key deletion and pending work across restart until safe discovery. Retain mode changes, mandatory scans and Garage. Reject Neon /gateway for ordinary cleanup and omitted multipart prefixes. |
| Lease and published copies | TestRunPass, TestDeleteLogicalBackup and TestLogicalBackupRetention | Keep lease reassignment, three-storage deletion and replacement refusal. Verify S3 Object Lock cases retain restore access, manual 409 and no queued deletion, and retention skips the backup. |

## Not selected

- Release enforcement and workflow tests belong to 07. A skip without settings leaves live region discovery and compatibility unverified. No engine-specific work, schema, UI or storage-type changes.

## Selection

```tests
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

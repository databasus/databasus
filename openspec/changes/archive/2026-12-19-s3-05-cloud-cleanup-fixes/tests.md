# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Backup deletion | DeleteLogicalBackup, LogicalBackupRetention, CascadePhysicalBackup, CleanPhysicalBackups | A mistaken clearance can remove a protected copy or chain. |
| Policy inspection | CheckDeletion, DeleteFile, StorageFileCleanupProtection | Return structured 404 for both policies on an unlocked version. Require read-only success, both lookups, exact version removal and verified absence without markers. With active retention and no hold, verify preflight reaches retention and refuses deletion. Run the existing restart case with both 400 and 404 for legal hold. Check retention, intact versions and removal after expiry. Keep the vanished-version cases. |
| Ambiguous evidence | DeleteFileRequiresProtectionEvidence, CheckDeletion | Reject conflicting headers, incomplete XML and NoSuchKey at 404 in both operations without mutation. Use S3Bucket.Respond because Before writes NoSuchKey for every 404. |
| Shared retention reads | SaveFileCompliance, SaveFileMultipartProtection, TestConnection, S3Compliance, TestStorageProtection | Add a 404 `NoSuchObjectLockConfiguration` case beside the empty 200 in TestSaveFileCompliance. With a 30-day minimum, require one PUT and ErrObjectLock. Check the single lookup for the exact immutable version in `Respond` because handled requests skip `Before`. |
| Multipart inventory | DeleteFile, CheckDeletion, StorageFileCleanupUploads, StorageFileCleanupListing, S3Gateway, ResumeLegacyDeletion | Adapt the TLS fixture in file_deletion_test.go:161–295. Use empty versioning, a prefixless neighbor-only page and an owned chunk upload on page two. Assert continuation in both operations, zero preflight mutations, exact abort, target removal, final scan and intact neighboring object and upload. Retain the 501 case. |

Reject a missing key or upload ID even on a foreign entry, a broken continuation, conflicting or mismatched scoped listings and omitted prefixes outside verified Neon. Exercise a gateway with successful versioning inspection so rejection reaches the multipart page. Assert zero aborts and deletes.

## Development verification

Repeat through the actual provider using temporary local Go tests and dedicated settings. Isolate fresh random prefixes. Use the versioned AWS bucket with Object Lock enabled and no default retention. Verify that preflight permits deletion of an unlocked version. Delete it and independently confirm that no version or delete marker remains. On Neon, hold a neighboring upload open throughout removal and verify its original part and ID. Record dated results here without secrets. Remove only owned disposable data and verify listings.

On 2026-12-19, the AWS check passed. The provider accepted and removed an unlocked object. Independent version listings confirmed no versions or delete markers remained.

On 2026-12-19, the Neon check passed. Preflight and deletion preserved the neighboring upload ID and its part number, size and ETag. After aborting the test upload, independent listings showed no objects or uploads under the random prefix.

## Not selected

Keep active retention coverage local here. The live AWS COMPLIANCE check belongs to `s3-06-cloud-checks`, which verifies the refusal, version, deadline and bytes without duplicating a one-day protected write.

Leave the live R2 restart case to `s3-06-cloud-checks`. It stops before either fix. Avoid the Neon suite's unrelated stale-prefix sweep.

Ordinary TestSaveFile cases request no retention. TestDeleteFile covers their cleanup path on MinIO. Local cleanup, retention schedules, GFS simulations, gateway region discovery, upload retries and upload error redaction exercise neither changed path. No UI, engine or API changes.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3 -run TestCheckDeletion|TestDeleteFile|TestResumeLegacyDeletion|TestSaveFile(Compliance|MultipartProtection)$|TestTestConnection|TestGatewayTransfers
backend ./internal/modules/storages -run ^TestStorageFileCleanup(Protection|Uploads|Listing|MalformedListing|Retry|Verification|Minio|Destination|Migration|UnstartedManifest)$|TestS3Compliance|TestTestStorageProtection|TestS3Gateway
backend ./internal/modules/storages -run ^TestStorageFileCleanupCompliance$/^retains_protected_versions_across_restart_after_
backend ./internal/modules/backups -run ^TestDeleteLogicalBackup$/^keeps_all_copies_when_an_older_secondary_version_has_active_retention$
backend ./internal/modules/backups -run ^TestLogicalBackupRetention$/^keeps_the_newest_and_a_held_backup_with_
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCascadePhysicalBackup$/^(preserves_the_subtree|preserves_the_full_and_WAL|keeps_shared_WAL_restorable|deletes_only_part_of_the_WAL|sheds_dependent_rows)
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCleanPhysicalBackups$/^sweeps_only_eligible_orphan_WAL
```

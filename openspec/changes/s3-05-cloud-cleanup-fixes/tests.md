# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Backup deletion | DeleteLogicalBackup, LogicalBackupRetention, CascadePhysicalBackup, CleanPhysicalBackups | A mistaken clearance can remove a protected copy or chain. |
| Policy inspection | CheckDeletion, DeleteFile, StorageFileCleanupProtection | Return structured 404 for both policies on an unlocked version. Require read-only success, both lookups, exact version removal and verified absence without markers. With hold unset and retention active, assert both refusals, retention lookup, intact versions, then successful cleanup after expiry. Reuse 400 and vanished-version restart cases. |
| Ambiguous evidence | DeleteFileRequiresProtectionEvidence, CheckDeletion | Reject conflicting headers, incomplete XML and NoSuchKey at 404 in both operations without mutation. Use S3Bucket.Respond because Before writes NoSuchKey for every 404. |
| Shared retention reads | SaveFile, TestConnection, S3Compliance, TestStorageProtection | Extend TestSaveFileCompliance alongside the empty 200 response. Request 30 days, return an immutable version from the PUT and answer its retention lookup with HTTP 404 `NoSuchObjectLockConfiguration` via S3Bucket.Respond. Assert one PUT, one lookup for that exact version and SaveFile failure with ErrObjectLock. Keep the existing probe checks. |
| Multipart inventory | DeleteFile, CheckDeletion, StorageFileCleanup, S3Gateway, ResumeLegacyDeletion | Adapt the TLS fixture in file_deletion_test.go:161–295. Use empty versioning, a prefixless neighbor-only page and an owned chunk upload on page two. Assert continuation in both operations, zero preflight mutations, exact abort, target removal, final scan and intact neighboring object and upload. Retain the 501 case. |

Reject a missing key or upload ID even on a foreign entry, a broken continuation, conflicting or mismatched scoped listings and omitted prefixes outside verified Neon. Exercise a gateway with successful versioning inspection so rejection reaches the multipart page. Assert zero aborts and deletes.

## Development verification

Repeat through the actual provider using temporary local Go tests and dedicated settings. Isolate fresh random prefixes. Use the versioned AWS bucket with Object Lock enabled and no default retention. Verify that preflight permits deletion of an unlocked version. Delete it and independently confirm that no version or delete marker remains. On Neon, hold a neighboring upload open throughout removal and verify its original part and ID. Record dated results here without secrets. Remove only owned disposable data and verify listings.

## Not selected

Keep active retention coverage local here. The live AWS COMPLIANCE check belongs to `s3-06-cloud-checks`, which verifies the refusal, version, deadline and bytes without duplicating a one-day protected write.

The live R2 restart case stops before either changed path and remains in `s3-06-cloud-checks`. Local retention schedules and GFS simulations never inspect S3. No UI, engine or API changes. Existing HTTP fixtures control exact responses. Avoid the current Neon suite's unrelated stale-prefix sweep.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3 -run TestCheckDeletion|TestDeleteFile|TestResumeLegacyDeletion|TestSaveFile|TestTestConnection|TestGateway
backend ./internal/modules/storages -run ^TestStorageFileCleanup(Protection|Uploads|Listing|MalformedListing|Retry|Verification|Minio|Destination|Migration|UnstartedManifest)?$|TestS3Compliance|TestTestStorageProtection|TestS3Gateway
backend ./internal/modules/storages -run ^TestStorageFileCleanupCompliance$/^retains_protected_versions_across_restart_after_
backend ./internal/modules/backups -run ^TestDeleteLogicalBackup$/^keeps_all_copies_when_an_older_secondary_version_has_active_retention$
backend ./internal/modules/backups -run ^TestLogicalBackupRetention$/^keeps_the_newest_and_a_held_backup_with_
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCascadePhysicalBackup$/^(preserves_the_subtree|preserves_the_full_and_WAL|keeps_shared_WAL_restorable|deletes_only_part_of_the_WAL|sheds_dependent_rows)
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCleanPhysicalBackups$/^sweeps_only_eligible_orphan_WAL
```

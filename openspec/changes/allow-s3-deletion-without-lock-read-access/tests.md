# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Catalog preflight | Existing logical deletion and retention scenarios, access, restore, physical chains and WAL | Ordinary backups with restricted reads leave the catalog and queue cleanup. A known lock on any copy preserves restore access and gives 409 on manual deletion. |
| S3 policy reads | CheckDeletion, DeleteFile, connection and protected uploads | On a generic endpoint, allow structured 403/501 for ordinary writes only. Check both policies and later versions. Block known protection, unreadable requested protection after a settings change and malformed evidence. Keep existing inventory and outage checks. |
| Cleanup | Existing storage jobs and file claims | Verify that cleanup honors original lock requests, deadlines and destination checks. Existing retry tests cover failed deletes. |
| Instance archives | TestApplyInstanceBackupRetention | With a newer replacement, only a permitted denial allows expiry despite unreadable protection. Confirm queueing and loss of the download action. Keep it for confirmed holds or unresolved failures. |
| Independent gateway | ObjectStorage gateway tests | Before discarding bodies, require raw 403 and XML AccessDenied for each matching lookup. Reject empty, malformed, contradictory or different errors even if the SDK reports AccessDenied. Keep diagnostics secret-free. For a failed COMPLIANCE run with denied policy reads, require teardown to report uncertainty and send zero deletes for the protected version. |
| Cloud cycle | ObjectStorage tests | Require live B2_RESTRICTED success with three independently confirmed denials, readback, both preflights, cancellation and empty inventory. Reject shared keys or buckets and partial settings. Preserve the existing B2 ordinary and protected cycles. |
| CI and configuration | Scripts suite | Check fourteen required results on both architectures, group isolation and commented settings. |

## Not selected

Retry scheduling and recovery are unchanged, so no additional retry scenario is needed. Engines, backup creation, HTTP contracts and screens are unaffected. A skipped restricted cycle provides no evidence for #988.

## Selection

```tests
backend ./internal/modules/backups -run Test(DeleteLogicalBackup|LogicalBackupRetention|LogicalBackupAccess|StartRestore)
backend ./internal/modules/backups/physicalapitests/catalog -run Test(CascadePhysicalBackup|CleanPhysicalBackups|PhysicalBackupAccess|PhysicalWalRetentionAcrossStorages)
backend ./internal/modules/storages/internal/providers/s3 -run Test(CheckDeletion|DeleteFile|ResumeLegacyDeletion|TestConnection|SaveFile)
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages -run Test(StorageFileCleanup|S3Compliance|S3SettingsRevisions|S3Publication|TestStorageProtection)
backend ./internal/modules/storages/internal/files -run Test(RunPass|ClaimDue)
backend ./internal/modules/instancebackups -run Test(ApplyInstanceBackupRetention|DeleteStorageWithInstanceBackupCopies)
suite scripts
```

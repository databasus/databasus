# Test plan

## Impact

| Changed | Tests | Why |
|---|---|---|
| S3 file checks | S3 provider, file transaction and storage cleanup | Discovery must see hidden versions and reject uncertain protection or a versioning change, even after an empty ordinary listing. An unchecked new copy must roll back earlier requests. |
| Manual conflict | Clock cancellation, existing base backup and recovery clocks, API errors, dictionaries and backup lists | Both delete actions use one translated problem. Access precedes inspection, and one deadline covers all files. |
| Logical removal | Delete, retention, copying and restore | A blocked copy preserves restore access. Active restores take precedence. A replacement bucket cannot authorize deletion. Database deletion queues every file regardless of protection. Releasing it allows a later attempt. |
| Physical removal | Catalog, retention and running backup cancellation | A protected descendant blocks its incremental parent. An existing or newly published protected copy must stop even an earlier WAL batch. Shared files and independent candidates stay independent. |
| Databasus archives | Retention and download | An extended retention period or failed inspection preserves the download action even with a newer replacement. Storage deletion and retention must finish without deadlock. |

## Exclusions

Engine commands, WAL ownership, upload, cleanup scheduling, migrations and administrative removal are unchanged. The catalog tests cover selection independently of the source engine version. Use MinIO for real locks and release holds explicitly. For the shared deadline, control elapsed time and hold the final provider response at a proxy. Check the production duration separately if the test uses a shorter deadline.

## Selection

```tests
backend ./internal/lib/clock
backend ./internal/engines/postgresql/physical -run Test(StreamBaseBackup|BaseBackupTiming)
backend ./internal/modules/instancebackups/internal/recovery -run TestUploadPreparation
backend ./internal/lib/apierror
backend ./internal/modules/storages/internal/files -run Test(RequestFileDeletions|RunPass)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run Test(StorageFileCleanup|S3|RequestFileDeletions)
backend ./internal/modules/backups -run Test(DeleteDatabaseWithLogicalBackups|DeleteLogicalBackup|LogicalBackupAccess|LogicalBackupRetention|LogicalBackupCopy|StartRestore|WorkWhileRestoreRuns|BackupCleanup|RemoveBackupVerifications)
backend ./internal/modules/backups/internal/physical/retention
backend ./internal/modules/backups/physicalapitests/catalog
backend ./internal/modules/backups/physicalapitests/backuping -run Test(CancelRunningPhysicalBackup|PhysicalBackupRunOverlap)
backend ./internal/modules/instancebackups -run Test(ApplyInstanceBackupRetention|DownloadInstanceBackup|DeleteStorageWithInstanceBackupCopies)
frontend src/shared/i18n
frontend src/pages/databases/logical-backups
frontend src/pages/databases/physical-backups
```

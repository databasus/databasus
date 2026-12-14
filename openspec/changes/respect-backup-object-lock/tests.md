# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Deadlines and restart | Migrations, upgrade, file store, S3 and storage API | The worker must discover inherited protection on unfinished uploads, preserve verified deadlines and retry flags across restart, and honor repeated requests and explicit abandonment. |
| Logical deletion and lists | Logical API, policy and cleanup tests | Unchecked uploads need no inspection on listing or restart. Manual and policy removal must discover bucket locks and distinguish failed checks from unchecked copies. Stored holds trigger no independent checks. Retry and renewed policy selection must detect release. Time, count, GFS, racing restores and copies share this catalog. |
| Restore after refusal | TestStartRestore | Restore a readable logical backup after a refused deletion and check the restored records. |
| Physical removal | Physical catalog, retention, backup, WAL and restore tests | Recovery probes and retry wakeups must skip both pending and previously failing marked copies without blocking eligible deliveries. Pending copies planned between batches, the first committed batch, shared WAL, active restore streams, outstanding tokens, timeline ownership and concurrent publication affect restore coverage. |
| Shared WAL and timeline history | PostgreSQL 17 and 19 target-time and promotion restore tests | Deleting a newer full must preserve the predecessor's ability to replay real records through the target on either timeline. |
| Database removal and reassignment | Databases, configuration, storage switch and workspace tests | A destination can be offline when cleanup is queued. Destination deletion must preserve conflict precedence even while cleanup is pending. API and confirmation tests cover cascading losses, retained completed backups and warnings when only WAL or timeline history copies are removed. |
| Instance archive expiry | Instance delivery, recovery, download and retention | Each destination keeps its own protected and latest copies. A restart during upload must preserve unfinished cleanup. |
| Conflict contract and UI | API, dictionaries, logical and physical screens, database and configuration tests | Pending rows on later pages must refresh. Failed checks and recorded holds must allow confirmed deletion retries. Authorization, dates, stale dialogs, transfer warnings and unaffected copies must stay consistent. |
| Probe cleanup | S3 connection tests | The upload change verifies replaceable probe ownership. The cleanup rules must preserve the same conditional removal and refusal behavior. |
| Stored-file architecture | Queue and catalog tests | They exercise the deferred removal invariant documented with the implementation. |
| Unpublished file cleanup | Files, SQLite and PostgreSQL pipeline tests | Cancellation, reader failure and RLS refusal invoke the worker on real files. |

## Not selected

- PostgreSQL 12 and 19 cover the same RLS cleanup path as intermediate versions. The Files and SQLite fixtures cover their host-specific paths. Other engine commands do not change and their pipelines do not exercise this worker directly. PostgreSQL 17 and 19 exercise physical recovery on the oldest and newest supported physical versions. Intermediate versions share the same WAL ownership logic. No verification agent, deployment or browser harness changes.
- No managed account is needed for lock-specific tests. Use MinIO for real version and protection responses, the application clock for policy deadlines and controlled provider responses for races and outages. Advancing the application clock alone cannot expire a real compliance lock.

## Selection

```tests
backend ./migrations
suite upgrade
backend ./internal/modules/storages/internal/files
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run Test(StorageFileCleanup|AbandonStorageCleanup|DeleteStorage|S3|TestStorage)
backend ./internal/modules/backups -run Test(WorkWhileRestoreRuns|RemoveBackupVerifications|LogicalBackup|DeleteLogicalBackup|DeleteDatabase|MoveLogicalBackup|MovePhysicalBackup|BackupCleanup|CleanupSummary|StartRestore|Restore|ListLogicalBackup|BackupConfig|SaveBackupConfig|ReadBackupConfig|TransferDatabase|CurrentStorageCleanup|StorageCleanupLifecycle|ChangeLogicalBackupStorageList|StorageRemovalImpact|PhysicalStorageRemovalImpact|ReassignLogicalBackupStorage|RollbackStorageSwitch|RollbackReassignedLogicalStorage)
backend ./internal/modules/backups/internal/logical
backend ./internal/modules/backups/internal/physical/retention
backend ./internal/modules/backups/physicalapitests/catalog
backend ./internal/modules/backups/physicalapitests/backuping -run Test(PhysicalBackupRunOverlap|CancelRunningPhysicalBackup|ReassignPhysicalStorage|RollbackRunningPhysicalStorageSwitch|RemovePhysicalBackupStorage|StaleStoragePublication)
backend ./internal/modules/backups/physicalapitests/walstreaming -run Test(DeleteStreamingPhysicalDatabase|PhysicalWalPrimaryStorageChange|PhysicalBackupStorageOutages|PhysicalWalSecondaryStorage)
backend ./internal/modules/backups/physicalapitests/restoring -run Test(PhysicalRestoreFromSecondaryCopy|RemovePhysicalBackupStorage|PhysicalRestoreTokenContract)
backend ./internal/modules/databases -run Test(DeleteDatabase|TransferDatabase)
backend ./internal/modules/instancebackups -run Test(DeleteDestinationStorage|RestartDuringInstanceBackup|ApplyInstanceBackupRetention|DownloadInstanceBackup|DeliverInstanceBackup|DeleteStorageWithInstanceBackupCopies|RecoveredInstallation)
backend ./internal/modules/workspaces -run TestDeleteWorkspace
backend ./internal/modules/backups/e2e/files -run '^TestBackupFiles$'
backend ./internal/modules/backups/e2e/sqlite -run '^TestSqliteBackupInterruption$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|19)$/^fails_and_cleans_up_only_the_failed_attempt_after_rls'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run '^Test(RestorePhysicalBackupToTargetTime|PhysicalFullHistoryAfterPromotion)$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run '^Test(RestorePhysicalBackupToTargetTime|PhysicalFullHistoryAfterPromotion)$'
frontend src/shared/api
frontend src/shared/i18n
frontend src/entities/backup-configs
frontend src/pages/databases/backup-config
frontend src/pages/databases/logical-backups
frontend src/pages/databases/physical-backups
frontend src/pages/databases/settings/ui/DatabaseTransferDialogComponent.test.tsx
frontend src/pages/databases/settings/ui/DatabaseConfigComponent.test.tsx
frontend src/pages/databases/ui/DatabasesComponent.test.tsx
```

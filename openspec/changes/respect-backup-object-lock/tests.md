# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Deadlines and restart | Migrations, upgrade, file store, S3 and storage API | Repeated requests, late holds, incomplete writes and explicit abandonment affect durable cleanup. |
| Logical deletion and lists | Logical API, policy and cleanup tests | Time, count, GFS, racing restores, verification records and copies use the same catalog. |
| Physical removal | Physical catalog, retention, backup, WAL and restore tests | Recovery probes and retry wakeups must skip both pending and previously failing marked copies without blocking eligible deliveries. Pending copies planned between batches, the first committed batch, shared WAL, active restore streams, outstanding tokens, timeline ownership and concurrent publication affect restore coverage. |
| Database removal and reassignment | Databases, configuration, storage switch and workspace tests | The old destination can be offline when cleanup is queued. |
| Instance archive expiry | Instance delivery, recovery, download and retention | Each destination keeps its own protected and latest copies. A restart during upload must preserve unfinished cleanup. |
| Conflict contract and UI | API, dictionaries, logical and physical screens, database and configuration tests | Authorization, dates, stale dialogs, transfer warnings and unaffected copies must stay consistent. |
| Stored-file architecture | Queue and catalog tests | They exercise the deferred removal invariant documented with the implementation. |
| Unpublished file cleanup | Files, SQLite and PostgreSQL pipeline tests | Cancellation, reader failure and RLS refusal invoke the worker on real files. |

## Not selected

- PostgreSQL 12 and 19 cover the same RLS cleanup path as intermediate versions. The Files and SQLite fixtures cover their host-specific paths. Other engine commands do not change and their pipelines do not exercise this worker directly. The new physical decision runs in catalog tests independently of the source server. No verification agent, deployment or browser harness changes.
- No managed account is needed for lock-specific tests. Use MinIO for real version and protection responses, the application clock for policy deadlines and controlled provider responses for races and outages. Advancing the application clock alone cannot expire a real compliance lock.

## Selection

```tests
backend ./migrations
suite upgrade
backend ./internal/modules/storages/internal/files
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run Test(StorageFileCleanup|AbandonStorageCleanup|DeleteStorage|S3)
backend ./internal/modules/backups -run Test(WorkWhileRestoreRuns|RemoveBackupVerifications|LogicalBackup|DeleteLogicalBackup|DeleteDatabase|MoveLogicalBackup|MovePhysicalBackup|BackupCleanup|CleanupSummary|Restore|ListLogicalBackup|BackupConfig|SaveBackupConfig|ReadBackupConfig|TransferDatabase|CurrentStorageCleanup|StorageCleanupLifecycle|ChangeLogicalBackupStorageList|StorageRemovalImpact|PhysicalStorageRemovalImpact|ReassignLogicalBackupStorage|RollbackStorageSwitch|RollbackReassignedLogicalStorage)
backend ./internal/modules/backups/internal/logical
backend ./internal/modules/backups/internal/physical/retention
backend ./internal/modules/backups/physicalapitests/catalog
backend ./internal/modules/backups/physicalapitests/backuping -run Test(PhysicalBackupRunOverlap|CancelRunningPhysicalBackup|ReassignPhysicalStorage|RollbackRunningPhysicalStorageSwitch|RemovePhysicalBackupStorage|StaleStoragePublication)
backend ./internal/modules/backups/physicalapitests/walstreaming -run Test(DeleteStreamingPhysicalDatabase|PhysicalWalPrimaryStorageChange)
backend ./internal/modules/backups/physicalapitests/restoring -run Test(PhysicalRestoreFromSecondaryCopy|RemovePhysicalBackupStorage|PhysicalRestoreTokenContract)
backend ./internal/modules/databases -run Test(DeleteDatabase|TransferDatabase)
backend ./internal/modules/instancebackups -run Test(RestartDuringInstanceBackup|ApplyInstanceBackupRetention|DownloadInstanceBackup|DeliverInstanceBackup|DeleteStorageWithInstanceBackupCopies|RecoveredInstallation)
backend ./internal/modules/workspaces -run TestDeleteWorkspace
backend ./internal/modules/backups/e2e/files -run '^TestBackupFiles$'
backend ./internal/modules/backups/e2e/sqlite -run '^TestSqliteBackupInterruption$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|19)$/^fails_and_cleans_up_only_the_failed_attempt_after_rls'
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

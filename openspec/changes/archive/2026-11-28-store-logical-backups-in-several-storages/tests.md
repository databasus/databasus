# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Migration `backups_config_storages`, `backups_logical_copies`, dropped columns | the whole `backend/migrations` package; the upgrade test | the migration moves the data of these tables; older migration tests write the dropped columns and are limited to the schema before it, and a rollback through it refuses; the upgrade test runs it on data of the previous release |
| Read pipeline and logical unit tests | `backend/internal/modules/backups/internal/pipeline`, `.../internal/logical` | restore and download open the first available copy, the schedule reads the storage list |
| The `openapi.yaml` contract and the generated client | every test that saves a config or reads a backup's `storageId`: the modules `backups`, `databases`, `storages`, `workspaces`, `instancebackups`, `apptest`, `physicalapitests`, e2e of the logical engines | `BackupConfigInput.storageId` and `LogicalBackup.storageId` are removed, and the test client checks responses against the contract |
| Config model and repository, filter by storage, database copy | `TestSaveBackupConfig`, `TestReadBackupConfig`, `TestListBackupConfigs`, `TestCopyDatabaseBackupConfig`, `TestCopyDatabase` | a list replaces a single field |
| Physical: limit to one storage, publication fence by the primary storage | `TestSavePhysicalBackupConfig`, `TestMovePhysicalBackupConfigToAnotherStorage`, the `physicalapitests` packages, `TestPhysicalBackupLoops` and `TestPhysicalStartupWork` in `apptest` | the physical path reads the storage from the new list at start, publication, WAL and history |
| Database and storage transfer, storage and workspace deletion | `TestTransferDatabase*`, `TestSaveBackupConfigRacing*`, `TestDeleteStorage*`, `TestTransferStorage*`, `TestDeleteWorkspace` | the `in_use` checks on deletion and transfer go by selection rows and by copies in any status |
| Physical tests that build `BackupConfigInput` themselves | `physicalapitests/walstreaming`, `physicalapitests/streamstatistics` | `BackupConfigInput.storageId` is replaced by the `storages` list |
| Dev seed | `backend/cmd/seed_dev` | the seed sends `storageId` in the config, and its tests read `StorageId` |
| Start, publication and cancellation of a logical backup, the copy worker | `TestStartLogicalBackup`, `TestCancelLogicalBackup`, the new `TestLogicalBackupCopy`, `TestLogicalBackupScheduler` | a backup writes through the primary copy, and publication creates copies |
| Write and read pipeline | e2e PostgreSQL, MySQL, MariaDB, MongoDB | the storage and file name come from the copy, and reading goes through the copies in turn |
| Changing a logical config's list, the summary, the removal estimate | `TestMoveLogicalBackupConfigToAnotherStorage`, `TestReassignLogicalBackupStorage`, `TestRefuseLogicalStorageSwitchDuringWork`, `TestRollbackReassignedLogicalStorage`, `TestStorageCleanupLifecycle`, `TestCurrentStorageCleanup`, `TestBackupCleanupSummary`, `TestCleanupSummaryStorageAccess`, `TestBackupConfigAccess` | a storage switch becomes a difference between lists |
| Restore, download, verification | `TestStartRestore`, `TestDownloadLogicalBackup*`, `TestCreateDownloadToken`, the verification start tests in `verification` | the file is opened by trying the copies in turn |
| Retention, backup and database deletion | `TestLogicalBackupRetention`, `TestDeleteLogicalBackup`, `TestDeleteDatabaseWithLogicalBackups`, `TestDeleteDatabaseBackupConfig` | all copies are deleted |
| Usage | `TestLogicalBackupUsage`, `TestGetStorageBackupUsage`, `TestStorageBackupUsageRacingTransfer` | totals are counted by copies |
| Startup after a crash and Databasus recovery | `TestRecoveredInstallation`, `TestDeliverInstanceBackup`, `TestRestartDuringInstanceBackup`, e2e `instancebackups` with logical backups | the normalization SQL and the snapshot include the new tables |
| Deleting a storage or workspace that is a Databasus backup destination | `TestDeleteDestinationStorage`, `TestDeleteWorkspaceWithDestination` | the tests insert backups through `InsertLogicalBackupRow` and read `backups_logical_copies` and `backups_config_storages` |
| Frontend: list picker, removal confirmation, summary, copy marks, transfer, wizard | the tests of `backup-config/ui`, `logical-backups/ui`, `settings/ui`, `create-wizard/ui`, `entities/backup-configs` | the types and components of these screens change |
| Frontend: database card and list, restore, storage transfer, URL navigation | `src/pages/databases/ui`, `src/pages/databases/restores`, `src/pages/storages/ui/StorageTransferDialogComponent.test.tsx`, `src/app/ui/UrlNavigation.test.tsx` | the card shows the primary storage and the number of the others; the fixtures of these tests build a config with a `storages` list and a backup with `copies` |
| Frontend: the storage page shows why a storage cannot be deleted under the delete button | `src/pages/storages/ui/StorageComponent.test.tsx` | the blocked deletion message moves under the button and gets new copy |
| Frontend: physical backups screen | `src/pages/databases/physical-backups` | the screen and its test fixtures read the storage from the config's `storages` list |
| Strings in every dictionary in `frontend/src/shared/i18n/locales/` | `src/shared/i18n/dictionaries.test.ts` | the test compares the keys and placeholders of all dictionaries |
| Browser UI: the fixtures `frontend/browser/databaseFixtures.ts` and the scenarios `frontend/browser/scenarios/*.spec.ts` | `suite browser-ui` | the scenarios are rewritten for `storages` and `copies`; the visual context scenario checks the sync summary of several storages on a narrow screen and in both themes |

## Not selected

- The other engine versions in e2e: the copy and read path does not depend on the engine version, so the oldest and newest version of each engine are selected.
- The TLS, SSH and TimescaleDB e2e variants: they check the database connection and the dump format, which the change does not touch; their storage path is the same as in the selected tests.
- The `physicalapitests/restoring` package and the `postgresqlphysical` e2e: their tests do not build `BackupConfigInput` themselves and save the config only through the `physicaltest/team.go` helper, which the selected `catalog`, `backuping` and `walstreaming` exercise; the physical restore paths do not change.
- The modules `notifiers`, `healthcheck`, `telemetry`, `users`: they do not read the backup config or storage.
- Storage providers (`storages/internal/providers/...`): their writing, reading and deletion do not change, and a copy uses the same operations.

## Selection

```tests
backend ./migrations
suite upgrade
suite browser-ui
backend ./internal/modules/backups -run 'BackupConfig|LogicalBackup|Storage|Cleanup|Transfer|Restore|Download|Usage|Delete|Cancel'
backend ./internal/modules/databases -run 'TestCopyDatabase|TestDeleteDatabase|TestCreateDatabase|TestUpdateDatabase'
backend ./internal/modules/storages -run 'TestDeleteStorage|TestTransferStorage|TestAbandonStorageCleanup'
backend ./internal/modules/workspaces -run 'TestDeleteWorkspace'
backend ./internal/modules/instancebackups -run 'TestRecoveredInstallation|TestDeliverInstanceBackup|TestRestartDuringInstanceBackup|TestDeleteDestinationStorage|TestDeleteWorkspaceWithDestination'
backend ./internal/modules/instancebackups/e2e -run 'TestRecoveryCycle'
backend ./internal/modules/verification -run 'TestStartVerification'
backend ./internal/app/apptest -run 'TestNew|TestPhysicalBackupLoops|TestPhysicalStartupWork'
backend ./internal/modules/backups/internal/pipeline
backend ./internal/modules/backups/internal/logical
backend ./internal/modules/backups/physicalapitests/catalog/...
backend ./internal/modules/backups/physicalapitests/backuping/...
backend ./internal/modules/backups/physicalapitests/walstreaming/...
backend ./internal/modules/backups/physicalapitests/streamstatistics/...
backend ./cmd/seed_dev
backend ./internal/modules/backups/e2e/postgresql -run 'TestBackupAndRestorePostgresql/PostgreSQL_(12|19)$|TestRestoreFromStorageCopy|TestBackupPostgresqlToFailingStorage|TestTimescaleRestoreShutdown|TestTimescaleRestoreForcedShutdown'
backend ./internal/modules/backups/e2e/mysql -run 'TestBackupAndRestoreMysql/MySQL_(5.7|26)$|TestBackupMysqlToFailingStorage'
backend ./internal/modules/backups/e2e/mariadb -run 'TestBackupAndRestoreMariadb/MariaDB_(5.5|13.0)$|TestBackupMariadbToFailingStorage'
backend ./internal/modules/backups/e2e/mongodb -run 'TestBackupAndRestoreMongodb/MongoDB_(4.2|9.0)$|TestBackupMongodbToFailingStorage'
frontend src/pages/databases/backup-config
frontend src/pages/databases/logical-backups
frontend src/pages/databases/settings
frontend src/pages/databases/create-wizard
frontend src/entities/backup-configs
frontend src/pages/databases/ui
frontend src/pages/databases/physical-backups
frontend src/pages/databases/restores
frontend src/pages/storages/ui/StorageTransferDialogComponent.test.tsx
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/app/ui/UrlNavigation.test.tsx
frontend src/shared/i18n/dictionaries.test.ts
```

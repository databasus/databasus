# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Migration: copy tables, `committed_at`, dropped catalog columns, foreign keys and indexes, `history_generation` | the whole `backend/migrations` package; the upgrade test | the migration moves the physical catalog data. Older migration tests check indexes on the dropped columns (`foreign_key_indexes_migration_test.go`, `merge_physical_backups_migration_test.go`) or write `storage_id` after all migrations (`storage_references_migration_test.go`, `wal_source_identity_migration_test.go`, `databases_migration_test.go`). The upgrade test runs the migration on data of the previous release |
| `physical/catalog`, `chains`, `retention`, `timelines`, `restorestream`, `backuping`, `walstreaming`, `streamhealth` and the new package `copying` | unit tests in `backend/internal/modules/backups/internal/physical`; `restorestream` and `copying` have none, and `physicalapitests` covers them | catalog models lose their location, the line and the restore set lose their storage filters, publication creates copies, a restore reads copies, and the fence and the queue handling change |
| Physical test helpers in `internal/app/apptest` and `apptest/physicaltest` | `TestNew`, `TestPhysicalBackupLoops`, `TestPhysicalStartupWork` and `TestPhysicalCatalogSeeds` (`physical_catalog_test.go`, which covers `InsertPhysicalFullBackup` and the other seed helpers) in `apptest`; every physical test package that uses the `physical_*` fixtures or `requirePublishedTimelineHistory` | the helpers currently insert and read `storage_id` |
| Publication, the fence, the history generation, the primary storage change, the parent's `.manifest` | `physicalapitests/backuping` | publication creates copies, the fence checks the list row, reordering cancels nothing, and an INCR reads its parent's `.manifest` from a copy |
| WAL and history uploads, the local queue on a primary storage change, history republication | `physicalapitests/walstreaming` | a rejected commit keeps the local file, the queue survives reordering, a secondary storage must not affect backpressure, and a lost history is published again |
| List, WAL ranges, cascade, retention, usage, storage removal, the copy worker | `physicalapitests/catalog` | copy statuses in rows, range collapsing, deletion with all copies, usage by copies, the removal plan, copying |
| Restore set, the restore set stream registry and the physical restore writer | `physicalapitests/restoring` | availability without the storage of the FULL, moving to the next copy and the stream start transaction |
| The shared opener `OpenFirstStoredFile` in `storages/internal/files` and its logical calls | `TestOpenFirstStoredFile`; the `backups/internal/pipeline` package; `TestLogicalBackupCopy*`, including reading a logical copy | the logical restore pipeline and the logical copy worker drop their own loops that move to the next copy in favor of the shared opener |
| PITR coverage and per-storage restorability | `physicalapitests/streamstatistics` | the reachability calculation gains a copy scope, and the statistics gain new fields |
| Config save, database move, database deletion, usage, the sync summary and the removal impact estimate at module level | `backend/internal/modules/backups` | the list for physical configs, copy deletion, the shared removal impact and sync summary services, the shared usage query, the shared move check |
| `listDatabaseIDsUsingStorage` and the new `RESTRICT` foreign keys | `TestDeleteStorage`, `TestTransferStorage` in `storages`; `TestDeleteWorkspace` in `workspaces` | a storage move counts physical copies; storage and workspace deletion get `in_use` from the copy tables |
| Instance recovery | `TestRecoveredInstallation` in `instancebackups`; `TestRecoveryCycle` in `instancebackups/e2e` | recovery repairs physical copies and WAL claims, and the recovery cycle builds and restores a physical chain (`physical_chain_test.go`, `source_installation_test.go`) |
| The full physical backup and PITR cycle | e2e `postgresqlphysical/pg17`, `pg19` | writing, copying and restoring from a secondary storage on a real PostgreSQL |
| The timeline line through promotion | e2e `postgresqlphysical/patroni` and `postgresqlphysical/cnpg` | the line no longer requires history in the storage of the FULL, history publication follows the new fence, and `requirePublishedTimelineHistory`, which both suites use to check the changed failover requirements, reads copies |
| Patroni, k3s and CloudNativePG fixture limits in `internal/lib/testcontainers`, the slow package timeout in `scripts/test.sh`, the upgrade test timeout in `mise-tasks/backend/test-upgrade`, the `pg_ctl` start limit and the replacement cancel wait of the browser end-to-end scenarios, the health answer in the `TestRecoveryCycle` wait | e2e `postgresqlphysical/patroni` and `postgresqlphysical/cnpg`, their fixture self-tests included; `scripts/test_sh_test.py` through `suite scripts`; `suite upgrade`; `suite e2e-browser` and, for `e2e/browser/recovery_environment.py`, `suite e2e-unit`; `TestRecoveryCycle` | each cleanup step and start-up wait gets a longer limit, the CloudNativePG status read retries a slow API server, the slow packages get 60 minutes and the upgrade test 30 beside a full plan run, a recovered cluster gets 240 seconds to start, and an unhealthy answer shows its failed checks |
| Frontend: the list and removal confirmation in the config, copy dots, the sync summary, Monitoring | `src/pages/databases/backup-config`, `src/entities/backup-configs`, `src/pages/databases/model`, `src/pages/databases/ui`, `src/pages/databases/physical-backups`, `src/pages/databases/logical-backups`, `src/pages/databases/settings`, `src/pages/databases/wal-monitoring` | new API fields, the physical scenario moves to the logical confirmation, copy dots move to the page root (`model` and `ui`) and accept a shared element, and the Storage section shows the physical summary; `DatabaseConfigComponent.test.tsx` mocks the physical list rows |
| Strings in every dictionary of `frontend/src/shared/i18n/locales/` | `src/shared/i18n/dictionaries.test.ts` | the test compares the keys and placeholders of all dictionaries |
| Browser UI: `frontend/browser/databaseFixtures.ts` and physical scenarios | `suite browser-ui` | the fixtures mock `/physical-backups` and the statistics, and the scenarios check the dots and the Monitoring values |
| The local storage warning in `src/features/edit-storage` (`EditLocalStorageComponent.tsx`) and `frontend/browser/scenarios/storageResources.spec.ts` | `suite browser-ui`; `src/shared/i18n/dictionaries.test.ts` | the warning moves to the `sameMachineWarning` key in every dictionary, and the scenario reads the new text |
| Backup list presentation: physical status as icon and text, localized dates in both backup lists and a wider physical table | `src/pages/databases/physical-backups`, `src/pages/databases/logical-backups`; `suite browser-ui` | the status badge and its styles are replaced by a label, and the physical scenarios check the badges, the error button focus and the row layout |
| Physical screens in a real browser | `suite e2e-browser` | the `physical_backup_chain` and `physical_restore` scenarios go through these screens |
| The new package `backups/internal/storagewriteincidents`, the table `backups_storage_write_incidents` with a cascade from `backups_config_storages`, and the job `backups_storage_write_incidents` | `TestStorageWriteIncidents` in `backend/internal/modules/backups`, `TestPhysicalStorageWriteIncidents` in `physicalapitests/walstreaming`, `TestDeleteStorage` in `storages`, the package's unit tests | the copy workers of both methods and the WAL and history uploads record write failures and successes, the job sends notifications by threshold, and deleting a list row, a database or a storage goes through the cascade |
| The logical copy worker and the texts of logical and physical backup notifications | the `backups/internal/logical` package, `TestLogicalBackupCopy*`, `TestPhysicalBackupNotifications`, `TestClassifyBackupNotification` | the worker records failures and successes, and the failed-backup notification names the storage |
| Redaction of the AWS Signature Version 4 header in `internal/lib/logging` | the `internal/lib/logging` package | `RedactError` strips `Credential=` and `Signature=`, and storage failure notifications rely on it |
| The S3 proxy that cuts reads, `StartRefusingS3` and the `WithStorageWriteIncidentTimings` option in `internal/app/apptest` | `TestTruncatingS3` in `apptest`; the storage outage and incident tests that use them | the proxy cuts off the source in the middle of a transfer, and the option shortens the incident threshold where `App.Clock` does not control time |
| Behavior during storage outages | `TestLogicalBackupStorageOutages` in `backend/internal/modules/backups`, `TestPhysicalBackupStorageOutages` in `physicalapitests/walstreaming`, `TestPhysicalBackupCopies` in `physicalapitests/catalog` | reordering and removing an unavailable primary storage, a storage coming back, both failing, and the copy source failing in the middle of a transfer |

## Not selected

- `backend/internal/modules/backups/e2e/postgresqlphysical/pg18`: the code path does not depend on the PostgreSQL version between 17 and 19, so the oldest and the newest supported versions are selected.
- e2e tests of logical engines (`e2e/postgresql`, `e2e/mysql`, `e2e/mariadb`, `e2e/mongodb`): the logical write path does not change, and the copy and read paths change only in how the first stored copy is opened. The selected `pipeline` package, `TestLogicalBackupCopy*` and `TestOpenFirstStoredFile` cover this opener, and the engines take no part in it. The shared services the change touches (usage, the removal impact estimate, the sync summary, the move check) are covered by the selected module tests together with their logical cases.
- `backend/cmd/seed_dev` and `backend/e2e/upgrade` beyond `suite upgrade`: both talk to the server only through the API, and its request shape does not change.
- Storage providers (`storages/internal/providers/...`) and the rest of the file store: writing, reading and deleting do not change, and a copy uses the same operations. Only the new opener in `storages/internal/files` is selected.
- The verification agent and `verification`: they check only logical backups.
- `notifiers`, `healthcheck`, `telemetry`, `users`: they read neither the physical catalog nor copies.

## Selection

```tests
backend ./migrations
suite upgrade
backend ./internal/app/apptest -run 'TestNew|TestPhysicalBackupLoops|TestPhysicalStartupWork|TestTruncatingS3|TestPhysicalCatalogSeeds'
backend ./internal/modules/backups/internal/physical/catalog/...
backend ./internal/modules/backups/internal/physical/chains/...
backend ./internal/modules/backups/internal/physical/retention/...
backend ./internal/modules/backups/internal/physical/timelines/...
backend ./internal/modules/backups/internal/physical/backuping/...
backend ./internal/modules/backups/internal/physical/walstreaming/...
backend ./internal/modules/backups/internal/physical/streamhealth/...
backend ./internal/modules/backups/internal/pipeline
backend ./internal/lib/logging
backend ./internal/modules/backups/internal/storagewriteincidents/...
backend ./internal/modules/backups/internal/logical/...
backend ./internal/modules/storages/internal/files -run 'TestOpenFirstStoredFile'
backend ./internal/modules/backups/physicalapitests/backuping
backend ./internal/modules/backups/physicalapitests/walstreaming
backend ./internal/modules/backups/physicalapitests/catalog
backend ./internal/modules/backups/physicalapitests/restoring
backend ./internal/modules/backups/physicalapitests/streamstatistics
backend ./internal/modules/backups -run 'TestSavePhysicalBackupConfig|PhysicalBackupConfig|TestMovePhysicalBackupConfigToAnotherStorage|TestTransferDatabase|TestSaveBackupConfigRacing|TestCurrentStorageCleanup|TestDeleteDatabaseWithPhysicalBackups|TestGetStorageBackupUsage|TestStorageBackupUsageRacingTransfer|TestLogicalBackupUsage|TestPhysicalStorageRemovalImpact|TestStorageRemovalImpact|TestBackupConfigStorageSync|TestChangeLogicalBackupStorageList|TestLogicalBackupCopy|TestLogicalBackupStorageOutages|TestStorageWriteIncidents'
backend ./internal/modules/storages -run 'TestDeleteStorage|TestTransferStorage'
backend ./internal/modules/workspaces -run 'TestDeleteWorkspace'
backend ./internal/modules/instancebackups -run 'TestRecoveredInstallation'
backend ./internal/modules/instancebackups/e2e -run 'TestRecoveryCycle'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19
backend ./internal/modules/backups/e2e/postgresqlphysical/patroni
backend ./internal/modules/backups/e2e/postgresqlphysical/cnpg
frontend src/pages/databases/backup-config
frontend src/entities/backup-configs
frontend src/pages/databases/model
frontend src/pages/databases/ui
frontend src/pages/databases/physical-backups
frontend src/pages/databases/logical-backups
frontend src/pages/databases/settings
frontend src/pages/databases/wal-monitoring
frontend src/shared/i18n/dictionaries.test.ts
suite browser-ui
suite e2e-browser
suite e2e-unit
suite scripts
```

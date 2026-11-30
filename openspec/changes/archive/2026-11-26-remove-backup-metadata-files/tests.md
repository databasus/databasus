# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `backend/internal/lib/crypto` | tests of the crypto package | the new signature check lives next to the stream format and `ReadStreamHeader` |
| logical backup publication, deletion, retention and cancellation | `TestDeleteLogicalBackup`, `TestCancelLogicalBackup`, `TestLogicalBackupRetention`, `TestDeleteDatabaseWithLogicalBackups`, `TestDeleteDatabase` | these tests check a backup's set of files in storage and in the deletion queue |
| cleanup counts and storage change | `TestBackupCleanupSummary`, `TestMoveLogicalBackupConfigToAnotherStorage`, `TestMovePhysicalBackupConfigToAnotherStorage`, `TestCurrentStorageCleanup`, `TestStorageCleanupLifecycle` | one logical backup now puts one file into the queue instead of two |
| the PostgreSQL logical backup flow | the RLS drift scenario in `backups/e2e/postgresql` | it checks which files remain after a failed attempt |
| physical FULL and INCR runs and publication | the `physicalapitests/backuping` package | the sidecar step goes, and the shutdown and stale publication barriers move to the manifest |
| the physical catalog and cascade | the `physicalapitests/catalog` package, `TestDeleteDatabaseWithPhysicalBackups` | file references at deletion lose `.metadata` |
| WAL upload and its statistics | the `internal/physical/walstreaming` package, the `physicalapitests/walstreaming` package | the upload step, the statistics, the log and the SQL triggers of the tests change |
| history publication | `TestPhysicalTimelineHistory`, `TestHistoryReuseStorageGeneration`, `TestLateHistoryStoragePublication`, `TestPhysicalTimelineHistoryConcurrency` | the history sidecar is no longer written, and `CreatedAt` comes from the clock |
| history restore | the `physicalapitests/restoring` package | restore detects encryption by the signature, and the fixtures stop publishing sidecars |
| `apptest` helpers | the promotion and failover scenarios in `backups/e2e/postgresqlphysical` (`pg17`-`pg19`, `patroni`, `cnpg`), delivery of Databasus's own backups through `HoldNextUpload` | the helpers lose their sidecar checks and filters; only the physical backup e2e tests call the published history check |
| storage provider tests | `TestSaveFileConcurrency`, `TestSaveFile` | they wrote a metadata-sized file |
| the example second file in the `storages` tests | `TestConfirmFileWrites`, `TestDeleteFile` of the `providers/s3` package | the example `backup-1.metadata` becomes `backup-1.manifest` |
| `backend/api/openapi.yaml` | the backend build and the frontend typecheck | only descriptions change, but the code is regenerated |
| restore of a previous release's backup | `suite upgrade` | the new code works with the data and sidecars of the previous release, and a backup of the previous release must restore |

## Not selected

- The other PostgreSQL versions in `backups/e2e/postgresql`: the RLS drift scenario does not depend on the version in the part this change touches, so the newest and oldest, 19 and 12, are selected.
- `backups/e2e/mysql`, `backups/e2e/mariadb`, `backups/e2e/mongodb`: their tests do not check the set of files in storage. Removing the sidecar changes the shared publication path, which the tests of the backups module cover.
- The other tests of `backups/e2e/postgresqlphysical`, including failover in `patroni` and `cnpg`, and the other PostgreSQL versions. In these scenarios the published history check only stops reading the sidecar; its file name check moves from the sidecar to the catalog row, which holds the same name. So it cannot fail on them. Reading history without a sidecar is covered by `physicalapitests/restoring` with encrypted and plain files. Two promotion scenarios on PostgreSQL 19 are selected: they call the changed check and restore the chain across a promotion.
- `instancebackups/e2e`: the Databasus archive never had a sidecar, and the `instancebackups` selection covers the `HoldNextUpload` helper.
- Frontend: the regenerated types change only comments, which the typecheck in task 6.2 checks.
- `suite e2e-browser`: the browser scenarios do not look at files in storage.

## Selection

```tests
backend ./internal/lib/crypto/...
backend ./internal/modules/backups -run 'TestDeleteLogicalBackup|TestCancelLogicalBackup|TestLogicalBackupRetention|TestDeleteDatabaseWithLogicalBackups|TestBackupCleanupSummary|TestMoveLogicalBackupConfigToAnotherStorage|TestMovePhysicalBackupConfigToAnotherStorage|TestCurrentStorageCleanup|TestStorageCleanupLifecycle|TestDeleteDatabaseWithPhysicalBackups'
backend ./internal/modules/databases -run 'TestDeleteDatabase$'
backend ./internal/modules/backups/e2e/postgresql -run 'TestBackupAndRestorePostgresql/(PostgreSQL_12|PostgreSQL_19)/fails_and_cleans_up_only_the_failed_attempt_after_rls_restricts_saved_credentials'
backend ./internal/modules/backups/physicalapitests/backuping/...
backend ./internal/modules/backups/physicalapitests/catalog/...
backend ./internal/modules/backups/physicalapitests/walstreaming/...
backend ./internal/modules/backups/physicalapitests/restoring/...
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run 'TestPhysicalBackupAfterPromotion/(catalogs_the_new_timeline_history|continues_the_chain_on_the_new_timeline)'
backend ./internal/modules/backups/internal/physical/walstreaming/...
backend ./internal/modules/instancebackups -run 'TestDeliverInstanceBackup|TestRestartDuringInstanceBackup'
backend ./internal/modules/storages/internal/providers -run 'TestSaveFileConcurrency|TestSaveFile'
backend ./internal/modules/storages/internal/files -run 'TestConfirmFileWrites'
backend ./internal/modules/storages/internal/providers/s3 -run 'TestDeleteFile'
suite upgrade
```

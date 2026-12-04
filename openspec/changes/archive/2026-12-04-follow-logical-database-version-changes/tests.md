# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Migration adding and filling `backups_logical.database_version` | `TestLogicalBackupDatabaseVersionMigration` and `TestBackupsLogical*` in `./migrations` | The new test checks the fill per engine and that the backups' other fields and copies stay; the existing `backups_logical` migration tests seed rows into the table the migration alters |
| Upgrade from the previous release with existing logical backups | `suite upgrade` | The upgrade test runs every migration on data the previous release wrote and restores its backups, which now goes through the guard that reads the migrated version |
| Logical backup repository, `backups.LogicalBackup` and the backup's completion | `TestStartLogicalBackup`, `TestStartRestore`, `TestRestoreOutcome`, `TestGetLatestCompletedLogicalBackups`, `TestListLogicalBackups`, `TestDownloadLogicalBackup$` in `./internal/modules/backups` | They create, complete, list, read and restore logical backups through the changed columns and the changed restore guard |
| `databases` contract: the new `RecordDetectedVersion` and the removal of `GetPostgresqlLogicalVersions` with its application wrapper, its test-application helper and `TestGetPostgresqlLogicalVersions` | the engine version-change tests below and the verification tests below | The new method is reached only from the backup pipeline; the removed one was used only by logical verification and its own test, which is deleted with it |
| Shared restore guard helper `RequireRestoreVersionCheck` in `internal/app/apptest/enginetest` | `TestStartPostgresqlRestoreVersionCheck`, `TestStartMysqlRestoreVersionCheck`, `TestStartMariadbRestoreVersionCheck`, `TestStartMongodbRestoreVersionCheck` | The helper now writes the backup's version and takes the newer version as a field; every engine's guard test runs through it |
| PostgreSQL dump source and restore guard in the pipeline, including the guard's new error for an unreadable version | `TestPostgresqlVersionChange`, `TestStartPostgresqlRestoreVersionCheck`, and `TestBackupAndRestorePostgresql` and `TestBackupAndRestoreTimescaledb` in `./internal/modules/backups/e2e/postgresql` | Every PostgreSQL backup now detects its version and every restore compares with the backup's version; the TimescaleDB test reads the version next to the TimescaleDB version |
| MySQL dump source and restore guard | `TestMysqlVersionChange`, `TestBackupAndRestoreMysql` for MySQL 5.7 and 26, `TestStartMysqlRestoreVersionCheck` in `./internal/modules/backups/e2e/mysql` | The dump now takes the detected line, which picks the client and the 5.7 compression; the version check test pins the guard |
| MariaDB dump source and restore guard | `TestMariadbVersionChange`, `TestBackupAndRestoreMariadb` for MariaDB 5.5 and 13.0, `TestStartMariadbRestoreVersionCheck` in `./internal/modules/backups/e2e/mariadb` | The dump now takes the detected line, which picks the client and the 5.5 privilege check; the version check test pins the guard |
| MongoDB dump source and restore guard | `TestMongodbVersionChange`, `TestBackupAndRestoreMongodb` for MongoDB 4.2 and 9.0, `TestStartMongodbRestoreVersionCheck` in `./internal/modules/backups/e2e/mongodb` | The backup now detects and stores the version, and the guard compares with it |
| SQLite dump source returning an empty version | `TestBackupSqlite` in `./internal/modules/backups/e2e/sqlite`, `TestDownloadSqliteBackup` in `./internal/modules/backups` | The dump source contract gains the version method and SQLite backups store the empty value |
| PostgreSQL dump failure classification | `TestDumpVersionMismatch` in `./internal/engines/postgresql/logical` | The new case sits in front of the connection cases of the classifier |
| PostgreSQL version comparison returning an error for an unreadable version | `TestIsBackupVersionHigherThanRestoreVersion` in `./internal/engines/postgresql/shared` | The comparison's signature and its answer for a version that is not a number change |
| Dump sources detecting the version before the dump, the backup result carrying the version and the restore target spec carrying the backup's version | the whole `./internal/modules/backups/internal/pipeline` package, including `TestRunBackupWithFailingStorage`, `TestSqliteBackupDuringSshHandshake`, `TestRestoreFromStorage`, `TestBackupRoundTrip`, `TestStreamDumpToStorage`, `TestRunBackupDuringSetup` and `TestLogicalBackupProgress` | Every test in the package opens a dump source or a restore target through the changed code |
| `postgres:18.0` pinned in the test image catalog | `./internal/lib/testimages` | The catalog test reads every pinned image |
| Proxy fixture in `stallable_proxy.go`, whose target becomes switchable | `TestSwitchableProxy` in `./internal/lib/testcontainers`, and the users of the stallable and pausing proxies: `TestStart` in `./internal/lib/sshexec`, `TestIsBastionReachable` in `./internal/lib/sshtunnel`, `TestSqliteSourceCleanup` in `./internal/engines/sqlite`, `TestBackupSqliteInWalMode` in `./internal/modules/backups/e2e/sqlite` | The new test covers the switch; the refactored forwarding loop still serves the stalling and pausing proxies these tests use |
| Logical verification planning and the after-backup service's method lookup | `TestLogicalVerificationBackupMajor`, `TestVerificationScheduler`, `TestAfterBackupVerification`, `TestStartVerification`, `TestVerificationClaimBudget` in `./internal/modules/verification` | Assignments now take the backup's major, and the after-backup path selects databases through the method registry instead of the recorded version |

## Not selected

- PostgreSQL 13 to 18 in `TestBackupAndRestorePostgresql`, MySQL 8.0 to 9, MariaDB 10.1 to 12.0 and MongoDB 5.0 to 8.2: the detection and the guard do not branch on the version beyond what the oldest and the newest version exercise, and the version-change tests run the pairs whose switch the specs name.
- TLS, SSH tunnel and failing-storage engine tests: detection runs through the same tunnel the dump already opens, and these tests differ only in how the connection is made or where the file goes.
- Physical backups, `./internal/modules/backups/physicalapitests/...` and `./internal/modules/backups/e2e/postgresqlphysical/...`: physical databases keep their own version handling, which this change does not touch.
- `./internal/agent/...` and `./internal/agent/e2e/...`: the agent code and the agent API contract do not change; the major in the assignment is still a string the agent already handles, and the verification module tests check its value.
- `./internal/modules/databases`: its HTTP behavior does not change; the new trusted method and the removed lookup are reached only through the backup pipeline and verification tests selected above.
- Health check, telemetry and the database screens: they read the recorded version, which keeps its format.
- Frontend: no contract or screen changes.
- `suite e2e-browser`: the browser scenarios back up a database whose server version does not change, a path `TestBackupAndRestorePostgresql` covers at the API level.

## Selection

```tests
backend ./migrations/... -run 'TestLogicalBackupDatabaseVersionMigration|TestBackupsLogical'
suite upgrade
backend ./internal/modules/backups -run 'TestStartLogicalBackup$|TestStartRestore$|TestRestoreOutcome$|TestGetLatestCompletedLogicalBackups$|TestListLogicalBackups$|TestDownloadLogicalBackup$|TestDownloadSqliteBackup$'
backend ./internal/modules/backups/e2e/postgresql -run 'TestPostgresqlVersionChange|TestStartPostgresqlRestoreVersionCheck|TestBackupAndRestoreTimescaledb'
backend ./internal/modules/backups/e2e/postgresql -run 'TestBackupAndRestorePostgresql$/PostgreSQL_(12|19)$'
backend ./internal/modules/backups/e2e/mysql -run 'TestMysqlVersionChange|TestStartMysqlRestoreVersionCheck'
backend ./internal/modules/backups/e2e/mysql -run 'TestBackupAndRestoreMysql$/MySQL_(5.7|26)$'
backend ./internal/modules/backups/e2e/mariadb -run 'TestMariadbVersionChange|TestStartMariadbRestoreVersionCheck'
backend ./internal/modules/backups/e2e/mariadb -run 'TestBackupAndRestoreMariadb$/MariaDB_(5.5|13.0)$'
backend ./internal/modules/backups/e2e/mongodb -run 'TestMongodbVersionChange|TestStartMongodbRestoreVersionCheck'
backend ./internal/modules/backups/e2e/mongodb -run 'TestBackupAndRestoreMongodb$/MongoDB_(4.2|9.0)$'
backend ./internal/modules/backups/e2e/sqlite -run 'TestBackupSqlite$|TestBackupSqliteInWalMode$'
backend ./internal/engines/sqlite -run 'TestSqliteSourceCleanup$'
backend ./internal/lib/sshexec -run 'TestStart$'
backend ./internal/lib/sshtunnel -run 'TestIsBastionReachable$'
backend ./internal/engines/postgresql/logical -run 'TestDumpVersionMismatch'
backend ./internal/lib/testcontainers -run 'TestSwitchableProxy'
backend ./internal/lib/testimages
backend ./internal/engines/postgresql/shared -run 'TestIsBackupVersionHigherThanRestoreVersion'
backend ./internal/modules/backups/internal/pipeline
backend ./internal/modules/verification -run 'TestLogicalVerificationBackupMajor|TestVerificationScheduler$|TestAfterBackupVerification$|TestStartVerification$|TestVerificationClaimBudget$'
```

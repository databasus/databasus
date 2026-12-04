# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| The new program `cmd/sqlite-reader`, the packages `reader` and `readerprotocol` | `./cmd/sqlite-reader/...`, `./internal/engines/sqlite/...` | New code: copy consistency, the zstd frame, exit on EOF, refusal of foreign files, the WAL permission matrix |
| The new engine `internal/engines/sqlite` | `./internal/engines/sqlite/...` | Delivery, start and cleanup on the server, build selection, the failure classes of the test, the path only through stdin, the healthcheck |
| Moving sign-in and keepalive from `lib/sshtunnel` to `lib/sshclient`, the new `lib/sshexec` | `./internal/lib/sshclient/...`, `./internal/lib/sshtunnel/...`, `./internal/lib/sshexec/...` | The tunnel of every engine now signs in through the shared client |
| The same, as the engines see it | `TestOpenTunnel` in `./internal/engines/mongodb/...`, `./internal/engines/postgresql/logical/...`, `./internal/engines/postgresql/physical/...` | The engines open the tunnel through the changed package |
| The same, as the module and the end-to-end tests see it | `TestBastionedPostgres`, `TestDatabaseSSHTunnel` in `./internal/modules/databases/...`; the `...OverSshTunnel` tests in `backups/e2e` for PostgreSQL, MySQL, MariaDB, MongoDB and physical PostgreSQL 17 | The full backup and restore path through the tunnel |
| The new `archlint` rule on the dependency graph of `modernc.org/sqlite` | `./tools/archlint/...` | The rule is added to the same tool as the other architecture checks |
| Test SSH servers with SQLite | `TestSqliteHost` in `./internal/lib/testcontainers/...` | New images and their start |
| The test proxy that stops the transfer after a given number of bytes, and finding the reader process through `/proc/*/cmdline` | `./internal/lib/sshexec/...`, `./internal/lib/sshtunnel/...`, `./internal/engines/sqlite/...`, `./internal/modules/backups/e2e/sqlite/...` | These tests use the changed proxy, and the engine and end-to-end tests use the process lookup |
| `backend/test-slow-packages.txt` | `suite scripts` | `scripts/test_sh_test.py` rejects stale and wrong entries |
| The `openapi.yaml` contract and the generated code | `./internal/modules/databases/...` with the filter below, the frontend below | The new `oneOf` variant and the new `DatabaseConnectionFailure` values pass through the generated client, which checks responses against the contract |
| The `sqlite` provider in `databases`: validation, secrets, the limited user | `./internal/modules/databases/...` with `-run` for SQLite, SSH secrets and the tests of SSH providers | New resource address and validation rules; the shared SSH secret functions now serve SQLite too |
| Classification of a failed connection test: `internal/connection/test_result.go` reads the class through the `classifiedConnectionFailure` interface, which the PostgreSQL errors (`GetConnectionFailure` in `engines/postgresql/shared/errors.go`) and SQLite implement | `TestTestPhysicalDatabase`, `TestPostgresqlDocumentDBRefusal`, `TestPhysicalDatabaseOnNeon` and the SQLite tests in `./internal/modules/databases/...` | The `reason` field of a PostgreSQL test answer (`NO_REPLICATION_PRIVILEGE`, `DOCUMENTDB_COLLECTIONS`, `PHYSICAL_REPLICATION_UNSUPPORTED`) now passes through the shared interface |
| The `databases_sqlite` migration | `./migrations/...` with `-run 'Databases|Sqlite'` | A new table and a foreign key to `databases` |
| Telemetry | `TestDatabaseEntry` in `./internal/modules/telemetry/internal/report/...`, `TestTelemetryReport` in `./internal/app/apptest/...` | A new type in the method registry, an entry with an empty version; the file path must not reach the report |
| The healthcheck of a SQLite database | `TestHealthcheckProbe` in `./internal/modules/healthcheck/...` | The SQLite healthcheck goes through the new provider |
| The backup config of a SQLite database | `TestReadBackupConfig`, `TestSaveBackupConfig` in `./internal/modules/backups` | The backup method for the new type |
| The registry of logical engines, compression by the source, the database size from `Dump`, the SQLite backup time limit during the SSH handshake | `./internal/modules/backups/internal/pipeline/...`, the tunnel end-to-end tests of every engine below | The pipeline no longer always compresses by itself, the registry gets a new property, and the `Dump` of every engine now returns the measured size |
| Download with decompression | `TestDownloadSqliteBackup`, `TestDownloadLogicalBackup`, `TestDownloadLogicalBackupWhileAnotherStreams`, `TestCreateDownloadToken` in `./internal/modules/backups` | The decompression branch and the file length next to the path of the other engines; the download of every engine now opens the file through the new method |
| SQLite end-to-end tests | `./internal/modules/backups/e2e/sqlite/...` | A new package |
| `Dockerfile`: the reader build for two architectures | `suite upgrade`, `suite e2e-browser`, `suite scripts` | The first two suites build and start the image; `scripts/build_inputs_test.py` checks the number of base images and their digests |
| The connection form, the split SSH fields | `src/features/database-connection` | `EditSshTunnelComponent` is split into parts, and the form gets a SQLite branch |
| The databases entity and the SSH model | `src/entities/databases` | A new type, default settings, conversion to a request; SSH model helpers |
| The create wizard, settings, the backup list, the restore dialog | `src/pages/databases/create-wizard`, `src/pages/databases/settings`, `src/pages/databases/logical-backups`, `src/pages/databases/restores` | Engine selection, the settings view, the hidden restore and the download tooltip; the restore dialog builds no target for SQLite and reads SQLite settings without a host and a user name |
| Dictionaries | `src/shared/i18n` | `dictionaries.test.ts` requires the same keys in all seven dictionaries |

## Not selected

- **MySQL, MariaDB, MongoDB and PostgreSQL restores outside the tunnel tests.** Restore in the pipeline does not change: the registry gets a new entry and a new property, but the restore paths of the existing engines stay the same. `./internal/modules/backups/internal/pipeline/...` covers the registry itself.
- **Engine versions in the tunnel end-to-end tests.** The tunnel does not depend on the server version, and each selected `...OverSshTunnel` test already runs on one fixed version.
- **Engine tests without a tunnel** (`source_test.go`, permissions, limited users). They do not use SSH and do not touch the changed packages.
- **The verification agent** (`./internal/agent/e2e/...`). It checks only logical PostgreSQL, its code and the Agent API do not change, and the new `depguard` rule concerns only `sqlite-reader`.
- **Physical PostgreSQL, except `TestPhysicalBackupOverSshTunnel`.** The WAL streamers use the tunnel through the same `OpenTunnel` that `TestOpenTunnel` in `./internal/engines/postgresql/physical/...` already checks.
- **A retry of a SQLite backup after a lost connection in an end-to-end test.** The scheduler decides on a retry only from the statuses of the latest backups and the config's settings, not from the engine; `TestGetDueBackups` in `./internal/modules/backups/internal/logical/...` and `TestLogicalBackupScheduler` in `./internal/modules/backups` check this. The SQLite end-to-end test checks what depends on the engine: a lost connection gives `FAILED`, not `CANCELED`, with a lost-connection reason.
- **A live backup of an arm64 server from Databasus on amd64.** The spec requires only build selection by the `uname` answer, and the engine test checks it. Each build runs on its own architecture in the native CI jobs.
- **The filesystem suite** (`mise run test-filesystem`). Storages and the local disk of Databasus do not change.
- **The upgrade test as a check of SQLite databases from the previous release.** The previous release has no SQLite. `suite upgrade` is selected only because of the `Dockerfile`.

## Selection

```tests
backend ./cmd/sqlite-reader/...
backend ./internal/engines/sqlite/...
backend ./internal/lib/sshclient/...
backend ./internal/lib/sshtunnel/...
backend ./internal/lib/sshexec/...
backend ./internal/lib/testcontainers/... -run TestSqliteHost
backend ./tools/archlint/...
backend ./internal/engines/mongodb/... -run TestOpenTunnel
backend ./internal/engines/postgresql/logical/... -run TestOpenTunnel
backend ./internal/engines/postgresql/physical/... -run TestOpenTunnel
backend ./internal/modules/databases/... -run 'Sqlite|SSHTunnel|SshTunnel|BastionedPostgres|ResourceAddress|Secret|TestTestPhysicalDatabase|TestPostgresqlDocumentDBRefusal|TestPhysicalDatabaseOnNeon'
backend ./migrations/... -run 'Databases|Sqlite'
backend ./internal/modules/telemetry/internal/report/... -run TestDatabaseEntry
backend ./internal/app/apptest/... -run TestTelemetryReport
backend ./internal/modules/healthcheck/... -run TestHealthcheckProbe
backend ./internal/modules/backups/internal/pipeline/...
backend ./internal/modules/backups -run 'TestDownloadLogicalBackup|TestDownloadSqliteBackup|TestCreateDownloadToken|TestReadBackupConfig|TestSaveBackupConfig'
backend ./internal/modules/backups/e2e/sqlite/...
backend ./internal/modules/backups/e2e/postgresql/... -run TestBackupAndRestorePostgresqlOverSshTunnel
backend ./internal/modules/backups/e2e/mysql/... -run TestBackupAndRestoreMysqlOverSshTunnel
backend ./internal/modules/backups/e2e/mariadb/... -run TestBackupAndRestoreMariadbOverSshTunnel
backend ./internal/modules/backups/e2e/mongodb/... -run TestBackupAndRestoreMongodbOverSshTunnel
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17/... -run TestPhysicalBackupOverSshTunnel
frontend src/features/database-connection
frontend src/entities/databases
frontend src/pages/databases/create-wizard
frontend src/pages/databases/settings
frontend src/pages/databases/logical-backups
frontend src/pages/databases/restores
frontend src/shared/i18n
suite scripts
suite upgrade
suite e2e-browser
```

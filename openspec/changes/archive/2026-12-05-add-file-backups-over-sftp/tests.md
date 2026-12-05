# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| The new engine `internal/engines/files`: validation, the pattern matcher, the SFTP walk, the archive, the connection test, the healthcheck, cancellation | `./internal/engines/files/...` | New code. The engine tests run against the new test host |
| The keepalive loop moved into `lib/sshclient` and used by `lib/sshtunnel` and `lib/sshexec` | `./internal/lib/sshclient/...`, `./internal/lib/sshtunnel/...`, `./internal/lib/sshexec/...` | Both packages now run the shared loop. The keepalive tests of `lib/sshexec` and `lib/sftpsession` prove the shared loop ends a silent connection; `lib/sshtunnel` has no keepalive test, so its discard-and-reconnect callback is covered only by the tunnel tests that use a live connection |
| The same, as the engines and modules see it | `TestOpenTunnel` in `./internal/engines/postgresql/logical/...`; `SSHTunnel`, `SshTunnel` and `BastionedPostgres` tests in `./internal/modules/databases/...`; `./internal/engines/sqlite/...` | Every tunnel and every SQLite remote command runs the moved loop |
| The pausing test proxy in `lib/testcontainers` keeps reading a client while paused, holds its bytes until `Resume` and reports a client that hung up | `./internal/lib/testcontainers/...`, `./internal/lib/sftpsession/...`, `./internal/lib/sshexec/...`, `./internal/lib/sshtunnel/...`, `./internal/engines/files/...`, `./internal/engines/sqlite/...`, `./internal/modules/backups/e2e/{files,sqlite,mysql,mariadb,mongodb}/...`, `TestFileScan` in `./internal/modules/databases/...` | Every test that pauses or stalls a connection goes through the proxy; the file scan tests use the hang-up report to prove that a cancel and the time limit close the SSH connection while the walk is held |
| The new `lib/sftpsession` | `./internal/lib/sftpsession/...` | New code |
| The Debian SQLite test host gains SFTP, `bsdtar` and socket tooling | `TestSqliteHost` in `./internal/lib/testcontainers/...`, `./internal/engines/sqlite/...`, `./internal/modules/backups/e2e/sqlite/...` | The SQLite tests start the same image and must still pass with the SFTP subsystem on |
| `backend/test-slow-packages.txt`, if the new packages join it | `suite scripts` | `scripts/test_sh_test.py` rejects stale and wrong entries |
| The `openapi.yaml` contract and the generated code | `./internal/modules/databases/...` with the filter below, the frontend below | The new `oneOf` variant and the new `SFTP_UNAVAILABLE` value pass through the generated client, which checks responses against the contract |
| The `files` provider in `databases`: validation, secrets merged by address, the limited user, registration | `./internal/modules/databases/...` with `-run` for Files, resource addresses, secrets and tunnels | A new provider in the registry. Secret merging and the SSH settings code are shared with SQLite and the tunnels, so their address tests must still pass |
| File scans in `databases`: the operations, the in-memory registry, access, limits and lazy expiry | `TestFileScan` in `./internal/modules/databases/...`; `./internal/engines/files/...` for the scan visitor; `TestServerLifecycle` in `./internal/app` | New operations, a new provider capability and a goroutine group that the application stops at shutdown; the scan shares the walk with the archive, so a walk change can break both |
| The `databases_files` migration | `./migrations/...` with `-run 'Databases|Files'` | A new table, a foreign key to `databases` and the `CHECK` bounds |
| Telemetry | `TestDatabaseEntry` in `./internal/modules/telemetry/internal/report/...`, `TestTelemetryReport` in `./internal/app/apptest/...` | A new type in the method registry and an entry with an empty version; paths must not reach the report |
| The healthcheck of a Files database | `TestHealthcheckProbe` in `./internal/modules/healthcheck/...` | The probe goes through the new provider |
| The backup config of a Files database | `TestReadBackupConfig`, `TestSaveBackupConfig` in `./internal/modules/backups` | The backup method for the new type |
| The registry of logical engines | `./internal/modules/backups/internal/pipeline/...` | A new registry entry next to the others |
| The restore refusal for Files backups | `./internal/modules/backups/e2e/files/...`, the test `refuses to restore a backup without connecting to the target` | The refusal comes before any connection |
| The download of a `.tar.gz` backup | `TestDownloadFilesBackup`, `TestDownloadLogicalBackup`, `TestCreateDownloadToken` in `./internal/modules/backups` | The download path of every engine reads the engine's extension and decompression property, and the new engine adds a combination of both |
| File backup end-to-end tests | `./internal/modules/backups/e2e/files/...` | A new package |
| The databases entity | `src/entities/databases` | A new type, its label and icon, default settings and the conversion of line lists to a request |
| The connection form | `src/features/database-connection` | A new Files branch next to the SQLite one with path rows, exclusion chips, a dropdown of common patterns, the scan panel with polling, and new failure class texts |
| The create wizard, settings, the backup list and the restore dialog | `src/pages/databases/create-wizard`, `src/pages/databases/settings`, `src/pages/databases/logical-backups`, `src/pages/databases/restores` | Engine selection, the settings view, the hidden restore and the download tooltip. Exhaustive maps over database types gain an entry |
| Dictionaries | `src/shared/i18n` | `dictionaries.test.ts` requires the same keys in all seven dictionaries |
| The browser connection scenario and the form components it renders | `suite browser-ui` | `frontend/browser/scenarios/databaseConnection.spec.ts` handles Files settings, and the scenario renders `DatabaseConnectionForm` and `ConnectionTestFeedback`, which gained the Files branch |
| The test application's start, restart and stop: `apptest` waits for file scans in `Stop` and `RestartModules`, and `App.StartModules` starts the databases module before the backups module | `TestNew`, `TestPhysicalBackupLoops`, `TestPhysicalStartupWork` in `./internal/app/apptest/...`; `TestRestoreAcrossApplicationRestart` in `./internal/modules/backups` | Every module test starts and stops through these paths, and the last three tests restart the modules |
| The whole-number rule for sizes of 100 or more in `src/shared/lib/formatBytes.ts` and `src/pages/databases/lib/formatBackupSize.ts` | `src/shared/lib`, `src/pages/databases`, `src/pages/instance-settings`, `suite browser-ui` | `formatBytes` formats the file scan, WAL monitoring, instance backups, the recovery archive picker and verification agents; `formatBackupSize` formats the logical and physical backup lists |
| The physical-restore calendar reference `frontend/browser/references/physical-restore-target-calendar.png`, refreshed after merging develop | `suite browser-ui` | Develop made the restore commands take the PostgreSQL version from the server response, so the paths behind the calendar changed and the old reference no longer matched `physicalBackups.spec.ts` |

## Not selected

- **The SQLite provider, migration and download tests.** The SQLite settings, table and download do not change; only its test host and its remote command's keepalive do, and the selected SQLite engine and end-to-end tests cover both.
- **Tunnel end-to-end backups of every engine and the tunnel tests of other engine packages.** The tunnel's keepalive moves without a change in behavior; the `lib/sshtunnel` tests, one engine's `TestOpenTunnel` and the module's tunnel tests cover the shared path.
- **Restores of other engines.** The restore path does not change: the registry gets one entry, and the refusal for the new type is covered by the Files end-to-end test `refuses to restore a backup without connecting to the target`.
- **The verification agent** (`./internal/agent/e2e/...`). Verification covers only PostgreSQL types, and neither the agent code nor the Agent API changes.
- **The SFTP storage provider.** The engine uses `pkg/sftp` directly and does not touch the provider's code or settings.
- **The upgrade test and the browser end-to-end suite.** The `Dockerfile` does not change, no file is added to the image, and the previous release has no Files databases. The migration test covers the new table.
- **The filesystem suite** (`mise run test-filesystem`). Storages and the local disk of Databasus do not change.
- **The website and the README.** The home page card, the FAQ item, `llms.txt` and the README feature line are content with no test suite; the website is checked by `pnpm lint` and `pnpm build` in `website/`, and the README by `mise run lint`.
- **Engine versions.** Files databases have no versions, and the change touches no version-dependent path of another engine.

## Selection

```tests
backend ./internal/engines/files/...
backend ./internal/lib/sshclient/...
backend ./internal/lib/sshtunnel/...
backend ./internal/lib/sshexec/...
backend ./internal/lib/sftpsession/...
backend ./internal/lib/testcontainers/...
backend ./internal/engines/sqlite/...
backend ./internal/engines/postgresql/logical/... -run TestOpenTunnel
backend ./internal/modules/databases/... -run 'Files|FileScan|ResourceAddress|Secret|SSHTunnel|SshTunnel|BastionedPostgres'
backend ./internal/app -run TestServerLifecycle
backend ./migrations/... -run 'Databases|Files'
backend ./internal/modules/telemetry/internal/report/... -run TestDatabaseEntry
backend ./internal/app/apptest/... -run 'TestTelemetryReport|TestNew|TestPhysicalBackupLoops|TestPhysicalStartupWork'
backend ./internal/modules/healthcheck/... -run TestHealthcheckProbe
backend ./internal/modules/backups/internal/pipeline/...
backend ./internal/modules/backups -run 'TestDownloadLogicalBackup|TestDownloadFilesBackup|TestCreateDownloadToken|TestReadBackupConfig|TestSaveBackupConfig|TestRestoreAcrossApplicationRestart'
backend ./internal/modules/backups/e2e/files/...
backend ./internal/modules/backups/e2e/sqlite/...
backend ./internal/modules/backups/e2e/mysql/...
backend ./internal/modules/backups/e2e/mariadb/...
backend ./internal/modules/backups/e2e/mongodb/...
frontend src/features/database-connection
frontend src/entities/databases
frontend src/pages/databases
frontend src/pages/instance-settings
frontend src/shared/lib
frontend src/shared/i18n
suite browser-ui
suite scripts
```

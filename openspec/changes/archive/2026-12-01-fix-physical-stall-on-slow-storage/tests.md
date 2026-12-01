# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| The byte counter, the stall watcher and the error kinds in `backend/internal/engines/postgresql/physical` | `TestStreamBaseBackup` and `TestBaseBackupTiming` in `./internal/engines/postgresql/physical` | They pin the first-byte and source budgets, the hold that completes, the output that stops after the tool exits and the flush of the last chunk. They run a stub tool, so no engine version is involved. |
| The limits, the mapping of a stalled output and the messages in `backend/internal/modules/backups/internal/physical/backuping` | The whole `./internal/modules/backups/internal/physical/backuping` package | `TestRunStream` pins the outcome of a stuck storage and of a cancellation. The executor and the codec fallback in the same package build the spec whose fields are renamed. |
| The shared `runBackup` helper of `./internal/modules/backups/physicalapitests/backuping`, split into `startBackup` and `waitForNewTerminalBackup` | The whole `./internal/modules/backups/physicalapitests/backuping` package | Nearly every scenario of the package starts and awaits its backups through this helper. |
| How a full or incremental backup ends against a real server and a real S3 storage | `TestPhysicalBackupStorageFailure` and `TestPhysicalBackupFailures` in `./internal/modules/backups/physicalapitests/backuping` | The new scenario for issue #948 holds a real upload past 60 seconds. The failure scenarios pin `STORAGE_UPLOAD_FAILED` from a refusing storage and the reasons of an unreachable source, which pass through the changed watcher and mapping. |
| Real backups through the changed counter on the oldest and the newest supported server | `TestRestorePhysicalBackupChain` and `TestRestorePhysicalBackupFromSecondaryStorage` in `./internal/modules/backups/e2e/postgresqlphysical/pg17` and `./internal/modules/backups/e2e/postgresqlphysical/pg19` | The chain test streams a FULL and INCRs through the counter and restores them. The secondary-storage test holds the primary storage's uploads, so a backup that waits for that storage now waits up to 10 minutes instead of failing after 60 seconds. |

## Not selected

- `./internal/modules/backups/e2e/postgresqlphysical/pg18`: nothing in the changed path depends on the server version, so the oldest and newest versions cover it.
- The CloudNativePG and Patroni suites under `./internal/modules/backups/e2e/postgresqlphysical`: they change how Databasus reaches the source, not how its output reaches the storage.
- `./internal/modules/backups/physicalapitests/walstreaming`: WAL streaming has its own slot watcher with its own limit, which this change does not touch.
- The S3 provider tests in `./internal/modules/storages/internal/providers/s3` and `./internal/lib/iox`: the provider, its timeouts and its retries are unchanged.
- Logical backups and `lib/process`: they have no byte-stall watcher, and the drain after the tool exits is unchanged.
- The frontend: `STORAGE_UPLOAD_FAILED` and `NETWORK_STALL_TIMEOUT` already exist, and no API value or copy changes.

## Selection

```tests
backend ./internal/engines/postgresql/physical -run '^(TestStreamBaseBackup|TestBaseBackupTiming)$'
backend ./internal/modules/backups/internal/physical/backuping
backend ./internal/modules/backups/physicalapitests/backuping
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run '^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupFromSecondaryStorage)$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run '^(TestRestorePhysicalBackupChain|TestRestorePhysicalBackupFromSecondaryStorage)$'
```

# Tasks

## 1. Test sources with a slot WAL limit

- [x] 1.1 Start every physical test source with a limit of 10 GB, placed as the design's "Test sources get a limit by default" says:
  - `backend/internal/lib/testcontainers/postgres_physical.go` and `testdata/pg_upgrade/configure-cluster.sh` append it to `postgresql.auto.conf`, never as a `-c` option, so tests can still change it at runtime;
  - `patroni.go` and `cnpg_cluster.go` set it in the cluster's `postgresql.parameters`;
  - the `databases` service of `e2e/browser/compose.yaml`, the source of the upgrade suite (`backend/e2e/upgrade/source_database_test.go`), the mTLS source (`backend/internal/modules/backups/physicalapitests/testdata/mtls/Dockerfile`) and the source server of the recovery cycle (`backend/internal/modules/instancebackups/e2e/cycle_fixture_test.go`) pass `-c max_slot_wal_keep_size=10GB`.

  Add an option to `postgres_physical.go` that starts a source without a limit. Update the engine tests that assume no limit: `slot_test.go` asserts no `SafeWalSizeBytes` on the default source and its cleanup runs `ALTER SYSTEM RESET max_slot_wal_keep_size`, which would drop the default for later subtests. Make it expect the 10 GB default and restore it with `ALTER SYSTEM SET max_slot_wal_keep_size = '10GB'`, and search the package for other `RESET`s of the setting. Verify with `mise run backend:lint`, `go -C backend test -count=1 ./internal/engines/postgresql/physical/`, `go -C backend test -count=1 -run 'TestPatroniSlotsPostgres17' ./internal/modules/backups/e2e/postgresqlphysical/patroni/`, `go -C backend test -count=1 -run 'TestCNPGSlotsPostgres17' ./internal/modules/backups/e2e/postgresqlphysical/cnpg/` and `go -C backend test -count=1 -run 'TestPhysicalBackupAcrossPgUpgrade' ./internal/modules/backups/e2e/postgresqlphysical/pg18/`, which starts the pg_upgrade image that `configure-cluster.sh` configures.

## 2. Engine: reading, proposing and setting the limit

- [x] 2.1 Add `IsSlotWalLimitRequired` to `ReplicationCheck`, read `max_slot_wal_keep_size` in `readReplicationSettings`, and refuse with the new `ConnErrNoSlotWalLimit` (`NO_SLOT_WAL_LIMIT`) in `checkReplicationSettings` after the `summarize_wal` check. Add subtests to `TestTestReplicationConnection`: a source without a limit is refused when the limit is required, for every backup type, and accepted when it is not; a source with a limit of `1GB` and one of `100GB` are accepted; a replication-only user passes the check. Verify with `go -C backend test -count=1 -run 'TestTestReplicationConnection' ./internal/engines/postgresql/physical/`.
- [x] 2.2 Add the pure sizing of the proposed limit to `backend/internal/engines/postgresql/physical/slot_wal_limit.go`: a quarter of the total, rounded up to whole gigabytes, at least 10 GB. Pin the 20 GB, 100 GB and 1 TB cases of the spec in a unit test. Verify with `go -C backend test -count=1 -run 'TestProposeSlotWalLimit' ./internal/engines/postgresql/physical/`.
- [x] 2.3 Add the check to `slot_wal_limit.go`. It reports the current limit, the total size of the databases the user may connect to, whether the user may set the limit (`has_parameter_privilege`, `EXECUTE` on `pg_reload_conf()` and not in recovery), whether other slots exist, whether one holds more than a given limit, and whether the source is a managed PostgreSQL service. Report a managed PostgreSQL service only when `rds_replication`, `azure_pg_admin` or `cloudsqlsuperuser` exists, looked up with the existing `isRolePresent`, without the non-superuser fallback of `detectPlatform`. Cover these cases on PostgreSQL 17 and 19 in `slot_wal_limit_test.go`: a superuser, a role granted `ALTER SYSTEM` on the parameter and `EXECUTE` on `pg_reload_conf()` that is reported as not a managed service, a role granted only `ALTER SYSTEM` that may not set the limit, a role without the privilege, a source where a test created the `rds_replication` role that is reported as a managed service, a source with a 5 GB limit, a slot holding more WAL than a small given limit, a standby with a slot of its own, where the check succeeds with `canSetLimit` and `isOtherSlotAboveProposedLimit` false and `hasOtherSlots` true, and a database the user may not connect to that is left out of the size. Verify with `go -C backend test -count=1 -run 'TestSlotWalLimitCheck' ./internal/engines/postgresql/physical/`.
- [x] 2.4 Add the set to `slot_wal_limit.go`. It reads the current limit first and returns an existing limit unchanged, before any refusal. Then it reruns the check and refuses with `ErrSlotWalLimitNotSettable` when the user may not set the limit, the source is in recovery, another slot holds more than the limit, or `ALTER SYSTEM` fails. Otherwise it writes the limit in megabytes, reloads the configuration and waits up to 5 seconds for the new value. It reports whether it wrote the value. When the reload does not apply the value, it resets it with `ALTER SYSTEM RESET` and refuses. Cover these cases:
  - setting as a superuser and with the parameter privilege;
  - a refusal without the privilege;
  - a refusal on a standby;
  - a refusal on a source started with `allow_alter_system = off`;
  - a refusal for a lagging slot that leaves the slot intact;
  - an existing limit returned to a user without the privilege;
  - every other setting and every role privilege unchanged after a set;
  - a source started with `-c max_slot_wal_keep_size=-1`, where the reload cannot apply the value: the set is refused, `SHOW` still reports `-1` and `postgresql.auto.conf` holds no entry for the setting.

  Verify with `go -C backend test -count=1 -run 'TestSetSlotWalLimit' ./internal/engines/postgresql/physical/`.

## 3. Databases module: the save check and the two operations

- [x] 3.1 Set `IsSlotWalLimitRequired: true` in the physical provider's `TestConnection` for every backup type, and wrap the refusal in `providers.ErrSlotWalLimitMissing`. Map that sentinel in `ToConnectionError` to the new problem code `slot_wal_limit_missing` (`400`). Add `NO_SLOT_WAL_LIMIT` to `DatabaseConnectionFailure` and `slot_wal_limit_missing` to `ProblemCode` in `backend/api/openapi.yaml`, and run `mise run generate-api`. In a new `backend/internal/modules/databases/slot_wal_limit_test.go`, cover these cases on PostgreSQL 17 and 19:
  - creating a database of every physical type on a source without a limit gets `400 slot_wal_limit_missing`, and nothing is created;
  - a test of unsaved settings without a saved database fails the same way;
  - for a saved database whose source's limit was reset after creation, a viewer's test fails with `NO_SLOT_WAL_LIMIT` and a message naming `max_slot_wal_keep_size`, and a rename and a switch to WAL streaming get `400 slot_wal_limit_missing` and change nothing;
  - copying that database and moving it to another workspace succeed;
  - a test of unsaved settings that name that saved database with a changed user name fails with `NO_SLOT_WAL_LIMIT`;
  - that saved database's scheduled healthcheck does not fail for the missing limit, covered in `backend/internal/modules/healthcheck/physical_probe_test.go`.

  Verify with `go -C backend test -count=1 -run 'TestPhysicalDatabaseSlotWalLimit' ./internal/modules/databases/` and `go -C backend test -count=1 -run 'TestHealthcheckPhysicalProbe' ./internal/modules/healthcheck/`.
- [x] 3.2 Add `checkSlotWalLimit` (`POST /slot-wal-limit-checks`) and `setSlotWalLimit` (`POST /slot-wal-limits`) to `backend/api/openapi.yaml`, with `SlotWalLimitCheck`, `SlotWalLimit` and the `slot_wal_limit_not_settable` problem code, following the api-design skill. Run `mise run generate-api`. Implement the optional interface `providers.SlotWalLimiter` in the physical provider. Add the `slotwallimit` service, built like `limiteduser`, with the set's audit event. Add the handlers to `httpapi`. Cover these cases in `TestSlotWalLimitOperations` in the same test file:
  - a check and a set for unsaved settings as a superuser give `200` and `201` with the proposed limit, and an audit event for a new database;
  - a set for settings that name a saved database records an audit event that names it;
  - a set without the privilege gives `409 slot_wal_limit_not_settable` and no audit event;
  - a set on a source with a limit gives `201` with that limit and no audit event;
  - a viewer gets `403`;
  - a check and a set naming a saved database at another host without the password get `400 invalid_request`, with no connection attempted and no audit event;
  - a SQLite database gets `400 invalid_request` without a connection, and an unreachable host gets `400 database_connection_failed`, both without an audit event.

  Verify with `go -C backend test -count=1 -run 'TestSlotWalLimitOperations' ./internal/modules/databases/` and `mise run backend:lint`.
- [x] 3.3 Find the existing tests that create a physical database on a source that must stay without a limit, such as tests of the monitoring notice for a missing limit, and make them reset the setting after creation without saving the database again, or start the source without a limit only where the test expects the refusal. Add a case to the WAL streaming tests that a stream keeps receiving WAL after its source's limit is reset, and a case to the backup tests that a scheduled full backup of a saved database still completes after its source's limit is reset to `-1`. Verify with `go -C backend test -count=1 ./internal/modules/databases/ ./internal/modules/backups/physicalapitests/walstreaming/ ./internal/modules/backups/physicalapitests/backuping/ ./internal/modules/backups/physicalapitests/streamstatistics/`.

## 4. Backups: the fail message of a backup whose slot was lost

- [x] 4.1 Make `WithBackupSlot` call `conn.GetSlot(ctx, slotName)` on the `Inspection` it already holds, read `WalStatus` before the final drop and report whether the slot is `lost`. When the backup failed and the slot is `lost`, prefix the failure with `errBackupSlotLost`, so the fail message names `max_slot_wal_keep_size` and says that it must exceed the WAL written during one full backup, while it keeps the tool's exit status and output. Add a subtest to `TestPhysicalBackupFailures`: hold the backup mid-stream by holding its S3 upload of a source with 160 MiB of incompressible data, write and switch WAL past a small limit on the source and force a checkpoint, then assert the fail message. Make the existing case of an unreachable source assert that the message does not mention the setting. Verify with `go -C backend test -count=1 -run 'TestPhysicalBackupFailures' ./internal/modules/backups/physicalapitests/backuping/`.

## 5. Frontend: the slot WAL limit dialog

- [x] 5.1 Add `NoSlotWalLimit` to `ConnectionErrorCode`, `checkSlotWalLimit` and `setSlotWalLimit` to `databaseApi` in `entities/databases`, and the texts of `slot_wal_limit_missing` and `slot_wal_limit_not_settable` to the problem code dictionary in all seven locales. Verify with `pnpm --dir frontend typecheck`.
- [x] 5.2 Add `SlotWalLimitDialog` to `frontend/src/features/database-connection/ui` on the shared `Dialog`, following the Screens section of `design.md`, the product-design, frontend-design and frontend-localization skills, with its copy in all seven dictionaries. It takes a settings target and an `onCheckAgain` callback that reruns the owner's connection test. Move `renderCopyableCommand` and its `BrowserClipboard` handler out of `ConnectionTestFeedback` into a `CopyableCommand` component in the feature, rendered by both. Export the dialog from the feature's public API. Make `DatabaseConnectionForm` open it on a test with `NO_SLOT_WAL_LIMIT` and on a save refused with `slot_wal_limit_missing`, and leave one sentence with "How to set the limit" in `ConnectionTestFeedback` after it closes, with no steps and no connection failure text. Cover every scenario of the `frontend-database-connection` delta spec, including its MODIFIED requirement, in `SlotWalLimitDialog.test.tsx` and `DatabaseConnectionForm.test.tsx`:
  - the dialog opening by itself after a failed test and after a refused save, with the entered values kept, and reopening it after closing;
  - the loading state while the check is pending, the reason after a failed check, and the "now has a limit" sentence when the check reports a limit, each without instructions;
  - the recommendation with its reason and its cost;
  - the same dialog in the connection section of a saved database, with the check and the set naming that database;
  - preselection by managed PostgreSQL service, and the regular PostgreSQL choice for a non-superuser with the parameter privilege;
  - each platform's commands with the proposed limit;
  - the button only when the user may set the limit and no slot is above it, with "Check again" as outline while it shows;
  - "Check again" closing the dialog on a passing test, staying open with the same content and "still has no limit", and closing to show another failure in the form;
  - one test request for a double click on "Check again", with the set button disabled while it runs;
  - a retest after a successful set;
  - a refused set showing one sentence and the commands, and the button still hidden after "Check again" whose new check allows it;
  - another failed set showing its reason and keeping the button;
  - one request for a double click;
  - the general replica warning with other slots only, and the single sentence when a slot is above the limit;
  - a language change keeping the selection.

  Verify with `pnpm --dir frontend test src/features/database-connection`.
- [x] 5.3 Extend `CreateDatabaseComponent.test.tsx` with the wizard scenario: setting the limit from the dialog at the connection step, then creating the replication-only user and completing the wizard, creates the database with the replication-only credentials. Verify with `pnpm --dir frontend test src/pages/databases/create-wizard`, `mise run frontend:lint` and `pnpm --dir frontend build`.
- [x] 5.4 Show the settings screen notice of the `frontend-database-screens` delta spec, following the Screens section of `design.md`, with its copy in all seven dictionaries. The connection test with `reason` `NO_SLOT_WAL_LIMIT` and a name save refused with `slot_wal_limit_missing` show it in `DatabaseConfigComponent` in place of the action failure, and a refused notifiers save shows it inside `EditDatabaseNotifiersSection` in place of its alert. Its action "How to set the limit" opens `SlotWalLimitDialog` with the saved database as its target and the screen's connection test as `onCheckAgain`. A passing test closes the dialog and the notice, another failure replaces the notice with the translated connection failure, and closing the dialog keeps the notice. A viewer gets the calm hint without the action. Cover the nine scenarios of that delta in `DatabaseConfigComponent.test.tsx` and `EditDatabaseNotifiersSection.test.tsx`. Verify with `pnpm --dir frontend test src/pages/databases/settings`, `mise run frontend:lint` and `pnpm --dir frontend build`.

## 6. Documentation

- [x] 6.1 Add glossary entries to `docs/glossary.md` next to "Replication slot": "Slot WAL limit", with the limit Databasus proposes, and "Per-backup slot". Verify with `rg -n "Slot WAL limit|Per-backup slot" docs/glossary.md`.
- [x] 6.2 Add `max_slot_wal_keep_size` with its reason to the setup instructions in `docs/postgresql-patroni.md` and to the `postgresql.parameters` example in `docs/postgresql-cloudnativepg.md`, and search the repository for other setup instructions of a physical source that must name it. Verify with `rg -n "max_slot_wal_keep_size" docs`, which lists both documents.

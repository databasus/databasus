# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `max_slot_wal_keep_size` in the physical test sources (`postgres_physical.go`, `patroni.go`, `cnpg_cluster.go`, `testdata/pg_upgrade/configure-cluster.sh`) | `./internal/lib/testcontainers/`, and every package below that starts one of these sources | A source that does not start, or starts without the limit, fails each test that creates a physical database through the API |
| Engine: `ReplicationCheck`, `readReplicationSettings`, the new `slot_wal_limit.go` | `./internal/engines/postgresql/physical/` | The settings query and the order of the refusals change, and the check and the set are new |
| The physical provider's connection test requires the limit on every save and test | `./internal/modules/databases/` | The create, update and test operations of physical databases change; the new operations, their access and their resource address rules live here |
| Physical provider: it always requires the limit and implements `SlotWalLimiter` | `./internal/modules/databases/internal/providers/...` | The physical provider's own tests call `TestConnection` and its checks |
| Creation of a physical database through the API in other modules | `./internal/app/apptest/...`, `./internal/modules/backups`, `./internal/modules/backups/physicalapitests/...`, `./internal/modules/verification/...`, `./internal/modules/healthcheck/...`, `./internal/modules/telemetry/internal/report/...`, `./internal/engines/postgresql/physical/recoveryscript/...` | Their tests create, change and test physical databases, which a source without a limit now refuses; tests that need a source without a limit after creation are rewritten by task 3.3 so they do not save again |
| `WithBackupSlot` reads the slot's state and wraps a lost slot | `./internal/modules/backups/internal/physical/...`, `./internal/modules/backups/physicalapitests/backuping/` | The per-backup slot path of every full and incremental backup changes, and the new fail message is pinned there |
| Backup pipeline end to end | `./internal/modules/backups/e2e/postgresqlphysical/pg17/...`, `pg19/...`, `patroni/...`, `cnpg/...`, `./internal/modules/instancebackups/e2e/...` | The per-backup slot, the creation check and the Patroni and CloudNativePG fixtures are all on this path |
| Verification agent end to end | `./internal/agent/e2e/` `TestVerifyPhysicalBackup` | It creates and backs up physical databases through the test application |
| Dev seed | `./cmd/seed_dev/...` | It creates a physical database against the dev WAL source, which keeps its 1 GB limit |
| `openapi.yaml`: two operations, two schemas, a failure code, a problem code | `frontend src/shared/i18n`, `frontend src/entities/databases` | The generated types change; the dictionaries must hold the new problem code in every locale |
| Connection form, its test feedback and the new dialog | `frontend src/features/database-connection` | The form opens the dialog from its test and its save, and the dialog's scenarios live here |
| Creation wizard | `frontend src/pages/databases/create-wizard` | The limit is set at the connection step before the replication-only user step |
| Problem codes `slot_wal_limit_missing` and `slot_wal_limit_not_settable` | `./internal/lib/apierror` | The table of problem codes and their statuses is pinned there |
| `EditDatabaseNotifiersSection` takes the slot WAL limit callback | `frontend src/pages/databases/ui` | `NotifierComposition.test.tsx` renders the notifiers section |
| Settings screen notice | `frontend src/pages/databases/settings` | Its connection test and the name and notifiers saves show the notice, which opens the dialog |
| pg_upgrade fixture `testdata/pg_upgrade/configure-cluster.sh` | `./internal/modules/backups/e2e/postgresqlphysical/pg18/` `TestPhysicalBackupAcrossPgUpgrade` | The only test that starts the clusters this script configures, before and after the PostgreSQL 17 to 18 upgrade |
| `e2e/browser/compose.yaml` source | `suite e2e-browser` | The browser suite creates a physical database on this source through the wizard |
| Upgrade test and its source in `backend/e2e/upgrade/source_database_test.go` | `suite upgrade` | Its source gains the limit, and the upgraded Databasus tests and backs up the physical database the old version created |

## Not selected

- The rest of `./internal/modules/backups/e2e/postgresqlphysical/pg18/...`: the check, the set and the per-backup slot code are the same SQL on 17, 18 and 19, and the oldest and the newest versions are selected. Only its pg_upgrade test is selected, because it alone starts the image `configure-cluster.sh` configures.
- PostgreSQL 18 subtests of the engine and module tests run anyway as part of their packages; no filter excludes them.
- `./internal/agent/runner/...`: it builds verification jobs by hand and creates no database through the API.
- Logical engines (`./internal/engines/postgresql/logical/...`, MySQL, MariaDB, MongoDB, SQLite, Files): their code does not change; the new operations refuse their types before connecting, which the selected `./internal/modules/databases` tests cover.
- Managed PostgreSQL backup tests: they skip without their external settings. The managed instance needs a slot WAL limit before they run again, which is outside this run.
- `suite browser-ui`, `suite e2e-unit`, `suite lifecycle`, `suite lifecycle-interruption-checks`: the browser suite's runner, start and cleanup code does not change; only its source's configuration does.
- `suite scripts`, `suite review-hooks`: no script or hook changes.

## Selection

```tests
backend ./internal/lib/testcontainers
backend ./internal/lib/apierror
backend ./internal/engines/postgresql/physical
backend ./internal/engines/postgresql/physical/recoveryscript/...
backend ./internal/modules/databases
backend ./internal/modules/databases/internal/providers/...
backend ./internal/app/apptest/...
backend ./internal/modules/backups
backend ./internal/modules/backups/internal/physical/...
backend ./internal/modules/backups/physicalapitests/...
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17/...
backend ./internal/modules/backups/e2e/postgresqlphysical/pg18 -run TestPhysicalBackupAcrossPgUpgrade
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19/...
backend ./internal/modules/backups/e2e/postgresqlphysical/patroni/...
backend ./internal/modules/backups/e2e/postgresqlphysical/cnpg/...
backend ./internal/modules/instancebackups/e2e/...
backend ./internal/modules/verification/...
backend ./internal/modules/healthcheck/...
backend ./internal/modules/telemetry/internal/report/...
backend ./internal/agent/e2e -run TestVerifyPhysicalBackup
backend ./cmd/seed_dev/...
frontend src/shared/i18n
frontend src/entities/databases
frontend src/features/database-connection
frontend src/pages/databases/create-wizard
frontend src/pages/databases/settings
frontend src/pages/databases/ui
suite e2e-browser
suite upgrade
```

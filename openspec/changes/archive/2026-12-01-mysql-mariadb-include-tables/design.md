# Design

## Context

The motivation is in `proposal.md`, and the observable behavior is in `specs/mysql-mariadb-logical-backup-scope/spec.md`.

The excluded list already passes through every layer, and the included list follows the same path:

- **Storage.** `databases_mysql.exclude_tables` and `databases_mariadb.exclude_tables` are `TEXT[]` columns, normalized on write (`backend/internal/modules/databases/internal/providers/mysql/settings_repository.go:79`).
- **Contract.** `excludeTables` is a required array in `MysqlSettings` and `MariadbSettings` (`backend/api/openapi.yaml:6357`, `:6408`). The restore target uses the same schemas.
- **Save and test.** Saving calls `Detect` and then `TestConnection` (`backend/internal/modules/databases/internal/userdatabase/service.go:467`). Both pass `ExcludeTables` to the engine's `Inspect` or `TestConnection` (`backend/internal/modules/databases/internal/providers/mysql/connected_database.go:24`, `:39`).
- **Privilege check.** `readDumpedTables` lists the tables the user can see in `information_schema.TABLES` and drops the excluded names (`backend/internal/engines/mysqlfamily/reader.go:92`). An empty result falls back to schema-wide grants (`backend/internal/engines/mysqlfamily/privileges.go:89`).
- **Dump.** `buildDumpArgs` turns each excluded name into `--ignore-table=<db>.<name>` and ends with `-- <db>` (`backend/internal/engines/mysql/dump.go:86`, `backend/internal/engines/mariadb/dump.go:82`).
- **Size estimate.** `GetRawSizeMb` sums every table of the schema and ignores the excluded list (`backend/internal/engines/mysql/size.go:10`, `backend/internal/engines/mariadb/size.go:9`). The estimate is shown with the backup and sizes the verification's restore (`backend/internal/modules/verification/internal/verifications/restore_plan.go:68`).

A probe of `mysqldump` from MySQL 8.4 and `mariadb-dump` from MariaDB 11.8 with a table list after the database name showed this:

- Both still dump the procedures and events of the whole database.
- Both dump triggers only for the listed tables.
- Both ignore `--ignore-table` for a listed table.
- Both exit with code 6 and `Couldn't find table: "<name>"` when a listed table is missing.

## Goals / Non-Goals

**Goals:**

- One rule decides which tables a backup contains. The dump arguments, the privilege check and the size estimate all apply that rule.
- The engines stay free of database-module knowledge. They receive the two lists and nothing else.

**Non-Goals:**

- Reading the table list from the server before each backup. The dump tool already reports a missing table.
- Changing how the excluded list behaves when the included list is empty.

## Decisions

### D1. One table selection type in `mysqlfamily`

`mysqlfamily` gets a `TableSelection` value with `IncludeTables` and `ExcludeTables`. Its methods answer three questions:

- the names to pass after the database name: the normalized included names minus the excluded ones, or none when the included list is empty;
- whether a table the server lists belongs to the backup;
- whether the selection leaves no table.

In both engines, `TestConnection` and `Inspect` replace their `excludeTables` parameter with a `TableSelection`, `DumpSpec` replaces its `ExcludeTables` field with one, and `GetRawSizeMb` gains a `TableSelection` parameter.

- **Rejected: a second `includeTables []string` parameter.** It puts two adjacent parameters of one type next to each other, which the root `AGENTS.md` turns into a named struct. It also spreads the subtraction rule over four call sites.
- **Rejected: a selection type in each engine.** The rule is the same for both engines, and `mysqlfamily` already holds the shared privilege and reader code.

### D2. Databasus subtracts the excluded tables itself

With included tables, the dump receives the final names after `--` and no `--ignore-table`. Without included tables, it keeps today's `--ignore-table` arguments.

- **Rejected: passing both the names and `--ignore-table`.** The probe showed that both tools dump a listed table even when it is ignored, so the excluded list would silently stop working.

### D3. Names go after the end of options

The included names follow the existing `--` before the database name, so a name like `--result-file=/tmp/x` is a table name to the tool. No extra escaping is needed, because the process gets its arguments without a shell. The privilege check reports such a name as a missing table before any backup runs.

- **Rejected: validating names against MySQL identifier rules.** Quoted MySQL identifiers allow almost any character, so a rule would refuse real tables. Position after `--` already keeps names from becoming options.

### D4. Missing included tables fail the save and the test

`readDumpedTables` keeps only the tables of the selection. It also reports the selected names that the server did not list. A new error in `mysqlfamily/errors.go` names them, qualified by the database, and says that names are case-sensitive. `TestConnection` returns it before judging privileges. `Inspect` returns it too, because the save runs `Detect` before `TestConnection` and the stored privileges would otherwise be computed for a selection that cannot run.

`information_schema.TABLES` hides a table on which the user holds no privilege, so "missing" covers both a typo and a table the user cannot see. The message says so.

At backup time nothing extra is checked. A dropped table makes the dump tool exit with `Couldn't find table`, and the existing tool-failure handling records that output as the backup's error.

- **Rejected: skipping missing tables silently.** The user would believe a table is protected while every backup leaves it out.
- **Rejected: a check before every backup.** It costs a query per backup and repeats what the dump tool already reports.

### D5. A selection that leaves no table is a validation error

The provider's `Validate` refuses a selection whose included names are all excluded, with `providers.NewInvalidSettingError("includeTables", ...)`. That runs before any connection, so the request gets `400 invalid_request` with a field problem.

- **Rejected: letting the dump run with no table names.** The tool would then dump the whole database, the opposite of what the user asked.

### D6. `includeTables` is optional in the contract

The field is an optional array in `MysqlSettings` and `MariadbSettings`. A missing field means an empty list, which keeps the whole-database behavior. Responses always carry it. The restore target ignores it, as it ignores `excludeTables`.

- **Rejected: required, like `excludeTables`.** Every user script that creates or updates a MySQL or MariaDB database would start getting `400` without gaining anything, because absence has one natural meaning here. The api-design rule "a field that may be missing is optional" fits.

### D7. The size estimate filters by the selection

`GetRawSizeMb` takes the `TableSelection`. With included names, the query sums only the rows with those `table_name` values minus the excluded ones. Without them, it leaves out the excluded names. The names go in as query parameters.

- **Rejected: leaving the estimate whole-database.** A backup of one small table in a large database would plan a verification restore for the whole database and show a misleading raw size.

### D8. Storage and form

- **Migration.** One migration adds `include_tables TEXT[] NOT NULL DEFAULT '{}'` to `databases_mysql` and `databases_mariadb`, one statement per table, as `backend/AGENTS.md` requires. Existing rows get an empty list and keep backing up the whole database.
- **Copying.** The repository normalizes the list like `exclude_tables`. `CopyForNewDatabase` clones it.
- **Form.** The form reuses the `TagsInput` row of the excluded list in `EditMySqlCompatibleConnectionComponent.tsx`, placed above it and hidden in the restore scenario. `hasAdvancedValues` opens the section when the list is not empty.
- **Database page.** `ShowMySqlSpecificDataComponent` and `ShowMariaDbSpecificDataComponent` show the list.
- **Copy.** New dictionary keys hold the label, the placeholder and the tooltip in all seven locales.

The form does not ask for a new connection test when the list changes, as with the excluded list today. The save runs the same check and reports a missing table.

### D9. The upgrade suite catches up with v3.74.0

The test plan selects the upgrade suite, and it failed before reaching this change's migration. Its writer still spoke the API and schema of 3.73: it sent `storageId` in backup configs and wrote a physical history row with the `storage_id` and `file_name` columns that v3.74.0 moved into copy tables. It also expected the upgrade to create the Databasus backup tables with their defaults, which v3.74.0 already creates. The writer now speaks v3.74.0: `storages` in backup configs, the history row with a stored copy in `backups_physical_wal_history_file_copies`, and Databasus backup settings changed from every default before the upgrade and compared after it. Without the repair, the suite could not show that the new `include_tables` column leaves upgraded MySQL databases intact.

## Constraints from module rules

- `backend/AGENTS.md`: engines import neither Gin nor GORM, so `TableSelection` is a plain value. Every error sits in the package's `errors.go`. The migration is created with `goose ... create`, and the version is never picked by hand. A `Deps` or settings literal lists every field.
- `frontend/AGENTS.md` and the frontend-localization skill: the component looks the copy up by key, every dictionary gets the keys, and the types come from `schema.gen.ts`.
- Root `AGENTS.md`: no issue number in production code. The engine test that pins the routines and events behavior may name issue #939.

## Risks / Trade-offs

- [A server with `lower_case_table_names=1` reports names in lower case, so `Orders` typed by the user is reported missing although the tool would find it.] → The error says names are case-sensitive and must match the server's spelling. The excluded list already compares names this way.
- [An included view without its base tables backs up, but `CREATE VIEW` fails on restore.] → The tooltip warns about it. Checking view dependencies stays out of scope.
- [The size estimate now leaves out excluded tables, so existing databases with exclusions show a smaller raw size on their next backup.] → This corrects the estimate, which overstated these backups before. No stored value changes.
- [Changing the engine signatures touches many engine tests that pass `nil` for the excluded list.] → The change is mechanical: they pass an empty `TableSelection`.

## Migration Plan

The migration only adds columns with a default, so an upgrade keeps every database's behavior. A rollback with `goose down` drops the two columns. A database saved with included tables then backs up whole again.

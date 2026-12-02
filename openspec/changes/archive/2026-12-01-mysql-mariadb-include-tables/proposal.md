# Proposal

## Why

A MySQL or MariaDB database can only be backed up whole or minus a list of excluded tables. A user who needs frequent backups of a few tables in a large database has to list every other table as excluded and keep that list current as tables appear (issue #939). `mysqldump` and `mariadb-dump` already dump only the tables named after the database, so Databasus can offer the inverse list directly.

## What Changes

- MySQL and MariaDB databases get a list of included tables. When it is empty, the backup covers the whole database, as it does today. When it holds names, the backup covers only those tables.
- The existing list of excluded tables still applies. With both lists filled, the backup covers the included tables minus the excluded ones. A save whose included tables are all excluded is refused.
- Table names are exact, as for the excluded list. Patterns are not supported.
- Stored procedures, functions and events are still dumped for the whole database. Triggers are dumped only for the tables the backup contains. This is what the dump tools do with a table list.
- Saving a database or testing its connection fails and names the tables when an included table does not exist or the connecting user cannot see it. A backup of an included table dropped later fails with the dump tool's error.
- The privilege check and the estimated database size cover only the tables the backup contains. The size estimate now also leaves out excluded tables, which it counts today.
- The connection form shows an "Include tables" field above "Exclude tables" in its advanced settings, and the database page shows the list. The restore target form does not offer it.
- The API adds an optional `includeTables` field to the MySQL and MariaDB settings. A request without it saves an empty list, so existing scripts keep working and keep backing up the whole database. Nothing breaks.

## Capabilities

### New Capabilities

- `mysql-mariadb-logical-backup-scope`: which tables a MySQL or MariaDB logical backup contains, given its included and excluded tables; what the backup carries besides tables; how saving, testing, the privilege check and the size estimate treat both lists; and how the form presents the included list.

### Modified Capabilities

None. The excluded list of MySQL and MariaDB keeps its current behavior, and no existing requirement describes the size estimate of these engines.

## Out of scope

- Glob patterns or other matching rules in either list.
- Excluding only the rows of a table, as PostgreSQL offers.
- Any change to the PostgreSQL or MongoDB backup scope.
- Checking that an included view's base tables are also included. The tooltip warns about it instead.
- Restoring a part of a backup, or table lists on the restore target.
- A server with `lower_case_table_names` set: names are compared as the server reports them, as the excluded list already does.

## Impact

- **Contract:** `backend/api/openapi.yaml` gains `includeTables` in `MysqlSettings` and `MariadbSettings`. The servers, test clients and frontend types are regenerated.
- **Database:** one migration adds `include_tables TEXT[] NOT NULL DEFAULT '{}'` to `databases_mysql` and `databases_mariadb`.
- **Backend:** the MySQL and MariaDB engines (`internal/engines/mysql`, `internal/engines/mariadb`, `internal/engines/mysqlfamily`) build the table arguments, read the privilege check's tables and sum the size from one table selection. The databases module's MySQL and MariaDB providers store, validate, copy and pass the list on. The backups pipeline passes the list to the dump.
- **Frontend:** the MySQL-compatible connection form, the MySQL and MariaDB database pages, the default settings and all seven interface dictionaries.
- **Rules:** the change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.

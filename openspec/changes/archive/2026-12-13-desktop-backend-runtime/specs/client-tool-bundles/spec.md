# Client tool bundles

## ADDED Requirements

### Requirement: Desktop selects clients for its platform

Desktop SHALL use the clients packaged for Windows x64, Linux x64 or Linux arm64 for version checks, logical backups and restores. Each engine's version selection rules still apply. Desktop SHALL NOT substitute tools from the working directory, a parent installation, the system search path or another platform. Diagnostics SHALL use the same command name on every platform.

#### Scenario: Unsupported Desktop platform

- **WHEN** Desktop starts on an unsupported OS or architecture with a Linux x64 bundle present
- **THEN** startup identifies the unsupported platform and fails before contacting the internal database or starting any client.

#### Scenario: Packaged Windows executable

- **WHEN** Desktop checks and runs the PostgreSQL logical restore tool on Windows x64
- **THEN** both steps use the same `pg_restore.exe` and restore errors name `pg_restore`.

#### Scenario: A system command cannot replace a missing client

- **WHEN** a required PostgreSQL command is missing from the bundle but available elsewhere
- **THEN** startup reports the missing packaged command and exits before connecting to the internal database.

#### Scenario: MySQL 5.7 is unavailable on Linux arm64

- **WHEN** the Linux arm64 bundle intentionally excludes MySQL 5.7 and all required clients work
- **THEN** Desktop and Docker start and pass health checks but reject a MySQL 5.7 source.

#### Scenario: SQLite on a remote Linux host

- **WHEN** Desktop reads SQLite over SSH
- **THEN** it selects the reader for the remote architecture, including Linux arm64 when Desktop runs on Windows.


### Requirement: Bundle contents are known before installation

For each supported platform and installation mode the system SHALL provide the command inventory without inspecting installed files or running clients. Startup and health checks SHALL use that same inventory of engines, versions and commands.

#### Scenario: Assembly in an empty directory

- **WHEN** a builder requests the inventory before installing any client
- **THEN** it matches startup and health checks for that target, including executable suffixes and architecture exclusions.


### Requirement: Logical backup and restore clients suffice for Desktop

Desktop and Docker SHALL check `pg_dump`, `psql` and `pg_restore` for every supported PostgreSQL major. Docker SHALL also require `pg_basebackup`, `pg_receivewal`, `pg_combinebackup` and `pg_waldump` for versions supporting physical backups. Both SHALL check `mysqldump` and `mysql`, `mariadb-dump` and `mariadb`, `mongodump` and `mongorestore`. Startup and health checks SHALL agree for each platform and installation mode.

#### Scenario: Logical clients only

- **WHEN** all required logical clients work and physical and WAL tools are absent
- **THEN** Desktop starts and passes the client check.

#### Scenario: Docker on a personal computer still requires WAL tools

- **WHEN** the image runs on a personal computer without PostgreSQL 17 `pg_receivewal`
- **THEN** the backend exits before its own first database connection attempt or migration, even if the container script has already accessed the database.

#### Scenario: Broken logical restore client

- **WHEN** `pg_restore` is missing, cannot run or reports the wrong major for any supported PostgreSQL major
- **THEN** in either mode the backend reports the command and required major and exits before its first database connection attempt or migration.

#### Scenario: Logical restore

- **WHEN** Desktop backs up a supported PostgreSQL, MySQL, MariaDB or MongoDB source and restores into a compatible empty database
- **THEN** both operations use packaged clients and the restored data matches the source.


### Requirement: Startup requires every client in the selected distribution

In both modes the backend SHALL check every local client required for the platform and installation mode, even for engines without configured sources. A missing bundle or command, execution failure or incompatible release line SHALL cause a nonzero exit before the backend first attempts a database connection or migration. Console commands SHALL skip this check.

#### Scenario: Broken PostgreSQL client during upgrade

- **WHEN** a new image starts against an older database with pending migrations and one PostgreSQL client cannot run
- **THEN** the backend reports the client failure and exits with the schema still compatible with the previous image.

#### Scenario: Missing bundle

- **WHEN** the backend cannot find the client tools
- **THEN** it reports the missing bundle and exits before attempting to connect.

#### Scenario: Missing MySQL client on a supported architecture

- **WHEN** only MySQL 5.7 `mysqldump` is missing on Linux x64
- **THEN** startup reports the command and required version and fails even for a PostgreSQL-only installation.

#### Scenario: MySQL cannot run

- **WHEN** only the `mysql` probe fails
- **THEN** the backend reports the command and cause and exits before connecting.

#### Scenario: Wrong MariaDB version

- **WHEN** a MariaDB tool reports another release line
- **THEN** startup fails with the command, required line and reported version.

#### Scenario: MongoDB tools serve all supported server versions

- **WHEN** `mongodump` or `mongorestore` is absent or fails to run with `--version`
- **THEN** startup fails with the command and cause. The tools version is independent of the server version.

#### Scenario: Newer database schema and broken client

- **WHEN** the internal schema is newer than supported and a required client is broken
- **THEN** the backend reports the client failure without connecting to inspect the schema.

#### Scenario: Console command without clients

- **WHEN** an administrator runs a console command without client tools
- **THEN** the missing bundle does not prevent the command from running.


### Requirement: Losing any required client makes the instance unhealthy

Each health check SHALL check the presence of all required PostgreSQL, MySQL, MariaDB and MongoDB files without repeating version probes. A missing file SHALL produce HTTP 503 without disclosing paths or secrets.

#### Scenario: A tool disappears after startup

- **WHEN** someone removes `pg_restore`, `mysql`, `mariadb-dump` or `mongorestore` after startup and all other dependencies work
- **THEN** health returns 503 with `CLIENT_TOOLS` and `TOOLS_UNUSABLE`. Repeated probes run no clients.


## REMOVED Requirements

### Requirement: A missing client disables its engine without stopping the product

**Reason**: A warning could leave an instance unable to back up or restore data.

**Migration**: Install all required clients for the platform and mode before startup. Architecture exclusions still apply.

### Requirement: A broken PostgreSQL client stops the server before the schema changes

**Reason**: All four engines now block startup before database access. The earlier rule permitted migrations with a broken MySQL client.

**Migration**: Check every required client before upgrading. Replace a broken bundle or roll back the distribution. Console commands still need no clients.

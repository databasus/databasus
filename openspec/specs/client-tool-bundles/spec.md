# Client Tool Bundles Specification

## Purpose

Defines the database client programs that ship inside the product, what the system guarantees about the server versions they can serve, and how a missing or unusable client becomes visible to an operator instead of surfacing as a failed backup.

## Requirements

### Requirement: Every accepted version identity has a designated client on every supported architecture

The system SHALL ship, for each processor architecture it runs on, a client designated to dump and restore every MySQL, MariaDB and MongoDB version identity it accepts.

For MySQL and MariaDB, the designated client is either the one built for that identity's own release line, or a client from another line documented as serving it — a newer one, as the modern MariaDB client serves every line from 10.2 up, or an older one, as the legacy MariaDB client serves the lines the modern client cannot dump. A MySQL or MariaDB client MAY trail the server inside a single release line, and SHALL never come from a line older than the server's own.

MongoDB clients are numbered independently of server release lines, so the release-line clauses above do not apply to them. MongoDB is served by a single client for every accepted identity, and that client SHALL be a release whose vendor compatibility statement lists every MongoDB major line the system accepts.

#### Scenario: Start on a supported architecture

- **WHEN** the product starts on either supported architecture
- **THEN** it reports each expected client set as verified, except for a client set documented as unavailable on that architecture

#### Scenario: A version identity served by a newer client

- **WHEN** a version identity has no client built specifically for it and a newer shipped client is designated to serve it
- **THEN** the system serves it with that client, and the designation is recorded in the client documentation

#### Scenario: A version identity served by an older client on purpose

- **WHEN** a version identity exists for servers a newer client cannot dump, as MariaDB 5.5 and 10.1 need a client older than 10.2
- **THEN** the product ships a client from a line that can dump them on every architecture, and that client is used for those identities

#### Scenario: An architecture with no client for a version identity

- **WHEN** an architecture ships no client able to serve a version identity, as arm64 ships none for MySQL 5.7
- **THEN** that identity is unsupported on that architecture and a server reporting it is refused rather than attempted

#### Scenario: One MongoDB client serves every accepted MongoDB identity

- **WHEN** a backup or restore runs for a MongoDB database of any accepted identity, from 4 to 9, on either supported architecture
- **THEN** the shipped MongoDB tools perform it, and the vendor's compatibility statement for that tools release lists the server's major line

### Requirement: Shipped clients stay on a maintained release line

The system SHALL ship clients from a release line that the vendor still patches, or, when the line has reached its end of life, target the final patch that line received. By default, a client refresh SHALL select the newest patch of its designated release line that has completed the fourteen-day waiting period at update selection. A newly published patch within that period SHALL NOT force an immediate refresh. The updater SHALL review official release information and report deferred patches; an offline dependency check SHALL NOT claim to establish publication age. Missing age information or a departure from the normal waiting period SHALL be reported with its reason under the dependency upgrade procedure.

#### Scenario: A line the vendor still patches

- **WHEN** a client refresh is selected for a line the vendor still supports
- **THEN** the updater selects the newest eligible patch for that line and records the source used for release-age review

#### Scenario: A line that has ended

- **WHEN** a client refresh targets an end-of-life line whose final patch has completed the waiting period
- **THEN** it selects that final patch and reports the line's end-of-life status

#### Scenario: The newest patch is still waiting

- **WHEN** the newest patch has not completed fourteen days and an earlier eligible patch exists
- **THEN** the refresh selects the earlier eligible patch and reports the deferred release and its eligibility date

#### Scenario: No patch has completed the waiting period

- **WHEN** no patch in the designated line has completed the normal waiting period
- **THEN** the updater reports the deferral or explicitly explains a departure from the normal period
- **AND** it does not silently substitute another release line

### Requirement: A client that cannot run is reported at startup

The startup check SHALL confirm that each shipped client can actually execute in the runtime environment, not only that its file is present and executable, so that a missing shared library is reported before a backup needs it. The health check SHALL report that result without running the clients again, so that repeated probing does not depend on starting every client binary.

#### Scenario: A client whose shared library is absent

- **WHEN** a shipped client cannot start because a shared library it needs is absent from the runtime environment
- **THEN** the check reports that client as failed, naming the client and the reason

#### Scenario: A client that runs

- **WHEN** a shipped client starts and reports its own version
- **THEN** the check reports that client as verified

#### Scenario: Repeated health probes

- **WHEN** the health check runs repeatedly while the product is up
- **THEN** it reports the startup verdict for each client together with a fresh confirmation that the client files are still present

### Requirement: A client set holds the version it is named for

The startup check SHALL compare the version each client reports with the release line that client set is registered under, and SHALL report a mismatch as a failure, so that a client set cannot silently hold a different version than the one the system selects it for.

#### Scenario: A client set holding a different version

- **WHEN** a client set registered for one release line contains a client that reports a version from another line
- **THEN** the check reports that client set as failed, naming the line expected and the version found

#### Scenario: A client set holding a later patch of its own line

- **WHEN** a client set registered for a release line contains a client reporting a later patch or minor of that same line
- **THEN** the check reports that client set as verified

### Requirement: The MongoDB client tools are the vendor's unmodified build from a recorded source

The system SHALL ship MongoDB client tools that are byte-identical to the programs inside an archive the vendor publishes, and the client documentation SHALL record, for each architecture, the tools release, the archive's download address and the archive's published checksum. Both architectures SHALL come from the same tools release and the same vendor build family, so that one documented release means one build on every architecture.

#### Scenario: An operator verifies the shipped MongoDB tools

- **WHEN** an operator downloads the archive the client documentation names for an architecture and checks it against the recorded checksum
- **THEN** the checksum matches, and the shipped dump and restore programs for that architecture are byte-identical to the ones in the archive

#### Scenario: Both architectures carry the same tools release

- **WHEN** the version embedded in the shipped MongoDB dump and restore programs is read for each supported architecture
- **THEN** every program carries the tools release the client documentation records

### Requirement: Building the image downloads no client tools

The client tools SHALL be committed to the repository and copied into the image. Building the image SHALL NOT download client tools from engine vendors' package repositories, so a vendor mirror that is down or has changed its keys cannot break or alter a build.

#### Scenario: Vendor repository is down

- **WHEN** a vendor's package repository is unreachable during an image build
- **THEN** the build completes with the same client tools as before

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

### Requirement: The builder prepares a complete Desktop tool bundle for each target

The builder SHALL produce a relocatable Desktop bundle per target (Windows x64, Linux x64 and Linux arm64). Include all Desktop logical backup and restore clients, PostgreSQL 17 with initialization, control and server commands, and both Linux SQLite readers for SSH. Of physical backup and WAL tools, include only the internal server's matching pg_resetwal. Separately distributed programs and libraries must be prebuilt. Databasus binaries may be compiled with their pinned Go dependencies.

#### Scenario: Desktop tool bundle for x64

- **WHEN** the builder prepares a bundle for Windows x64 or Linux x64
- **THEN** the bundle includes logical backup and restore clients for every supported PostgreSQL major, MySQL including 5.7, MariaDB and MongoDB for that target
- **AND** it contains both Linux SQLite readers, x64 and arm64, regardless of the build host.

#### Scenario: Linux arm64 assembly

- **WHEN** the selected target is Linux arm64
- **THEN** all local database tools target Linux arm64, MySQL 5.7 is absent and every other required client is present
- **AND** both SQLite readers are available for remote hosts.

#### Scenario: An input archive contains extra tools

- **WHEN** a vendor archive includes tools used only for physical backups or WAL operations
- **THEN** the finished Desktop tool bundle excludes them everywhere except the internal server’s matching reset utility.

#### Scenario: No prebuilt input is available

- **WHEN** neither verified local files nor the recorded vendor sources can supply a required prebuilt component
- **THEN** the maintainer identifies the component and target and stops without compiling it or substituting a host installation.

#### Scenario: A download stops partway through the response

- **WHEN** a vendor download stops before completion
- **THEN** the maintainer discards the partial file.

#### Scenario: An archive download redirects to an unsafe destination

- **WHEN** an input redirects to a non-HTTPS URL or one containing credentials
- **THEN** the maintainer refuses the redirect and keeps the file out of the cache.

#### Scenario: Build locally or in CI

- **WHEN** a developer or release CI runs `mise run desktop:build` with prepared dependencies
- **THEN** each intermediate `temp/desktop-tools/<target>/bundle/` directory contains only the application tool bundle, without a verification program or reference manifest
- **AND** tool preparation uses the checkout without consulting database package records or vendor archives, changing tracked inputs, launching target programs or requiring a relocation check.

#### Scenario: Update the tracked tools

- **WHEN** a maintainer updates the Desktop dependencies from prepared archives
- **THEN** the maintainer stages the tools for all three targets and updates the repository files together, leaving existing build outputs unchanged.

### Requirement: Desktop tools run on a clean system after relocation

A regular user SHALL be able to run the bundled clients and PostgreSQL 17 after moving the bundle to a supported system without Docker, installed databases, development tools, downloads or access to the build directory. This is a runtime requirement. Assembly does not certify target execution.

#### Scenario: All clients run from the new location

- **WHEN** Desktop starts from a moved installation without system database clients
- **THEN** startup runs the packaged clients and checks the PostgreSQL, MySQL and MariaDB release lines.

#### Scenario: A MongoDB tool reports another release

- **WHEN** a MongoDB command runs successfully but reports a different tools release
- **THEN** startup accepts successful execution without comparing the release to a build manifest. The maintainer checks the release during acquisition.

#### Scenario: A client reports a shortened version

- **WHEN** MySQL 8.4.13.1 reports 8.4.13
- **THEN** startup accepts the 8.4 release line.

#### Scenario: A tool loads a system library

- **WHEN** a client loads a host library instead of its packaged copy
- **THEN** startup checks the command's behavior without inspecting loader paths. A failed launch identifies the client.

#### Scenario: The host has a copy of a missing file

- **WHEN** a required client is missing from the application but a system copy is available
- **THEN** application startup reports the missing bundled client without falling back to the system copy.

#### Scenario: Internal data survives a restart

- **WHEN** the application saves a row in the bundled PostgreSQL 17 cluster and reopens it after a restart
- **THEN** the row remains readable.

### Requirement: The builder protects inputs and published Desktop tool bundles

The builder and Windows installer SHALL use repository files without reading vendor archives, hashing files, scanning permissions or inspecting binaries. The installer copies commands and dependencies once and preserves existing installations. Build preparation or replacement failures SHALL preserve tracked inputs and published bundles. During manual updates, maintainers reject unsafe archive paths and file collisions.

#### Scenario: A cached archive has the wrong checksum

- **WHEN** the person or agent updating the tools finds a checksum mismatch
- **THEN** they stop before extraction and leave the recorded checksum unchanged.

#### Scenario: A required archive is absent

- **WHEN** a maintainer cannot obtain a required archive
- **THEN** the maintainer reports the target and component and leaves the existing tools in place.

#### Scenario: The builder cannot report publication

- **WHEN** writing the completion report fails after replacing the target directories
- **THEN** the command keeps all newly published targets and exits successfully.

#### Scenario: An archive entry escapes the staging directory

- **WHEN** an archive path or link would cause a write outside staging
- **THEN** preparation fails without writing to that path or changing the previous output.

#### Scenario: A client targets another processor

- **WHEN** an arm64 executable replaces an x64 client under the correct filename
- **THEN** assembly does not scan executable headers. If the client fails to launch at application startup, the error identifies the affected command.

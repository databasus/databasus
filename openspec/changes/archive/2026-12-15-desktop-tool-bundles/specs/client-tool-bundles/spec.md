# Desktop tool bundle requirements

## ADDED Requirements

### Requirement: The builder prepares a complete Desktop tool bundle for each target

The builder SHALL produce a separate relocatable Desktop tool bundle for Windows x64, Linux x64 and Linux arm64. Each bundle includes all Desktop logical backup and restore clients, PostgreSQL 17 with initialization, control and server commands, and both Linux SQLite readers for use over SSH. It excludes tools used only for physical backups and WAL operations. Separately distributed programs and libraries must be prebuilt. Databasus binaries may be compiled with their pinned Go dependencies.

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
- **THEN** the finished Desktop tool bundle excludes them everywhere, including the internal server directory.

#### Scenario: No prebuilt input is available

- **WHEN** neither verified local files nor the recorded vendor sources can supply a required prebuilt component
- **THEN** preparation fails and names the component and target without compiling it or substituting a host installation.

#### Scenario: A download stops partway through the response

- **WHEN** the server interrupts an archive response before the download completes
- **THEN** preparation identifies the component and target and discards the partial download.

#### Scenario: An archive download redirects to an unsafe destination

- **WHEN** a vendor download redirects to a non-HTTPS URL or one containing credentials
- **THEN** the builder rejects it before contacting that destination, even if a later redirect would return to HTTPS
- **AND** the error identifies the target and component without revealing credentials.

### Requirement: Desktop tools run on a clean system after relocation

A regular user SHALL be able to run every bundled client and the internal PostgreSQL 17 cluster after relocation to a system meeting the documented requirements. This requires no Docker, installed database, development tools, downloads or access to the build directory. Verification must detect missing required files even when working system copies exist.

#### Scenario: All clients run from the new location

- **WHEN** verification runs the relocated Desktop tool bundle from an unrelated working directory with no database tools on the command search path
- **THEN** PostgreSQL, MySQL and MariaDB clients run and report the expected release lines
- **AND** both MongoDB commands successfully execute `--version` and report the pinned, independently numbered MongoDB Database Tools release
- **AND** verification establishes exact builds separately using trusted archive and file checksums.

#### Scenario: A MongoDB tool reports another release

- **WHEN** either MongoDB command successfully executes `--version` but reports a MongoDB Database Tools release different from the pin
- **THEN** relocation verification fails and identifies the command, expected release and reported release.

#### Scenario: A client reports a shortened version

- **WHEN** a MySQL 8.4.13.1 client reports 8.4.13
- **THEN** verification accepts this output only if the checksums match the exact build
- **AND** another build with identical version output fails verification.

#### Scenario: Internal data survives a restart

- **WHEN** a regular user uses the relocated tools to initialize an empty data directory, start PostgreSQL, write a row, stop the server and restart it
- **THEN** the bundled client reads the same row from PostgreSQL 17 and the server shuts down normally.

#### Scenario: A tool loads a system library

- **WHEN** the loader selects a system library instead of a required local copy when starting a relocated program
- **THEN** verification rejects the bundle and reports the program, expected path and actual loaded path.

#### Scenario: The host has a copy of a missing file

- **WHEN** a file required at startup is removed from the bundle while a system copy remains accessible
- **THEN** verification fails and identifies the missing bundled file.

### Requirement: The builder protects inputs and published Desktop tool bundles

The builder SHALL check cached, downloaded and repository files against recorded checksums before use. It rejects unsafe extraction paths, file collisions and executables for the wrong architecture. Preparation and replacement failures SHALL leave repository inputs and previously published Desktop tool bundles untouched. An incomplete directory must never count as a successful build.

#### Scenario: A cached archive has the wrong checksum

- **WHEN** a cached archive differs from its recorded checksum
- **THEN** the builder rejects it before extraction and leaves the recorded checksum unchanged.

#### Scenario: The builder cannot report publication

- **WHEN** writing the completion report fails after replacing the target directories
- **THEN** the command keeps all newly published targets and exits successfully.

#### Scenario: An archive entry escapes the staging directory

- **WHEN** an archive path or link would cause a write outside staging
- **THEN** preparation fails without writing to that path or changing the previous output.

#### Scenario: A client targets another processor

- **WHEN** an arm64 executable replaces an x64 client under the correct filename
- **THEN** verification rejects the Desktop tool bundle and names the incompatible component.

### Requirement: Desktop tool bundles include third-party redistribution materials

Each Desktop tool bundle SHALL include the applicable license texts, third-party notices and required source access information for the exact programs and libraries distributed. Verification must check these materials in the finished bundle.

#### Scenario: A required notice is lost during copying

- **WHEN** a client, server or runtime dependency is present without its required notice
- **THEN** verification fails and names both the component and the missing material.

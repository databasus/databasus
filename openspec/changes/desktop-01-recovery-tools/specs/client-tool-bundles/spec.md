## MODIFIED Requirements

### Requirement: The builder prepares a complete Desktop tool bundle for each target

The builder SHALL produce a separate relocatable Desktop tool bundle for Windows x64, Linux x64 and Linux arm64. Each bundle includes all Desktop logical backup and restore clients, PostgreSQL 17 with initialization, control, server, control-data inspection and emergency WAL reset commands, and both Linux SQLite readers for use over SSH. Only the internal PostgreSQL 17 server may include its matching reset utility. All other physical backup and WAL programs are excluded throughout the distribution. Separately distributed programs and libraries must be prebuilt. Databasus binaries may be compiled with their pinned Go dependencies.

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
- **THEN** preparation fails and names the component and target without compiling it or substituting a host installation.

#### Scenario: A download stops partway through the response

- **WHEN** the server interrupts an archive response before the download completes
- **THEN** preparation identifies the component and target and discards the partial download.

#### Scenario: An archive download redirects to an unsafe destination

- **WHEN** a vendor download redirects to a non-HTTPS URL or one containing credentials
- **THEN** the builder rejects it before contacting that destination, even if a later redirect would return to HTTPS
- **AND** the error identifies the target and component without revealing credentials.

#### Scenario: An offline input contains a forbidden executable
- **WHEN** a local input contains a physical backup utility or an extra WAL program even with matching checksums
- **THEN** exclude it from publication or refuse the build while preserving the previous bundle.
#### Scenario: Check relocated emergency utilities
- **WHEN** verifying the relocated internal server
- **THEN** both packaged inspection and reset utilities must run and report PostgreSQL 17 without resetting the cluster
- **AND** reject either missing, unexecutable or wrong-major program even when client probes and ordinary restart pass

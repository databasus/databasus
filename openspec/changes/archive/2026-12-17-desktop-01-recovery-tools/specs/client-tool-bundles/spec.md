## MODIFIED Requirements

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
- **THEN** all three target directories contain only the application tool bundle, without a verification program or reference manifest
- **AND** the build uses the checkout without consulting package records or vendor archives, changing tracked inputs, launching target programs or requiring a relocation check.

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

## REMOVED Requirements

### Requirement: Desktop tool bundles include third-party redistribution materials

**Reason**: License preparation is deferred to a separate change. The tool bundles are for development and testing only.

**Migration**: Before distributing binaries, supply the required licenses, notices and source access for the shipped components.

# Desktop dependency maintenance requirements

## ADDED Requirements

### Requirement: The shared upgrade guide covers Desktop dependencies

The dependency upgrade guide SHALL cover all three Desktop targets. It includes prebuilt internal servers, logical backup clients, runtime dependencies, any required preparation images and redistribution materials. It identifies authoritative records and explains how to check releases, coordinate and pin versions and verify relocated bundles. It distinguishes system prerequisites from distributed files.

#### Scenario: Applying a PostgreSQL 17 patch to the internal server

- **WHEN** a maintainer updates the internal PostgreSQL 17 server to the next patch
- **THEN** the guide identifies shared client files, each target's server distribution, runtime dependencies, licenses, source materials and required restart checks.

#### Scenario: A vendor independently updates a shared dependency

- **WHEN** a vendor replaces a runtime component required by multiple tools
- **THEN** the guide helps the maintainer identify all affected targets, verify provenance, update integrity records and repeat relocation checks.

### Requirement: Offline verification covers Desktop preparation records

Without network, cache or built bundles, the verifier SHALL check local files, required clients and servers, declared package architectures, credential-free HTTPS, exact versions and checksum consistency. It SHALL distinguish local checks from downloads and target execution. Assembly checks archive layouts, library coverage and redistribution materials against the actual files.

#### Scenario: A server record is missing for one architecture

- **WHEN** the Linux arm64 server record is missing and the x64 record is valid
- **THEN** offline verification fails and identifies the affected target and missing component.

#### Scenario: A required client line disappears from all archive records

- **WHEN** a required client line is absent from both Linux inventories, the corresponding local files and the Windows ZIP records
- **THEN** offline verification identifies the missing line using a backend command inventory independent of those records
- **AND** the offline check runs without invoking Go.

#### Scenario: Two records conflict

- **WHEN** a Desktop reference conflicts with the recorded version or checksum of the same vendor file
- **THEN** verification fails and identifies both conflicting records without modifying them
- **AND** for conflicting checksums of a Windows ZIP, the report names the archive and both line numbers in `windows-clients.txt`.

#### Scenario: A private library and its record are both missing

- **WHEN** either Linux target lacks both the file and the declaration of MySQL 26's private `libssl.so.3` or `libcrypto.so.3`
- **THEN** offline verification fails and identifies the target, client and missing library, even when the shared Linux runtime supplies that library.

#### Scenario: A fresh checkout has no download cache

- **WHEN** a maintainer checks complete and valid records before downloading Desktop archives
- **THEN** the command validates local data without downloading archives or claiming successful tool execution.

### Requirement: Desktop releases agree across operating systems

Offline verification SHALL require the same upstream release across targets for each shared database client line and the internal server. Documented OS-specific package revisions of the same upstream release are allowed. Existing architecture checks within each build family remain in force.

#### Scenario: Separate archives contain different releases of one component

- **WHEN** Windows and Linux records for one client line specify different upstream releases, such as MariaDB 12.3.3 and 12.3.4
- **THEN** offline verification exits nonzero and reports the component, both targets and both releases even if each archive record is valid in isolation.

#### Scenario: Platform builds share an upstream release

- **WHEN** all targets use one verified upstream release with documented OS-specific package identifiers
- **THEN** offline verification accepts those identifiers and checks the hashes and build families according to each platform's rules.

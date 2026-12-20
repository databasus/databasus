## MODIFIED Requirements

### Requirement: Local verification checks known declarations without network access

One offline command SHALL check known declarations from the root and application subdirectories. Database client files and Desktop source records are outside its scope. Check exact tool pins, locks, action commits, image digests, and coordinated versions. Reject missing platform records, malformed or conflicting pins and invalid inventories with actionable errors and a nonzero exit. Never hash local tools, install, download, query services or modify files or the index.

#### Scenario: Local verification runs from a subdirectory

- **WHEN** the command runs from an application subdirectory without network access and with its normal runtime available
- **THEN** it checks the same known declarations as a root invocation and leaves the working tree and index unchanged

#### Scenario: A browser version disagrees with its image

- **WHEN** a known package, runtime or browser-image declaration conflicts with its related pins
- **THEN** verification fails and identifies the conflicting declarations

#### Scenario: A local vendored client changes

- **WHEN** a local client file changes or disappears
- **THEN** offline verification reads the declarations without scanning the tool directory. A missing command can fail during copying or execution.

#### Scenario: A new dependency surface is introduced

- **WHEN** an update introduces a dependency outside the command's documented scope
- **THEN** the updater reviews it and extends the focused checks where appropriate
- **AND** a successful run over known declarations is not described as proof of universal dependency discovery

### Requirement: Direct downloads are verified before consumption

The person or agent updating database tools SHALL download the inputs, check each new or cached file against its reviewed checksum before extraction and review available publisher signatures. Use official sources and preserve release identities and URLs. A local digest alone cannot authenticate a publisher. Preserve existing vendor equality requirements. Database tool scripts and CI SHALL trust prepared files without checksum comparisons. Other standalone binary downloads SHALL still verify the recorded checksum before extraction, installation or execution.

#### Scenario: A release archive is replaced

- **WHEN** a new or cached database tool archive differs from the expected checksum
- **THEN** the updater stops before extraction without replacing the expected digest.

#### Scenario: A standalone extension differs from its pin

- **WHEN** a downloaded extension differs from its recorded checksum
- **THEN** installation fails before consuming the replacement.

### Requirement: Related client inputs stay coordinated across architectures

The person or agent updating clients SHALL keep sibling tools and supported architectures on the same release and build family and retain executable permissions. Client records SHALL cover shipped executables and private libraries. Document historical architecture exceptions explicitly.

#### Scenario: Only one supported architecture is refreshed

- **WHEN** the recorded client builds disagree between supported architectures
- **THEN** the maintainer resolves the conflicting releases or build families before replacing any files.

### Requirement: Desktop releases agree across operating systems

The maintainer SHALL select the same upstream release across targets for each shared database client line and the internal server. Documented OS-specific package revisions of the same upstream release are allowed.

#### Scenario: Separate archives contain different releases of one component

- **WHEN** Windows and Linux records for one client line specify different upstream releases, such as MariaDB 12.3.3 and 12.3.4
- **THEN** the maintainer reports the component, both targets and both releases and stops before installing the tools.

#### Scenario: Platform builds share an upstream release

- **WHEN** all targets use one verified upstream release with documented OS-specific package identifiers
- **THEN** the maintainer accepts the platform revisions and checks each platform's archive records and build families.

### Requirement: The shared upgrade guide covers Desktop dependencies

The guide SHALL identify the client, server, runtime and source records for all three targets. It distinguishes system prerequisites from distributed files and explains how to select coordinated releases, prepare verified inputs and build without a standalone relocation check.

#### Scenario: Applying a PostgreSQL 17 patch to the internal server

- **WHEN** the internal server is updated
- **THEN** the guide identifies each platform's server package, shared clients, runtime dependencies and sources.

#### Scenario: A vendor independently updates a shared dependency

- **WHEN** a shared runtime component changes
- **THEN** the guide identifies affected targets, provenance checks, records to update and the common build command.

## REMOVED Requirements

### Requirement: Offline verification covers Desktop preparation records

**Reason**: The shared dependency checker no longer owns Desktop preparation or vendor files.

**Migration**: Run `mise run desktop:build`. The maintainer reviews vendor sources when updating the tools.

# Dependency Maintenance Specification

## Purpose

Defines a maintainer-led dependency upgrade procedure and bounded automated checks for known pins and required platform records.

## Requirements

### Requirement: Maintainers have one upgrade procedure

The repository SHALL provide a guide usable by people and agents covering application and website packages, development tools, test dependencies, workflow actions, container inputs, database clients and verification extensions. It SHALL identify authoritative manifests and official sources, explain release selection and coordinated changes, require a reviewable plan before implementation, and describe functional checks and the final report. The updater SHALL review release notes, compatibility, security and end-of-life status, including newly introduced dependency surfaces. Host prerequisites, first-party images and intentionally historical fixtures SHALL be distinguished from current third-party inputs.

#### Scenario: A runtime version changes

- **WHEN** a maintainer updates a runtime, package manager or verification image
- **THEN** the maintainer checks related versions across the relevant manifests, builds, catalogs and test environments during the update

#### Scenario: An agent prepares an update

- **WHEN** a maintainer asks an agent to update dependencies using the guide
- **THEN** it identifies affected inputs, explains selected versions and compatibility effects, and presents a plan before changing dependencies
- **AND** the procedure does not authorize publication or edits to another contributor's work

### Requirement: Release age is reviewed during update selection

The procedure SHALL use a default waiting period of seven complete days for packages, development tools and actions, and fourteen complete days for images, database clients and standalone verification extensions. Related updates SHALL use the longer applicable period. Native age filters and ordinary automated-update cooldowns SHALL be used where supported. The updater SHALL review official publication information for selected releases, including exact pins and security updates, and report missing age information or a departure from the normal period with its reason. The local verification command SHALL NOT claim to prove the publication age of every selected artifact or transitive dependency.

#### Scenario: An exact pin is not covered by a native age filter

- **WHEN** the updater selects an exact version outside the native filter's coverage
- **THEN** it reviews the release age and records a too-fresh or uncertain selection in the update report
- **AND** the local command does not invent publication-history evidence

#### Scenario: An automated security update bypasses an ordinary cooldown

- **WHEN** a security update is proposed without the ordinary waiting period
- **THEN** the updater reviews its urgency, age and compatibility and explains any departure from the normal period
- **AND** existing vulnerability and functional checks still apply

### Requirement: Package installations use native frozen graphs

Application and development-tool installations SHALL consume their authoritative native locks through frozen or locked installation where supported. Missing or stale locks and downloaded-content integrity failures SHALL fail the corresponding native installation or verification step without silently repairing committed inputs. The local verifier SHALL NOT implement a separate dependency resolver, transitive graph interpreter or isolated package-installation service.

#### Scenario: A manifest changes without its lock

- **WHEN** a changed manifest is inconsistent with its native lock
- **THEN** the native frozen installation fails rather than selecting a new graph during CI

#### Scenario: A downloaded package has changed

- **WHEN** package content does not match its native recorded integrity
- **THEN** the native installation or verification step fails without replacing the expected integrity value

### Requirement: Local verification checks known declarations without network access

One offline command SHALL check mise tool pins and locks, static single-line workflow tool lists, action commits and image digests from the root and application subdirectories. Reject missing platform records, malformed pins and undeclared tools with actionable errors and a nonzero exit. Never hash local tools, install, download, query services or modify files or the index.

#### Scenario: Local verification runs from a subdirectory

- **WHEN** the command runs from an application subdirectory without network access and with its normal runtime available
- **THEN** it checks the same known declarations as a root invocation and leaves the working tree and index unchanged

#### Scenario: A workflow requests an undeclared tool

- **WHEN** a workflow requests an unknown mise tool or a version outside its declarations
- **THEN** verification fails and identifies the workflow and tool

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

### Requirement: Verification reports its actual guarantees

The command SHALL identify its checked scope and independently detectable failures, return nonzero for any required local check it cannot complete, and keep credentials out of diagnostics. Success SHALL describe only the configured local checks. The guide SHALL explain that release-age judgment, dependency discovery and upstream review also depend on the updater, and that added OS packages remain subject to distribution repository changes. Functional, compatibility, vulnerability and secret checks SHALL remain separate requirements.

#### Scenario: Local verification passes

- **WHEN** all configured local checks pass
- **THEN** the command reports that result without claiming universal publication-age enforcement, publisher safety, successful application tests or complete image reproducibility

### Requirement: The shared upgrade guide covers Desktop dependencies

The guide SHALL identify the client, server, runtime and source records for all three targets. It distinguishes system prerequisites from distributed files and explains how to select coordinated releases, prepare verified inputs and build without a standalone relocation check.

#### Scenario: Applying a PostgreSQL 17 patch to the internal server

- **WHEN** the internal server is updated
- **THEN** the guide identifies each platform's server package, shared clients, runtime dependencies and sources.

#### Scenario: A vendor independently updates a shared dependency

- **WHEN** a shared runtime component changes
- **THEN** the guide identifies affected targets, provenance checks, records to update and the common build command.

### Requirement: Desktop releases agree across operating systems

The maintainer SHALL select the same upstream release across targets for each shared database client line and the internal server. Documented OS-specific package revisions of the same upstream release are allowed.

#### Scenario: Separate archives contain different releases of one component

- **WHEN** Windows and Linux records for one client line specify different upstream releases, such as MariaDB 12.3.3 and 12.3.4
- **THEN** the maintainer reports the component, both targets and both releases and stops before installing the tools.

#### Scenario: Platform builds share an upstream release

- **WHEN** all targets use one verified upstream release with documented OS-specific package identifiers
- **THEN** the maintainer accepts the platform revisions and checks each platform's archive records and build families.

### Requirement: Offline dependency verification covers Windows x64 mise bootstrap

`tools/dependencies/mise-bootstrap.json` SHALL record exact SHA-256 checksums for `linux-x64`, `linux-arm64`, and `windows-x64`. The composite action `./.github/actions/read-mise-bootstrap` SHALL resolve the matching checksum on Linux and Windows runners, and `mise run verify-deps` SHALL reject missing or malformed `windows-x64` bootstrap entries.

#### Scenario: Windows runner resolves mise bootstrap identity

- **WHEN** a Windows x64 CI job invokes `./.github/actions/read-mise-bootstrap`
- **THEN** the action outputs the pinned `mise` version and the `windows-x64` SHA-256 checksum without requiring preinstalled Linux paths

#### Scenario: The Windows mise bootstrap checksum is missing or malformed

- **WHEN** `tools/dependencies/mise-bootstrap.json` omits `windows-x64` or holds a non-hex SHA-256 digest
- **THEN** `mise run verify-deps` fails offline with an actionable error

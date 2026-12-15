# Dependency Maintenance Specification

## Purpose

Defines a maintainer-led dependency upgrade procedure and bounded automated checks for known pins, coordinated versions and local artifact integrity.

## Requirements

### Requirement: Maintainers have one upgrade procedure

The repository SHALL provide a guide usable by people and agents covering application and website packages, development tools, test dependencies, workflow actions, container inputs, database clients and verification extensions. It SHALL identify authoritative manifests and official sources, explain release selection and coordinated changes, require a reviewable plan before implementation, and describe functional checks and the final report. The updater SHALL review release notes, compatibility, security and end-of-life status, including newly introduced dependency surfaces. Host prerequisites, first-party images and intentionally historical fixtures SHALL be distinguished from current third-party inputs.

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

The repository SHALL expose one offline dependency-check command callable from the root and application subdirectories. Its documented scope SHALL consist of known dependency declarations and recorded local artifacts. It SHALL check exact tool pins and required lock presence, full third-party action commit pins, third-party image digests, related version consistency and local vendored-file hashes and executable permissions. It SHALL reject malformed known records, missing required platform records, checksum mismatches and conflicting declarations with actionable diagnostics and a nonzero exit. It SHALL NOT install tools, query publication services, download artifacts or modify source files, locks or the index.

#### Scenario: Local verification runs from a subdirectory

- **WHEN** the command runs from an application subdirectory without network access and with its normal runtime available
- **THEN** it checks the same known declarations and local artifacts as a root invocation and leaves the working tree and index unchanged

#### Scenario: A browser version disagrees with its image

- **WHEN** a known package, runtime or browser-image declaration conflicts with its related pins
- **THEN** verification fails and identifies the conflicting declarations

#### Scenario: A local vendored client changes

- **WHEN** a recorded executable or private library has different bytes or an executable loses its required permission
- **THEN** verification fails and identifies the affected file without rewriting the expected record

#### Scenario: A new dependency surface is introduced

- **WHEN** an update introduces a dependency outside the command's documented scope
- **THEN** the updater reviews it and extends the focused checks where appropriate
- **AND** a successful run over known declarations is not described as proof of universal dependency discovery

### Requirement: Direct downloads are verified before consumption

Client refreshes and standalone binary downloads SHALL verify content against a recorded expected cryptographic checksum before extraction, installation or execution. The updater SHALL obtain checksum information from official sources, review available vendor signatures through standard tools, and preserve source URLs and release identities. A local hash alone SHALL NOT be presented as publisher authentication. A mismatch SHALL fail without automatically replacing the expected digest. Existing source-distribution equality requirements for vendored clients SHALL remain in force.

#### Scenario: A release archive is replaced

- **WHEN** downloaded client or extension bytes differ from the expected checksum
- **THEN** extraction or installation fails without accepting the replacement

### Requirement: Related client inputs stay coordinated across architectures

Client refreshes SHALL keep sibling tools and supported architectures on the same recorded release/build family and retain executable permissions. Known client records SHALL cover shipped executables and private libraries. A documented historical architecture absence SHALL remain explicit and SHALL NOT excuse a missing record on a supported architecture.

#### Scenario: Only one supported architecture is refreshed

- **WHEN** the recorded client builds disagree between supported architectures
- **THEN** local verification rejects the partial refresh

### Requirement: Verification reports its actual guarantees

The command SHALL identify its checked scope and independently detectable failures, return nonzero for any required local check it cannot complete, and keep credentials out of diagnostics. Success SHALL describe only the configured local checks. The guide SHALL explain that release-age judgment, dependency discovery and upstream review also depend on the updater, and that added OS packages remain subject to distribution repository changes. Functional, compatibility, vulnerability and secret checks SHALL remain separate requirements.

#### Scenario: Local verification passes

- **WHEN** all configured local checks pass
- **THEN** the command reports that result without claiming universal publication-age enforcement, publisher safety, successful application tests or complete image reproducibility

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
- **AND** for conflicting checksums of a Windows ZIP, the report names the archive and both line numbers in the Windows client archive inventory.

#### Scenario: A private library and its record are both missing

- **WHEN** either Linux target lacks both the file and the declaration for either of MySQL 26's two private cryptographic libraries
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

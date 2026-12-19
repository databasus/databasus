# Spec Delta

## MODIFIED Requirements

### Requirement: A connection check owns only its probe version

Cleanup SHALL attempt removal only at the written key in the configured prefix and only by an immutable ID confirmed on readback. It SHALL never create markers or delete literal `null` versions, probes verified by key or probes read without a response ID, even after a later failure. Readback SHALL NOT establish bucket history or authorize backup removal. A removal refusal SHALL leave successful verification unchanged.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A writer replaces a probe after verification

- **WHEN** a writer overwrites an unversioned or null version with identical content after readback
- **THEN** cleanup leaves the replacement untouched and the successful test result stands

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker

#### Scenario: Probe removal is unsafe

- **WHEN** a bucket with known version history returns no version ID for a probe
- **THEN** verification fails, cleanup issues no delete request and earlier probes remain untouched

#### Scenario: A probe passes without an exact version

- **WHEN** a probe passes by key or by an ID read without a returned ID
- **THEN** a later listing cannot authorize removal of that probe, even if it shows only one version
- **AND** if the other upload succeeds, fails or is cancelled, cleanup still leaves the unconfirmed version alone and may abort only the known unfinished upload
- **AND** without independent evidence for safe removal, backup cleanup stays pending

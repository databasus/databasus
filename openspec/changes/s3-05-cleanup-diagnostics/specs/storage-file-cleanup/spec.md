# Spec Delta

## MODIFIED Requirements

### Requirement: A connection check owns only its probe version

Cleanup SHALL delete only the exact test key under the configured prefix. It SHALL use the immutable version ID confirmed on readback when available. Otherwise, key-only deletion SHALL require both probes to pass and the same proof of unversioned storage as backup cleanup. Readback alone SHALL NOT establish bucket history or authorize backup removal. Only the verified retention exception in `storages` SHALL permit a refused delete to pass.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A writer replaces a probe after verification

- **WHEN** another writer overwrites the same unique key after successful readback on confirmed unversioned storage
- **THEN** cleanup may delete the replacement because it assumes exclusive use of that test key after readback

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker
- **AND** a suspended bucket's null version remains untouched and cleanup fails

#### Scenario: Probe removal is unsafe

- **WHEN** a bucket with known version history returns no version ID for a probe
- **THEN** verification fails, cleanup issues no delete request and earlier probes remain untouched

#### Scenario: A probe passes without an exact version

- **WHEN** both probes pass by key or without a response ID and discovery confirms unversioned storage
- **THEN** cleanup deletes each test key individually, checking the mode before each delete and after the final listing
- **AND** a later listing alone never authorizes deletion by an unconfirmed version ID

#### Scenario: The other probe fails or is cancelled

- **WHEN** the first probe passed without a confirmed version and the multipart probe fails or is cancelled
- **THEN** no key-only deletion occurs and only the known unfinished upload may be aborted
- **AND** without independent evidence for safe removal, backup cleanup stays pending

## ADDED Requirements

### Requirement: S3 cleanup verifies both probes

After both reads pass, the check SHALL delete confirmed versions directly and run bounded discovery before deleting by key. It SHALL attempt both safe deletes first. Only two ordinary successes or two exact 403s with verified active retention SHALL trigger fresh bounded listings for both probes and the original upload. The check SHALL NOT run whole-file deletion, queue cleanup, abort unrelated uploads, retry writes or bypass protection.

#### Scenario: A delete response already rules out success

- **WHEN** a delete response or the combined results rule out success
- **THEN** the check still attempts any remaining safe deletion within the deadline and fails without inspecting inherited retention or listing for confirmation
- **AND** an accepted delete under verified requested retention produces the lock error even if another cleanup operation fails

#### Scenario: Both version deletes are refused

- **WHEN** neither probe requested a minimum and both confirmed immutable version deletes return 403
- **THEN** the test checks active retention on both exact versions before confirmation listings
- **AND** if either check fails, the test fails without confirmation listings

#### Scenario: The deletion mode is uncertain

- **WHEN** discovery cannot establish unversioned storage for a probe without a confirmed immutable version, or the mode changes during key deletion
- **THEN** the check stops key-only deletion and fails even if the ordinary listing is empty

#### Scenario: Another writer or an unfinished upload shares the prefix

- **WHEN** discovery finds another version, a neighboring key or an unrelated upload
- **THEN** cleanup leaves each untouched and checks only the exact target keys or versions and the original upload

#### Scenario: The completed upload is still listed

- **WHEN** both probes disappear but the multipart probe key and its original upload ID remain listed
- **THEN** the test fails without aborting any upload
- **AND** a different upload ID on the same key cannot by itself prevent confirmation or authorize an abort

#### Scenario: An acknowledged deletion leaves a probe

- **WHEN** deletion returns 204 but a fresh complete inventory still contains the test key on unversioned storage or the targeted version on versioned storage
- **THEN** the test fails even if the other probe was removed

#### Scenario: A cleanup request fails

- **WHEN** a cleanup request times out, returns 429 or 503, or discovery returns an incomplete or contradictory page
- **THEN** the test reports that cleanup could not be confirmed without assuming a permission problem

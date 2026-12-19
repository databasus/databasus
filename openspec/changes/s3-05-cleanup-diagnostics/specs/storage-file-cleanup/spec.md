# Spec Delta

## MODIFIED Requirements

### Requirement: A connection check owns only its probe version

Cleanup assumes exclusive use of each fresh test key from write through cleanup. It SHALL target only that key and use the immutable version ID confirmed on readback when available. Key-only deletion SHALL require both reads to pass and the same proof of unversioned storage as backup cleanup. Readback alone SHALL NOT establish bucket history or authorize backup removal. Cleanup SHALL NOT attempt to delete a probe with verified active retention, even if the other probe fails.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A writer replaces a probe after verification

- **WHEN** another writer overwrites a verified key before cleanup on confirmed unversioned storage
- **THEN** cleanup may delete the replacement because it assumes exclusive use of that key

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check lists only its own run prefix and never removes another run's files or creates a marker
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

#### Scenario: The multipart upload exhausts the connection deadline

- **WHEN** a part times out after the first probe passed with a confirmed immutable version
- **THEN** the check retains a separate bounded opportunity to inspect retention and remove that version if safe
- **AND** cleanup leaves the original multipart timeout visible

## ADDED Requirements

### Requirement: S3 cleanup verifies both probes

After both reads pass, the check SHALL verify protection before deletion. It SHALL delete unprotected versions by confirmed ID and run bounded discovery before deleting by key. Only two successful deletions or two versions with verified active retention SHALL trigger fresh bounded listings for both probes and the original upload. The check SHALL NOT run whole-file deletion, queue cleanup, abort unrelated uploads, retry writes or bypass protection.

#### Scenario: Both probes share each inventory pass

- **WHEN** discovery or confirmation requires listings
- **THEN** each phase scans the run prefix once per required kind of listing, following all pages for both probes together
- **AND** confirmation starts fresh after deletion or verified protection and never reuses discovery results
- **AND** a key-only target requires object listings and an exact version requires version listings for confirmation, with one shared unfinished upload listing even when both kinds of targets occur

#### Scenario: A delete response already rules out success

- **WHEN** a delete response or the combined results rule out success
- **THEN** the check still attempts any remaining safe deletion within the deadline and fails without listing for confirmation
- **AND** a refused deletion never counts as proof of protection

#### Scenario: Both probes have verified protection

- **WHEN** both exact versions have verified active retention, whether requested or inherited
- **THEN** the check sends no delete requests and confirms that both versions remain and the original multipart upload is absent
- **AND** a missing version fails the check even if a newer version of the same key is protected

#### Scenario: The deletion mode is uncertain

- **WHEN** discovery cannot establish unversioned storage for a probe without a confirmed immutable version, or the mode changes during key deletion
- **THEN** the check stops key-only deletion and fails even if the ordinary listing is empty

#### Scenario: Another writer or an unfinished upload shares the prefix

- **WHEN** a listing under the run prefix includes another version, a neighboring key or an unrelated upload
- **THEN** cleanup leaves each untouched and checks only the two exact target keys or versions and the original multipart key and upload ID
- **AND** the shared prefix alone never authorizes deletion or abort

#### Scenario: The completed upload is still listed

- **WHEN** both probes disappear but the multipart probe key and its original upload ID remain listed
- **THEN** the test fails without aborting any upload
- **AND** a different upload ID on the same key cannot by itself prevent confirmation or authorize an abort

#### Scenario: An acknowledged deletion leaves a probe

- **WHEN** deletion returns 204 but a fresh complete inventory still contains the test key on unversioned storage or the targeted version on versioned storage
- **THEN** the test fails even if the other probe was removed

#### Scenario: A cleanup request fails

- **GIVEN** both probe reads passed
- **WHEN** a timeout, a 429 or 503 response, or an incomplete or contradictory discovery page prevents confirmation of the required cleanup outcome
- **THEN** the test reports that cleanup could not be confirmed without assuming a permission problem
- **AND** without a requested minimum, a failed retention lookup alone does not prevent success if removal is confirmed

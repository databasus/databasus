# Spec Delta

## MODIFIED Requirements

### Requirement: A connection check owns only its probe version

Cleanup assumes exclusive use of each fresh test key from write through cleanup. It SHALL target only that key and use the immutable version ID confirmed on readback when available. Key-only deletion SHALL require both reads to pass and confirmation that the bucket is unversioned. Readback alone SHALL NOT establish bucket history or authorize backup removal. Cleanup SHALL NOT attempt to delete a probe with verified active retention, even if the other probe fails.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A writer replaces a probe after verification

- **WHEN** another writer overwrites a verified key before cleanup on confirmed unversioned storage
- **THEN** cleanup may delete the replacement because it assumes exclusive use of that key

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** any listing stays within its own run prefix and neither check removes another run's files or creates a marker
- **AND** a suspended bucket's null version remains untouched and cleanup fails

#### Scenario: Probe removal is unsafe

- **WHEN** a bucket with known version history returns no version ID for a probe
- **THEN** verification fails, cleanup issues no delete request and earlier probes remain untouched

#### Scenario: A probe passes without an exact version

- **WHEN** both probes pass by key or without a response ID and the bucket is confirmed unversioned
- **THEN** cleanup deletes each test key individually, checking the mode only once before the pair during cleanup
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

After both reads pass, the check SHALL verify protection before deletion. It SHALL delete unprotected versions by confirmed ID or both keys on confirmed unversioned storage. Only two successful deletions SHALL trigger a fresh bounded listing. The check SHALL NOT run whole-file deletion, queue cleanup, retry writes or bypass protection.

#### Scenario: Both probes share one final listing

- **WHEN** both deletions succeed
- **THEN** the test requests one page under the run prefix, listing objects for key deletes or versions for exact targets
- **AND** it never lists before deletion or checks unfinished uploads after completion

#### Scenario: Only one probe has a confirmed immutable version

- **WHEN** both reads pass but only one confirms an immutable version
- **THEN** the test fails without listing or deleting by key
- **AND** it attempts removal of only the confirmed version unless that version has verified active retention

#### Scenario: A delete response already rules out success

- **WHEN** a delete response or the combined results rule out success
- **THEN** the check still attempts any remaining safe deletion within the deadline and fails without listing for confirmation
- **AND** a refused deletion never counts as proof of protection
- **AND** a marker or unexpected version in the first key deletion response stops the second delete

#### Scenario: Both probes have verified protection

- **WHEN** both exact versions have verified active retention, whether requested or inherited
- **THEN** the test succeeds without deleting either version or listing the prefix

#### Scenario: The deletion mode is uncertain

- **WHEN** inspection cannot establish unversioned storage before the pair of key deletes
- **THEN** the test fails without deleting either key

#### Scenario: A key delete signals a versioning change

- **WHEN** either key deletion returns a marker or an unexpected version
- **THEN** the test fails immediately without another delete or confirmation request

#### Scenario: The run prefix is not confirmed empty

- **WHEN** the page is truncated or contains any object, version or delete marker
- **THEN** the test fails without requesting another page or deleting any listed entry

#### Scenario: A cleanup request fails

- **GIVEN** both probe reads passed
- **WHEN** a timeout, a 429 or 503 response, or an incomplete or contradictory listing page prevents confirmation of the required cleanup outcome
- **THEN** the test reports that cleanup could not be confirmed without assuming a permission problem
- **AND** without a requested minimum, a failed retention lookup alone does not prevent success if removal is confirmed

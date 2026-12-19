# Spec Delta

## MODIFIED Requirements

### Requirement: A connection check owns only its probe version

Cleanup SHALL delete only the exact test key under the configured prefix. It SHALL use the immutable version ID confirmed on readback when available. Otherwise, key-only deletion SHALL require both probes to pass and the same proof of unversioned storage as backup cleanup. Readback alone SHALL NOT establish bucket history or authorize backup removal. A removal refusal SHALL leave successful verification unchanged.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A writer replaces a probe after verification

- **WHEN** another writer overwrites the same unique key after successful readback on confirmed unversioned storage
- **THEN** cleanup may delete the current object at that key without another ownership check

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker
- **AND** a suspended bucket's null version remains untouched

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

### Requirement: S3 cleanup diagnostics stay within the verified probes

After both probes pass, the check SHALL delete confirmed versions directly and run bounded discovery before deleting by key. It SHALL run fresh bounded discovery after each attempt, including refusals. VERIFIED SHALL require confirmed removal of both probes and absence of the original multipart upload. The check SHALL NOT run unrestricted backup deletion, abort unrelated uploads, retry writes or bypass protection.

#### Scenario: The deletion mode is uncertain

- **WHEN** discovery cannot establish unversioned storage for a probe without a confirmed immutable version, or the mode changes during key deletion
- **THEN** the check stops key-only deletion and reports UNVERIFIED unless an independent denial takes priority
- **AND** an empty ordinary listing alone cannot prove removal

#### Scenario: Another writer or an unfinished upload shares the prefix

- **WHEN** discovery finds a second version, a neighboring key or a multipart upload
- **THEN** cleanup leaves other versions, neighboring keys and unrelated uploads untouched

#### Scenario: The completed upload is still listed

- **WHEN** both probes disappear but the multipart probe key and its original upload ID remain listed
- **THEN** absent an independent denial the check returns connected UNVERIFIED and does not abort any upload
- **AND** a different upload ID on the same key cannot by itself prevent confirmation or authorize an abort

#### Scenario: An acknowledged deletion leaves a probe

- **WHEN** deletion returns 204 but a fresh complete inventory still contains the test key on unversioned storage or the targeted version on versioned storage
- **THEN** absent an independent denial, saved and draft checks return UNVERIFIED with `isConnected=true`

#### Scenario: A check times out

- **WHEN** readback succeeded, there was no independent denial and a cleanup call times out or returns an unexpected response
- **THEN** the result identifies incomplete cleanup without repeating either upload or recording a backup deletion request

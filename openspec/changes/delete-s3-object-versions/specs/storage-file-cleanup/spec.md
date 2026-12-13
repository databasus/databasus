# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup permanently removes owned versions

After whole-file clearance S3 cleanup SHALL remove every version and delete marker for each owned key, including null versions, whether versioning is enabled or suspended and regardless of Object Lock settings. A key-only delete SHALL be permitted only on confirmed unversioned storage. Success SHALL require confirmation that no owned data, markers or unfinished uploads remain.

#### Scenario: An older backup is hidden behind a marker

- **WHEN** a queued backup has a null version, newer versions and delete markers spanning multiple result pages
- **THEN** cleanup removes them all by version and confirms an empty result across every page

#### Scenario: Versioning was suspended

- **WHEN** a bucket has old version IDs and a replacement null version
- **THEN** cleanup removes both without adding a marker

#### Scenario: An unversioned service

- **WHEN** the service has no versioning and confirms ordinary deletion
- **THEN** the complete file disappears without requiring version operations

### Requirement: S3 cleanup stays inside the requested file

Deletion SHALL cover only the requested base key, its own manifest, exact numbered chunks and their unfinished uploads in the configured prefix. It SHALL NOT trust arbitrary paths from a manifest, remove other backups, sweep unrelated history, remove legacy metadata or bypass retention.

#### Scenario: Interrupted chunked upload

- **WHEN** an absent manifest leaves hidden chunks and an unfinished upload alongside a similarly named backup
- **THEN** only the requested file's chunks, markers and unfinished uploads disappear
- **AND** the neighboring backup and legacy metadata remain unchanged

#### Scenario: A version is protected

- **WHEN** a version is still locked and the credential could bypass that lock
- **THEN** cleanup never requests a bypass and keeps the file pending

### Requirement: Uncertain S3 deletion stays pending

A failed, denied, ambiguous or incomplete lookup SHALL NOT establish that versioning is absent. Any unconfirmed removal SHALL stay retryable across restarts. Cleanup SHALL NOT substitute a key-only delete for an unsuccessful version operation.

#### Scenario: A batch succeeds only in part

- **WHEN** the service accepts a batch but refuses a version or verification finds residual state
- **THEN** the obligation stays pending with a sanitized cause
- **AND** a later pass can finish without recreating already removed versions or markers

#### Scenario: Version access is unavailable

- **WHEN** neither bucket inspection nor a trustworthy version inventory establishes a safe deletion path
- **THEN** cleanup leaves the request pending and issues no key-only delete

#### Scenario: An upgrade finds outstanding work

- **WHEN** the first cleanup pass after an upgrade processes an existing obligation
- **THEN** the same permanent removal rules apply without discovering or deleting unrelated orphan keys

#### Scenario: Version listing is sufficient

- **WHEN** bucket inspection is denied but a complete version inventory identifies the owned versions
- **THEN** cleanup removes those versions by ID and verifies absence

#### Scenario: A crash occurs after the final deletion

- **WHEN** bucket inspection remains denied but the retry confirms a complete empty version inventory and no unfinished uploads for the file
- **THEN** the obligation completes without another delete request

### Requirement: S3 cleanup verifies the entire file before removal

Before deleting any committed object, including during cancellation, cleanup SHALL check all owned versions for protection. A lock, hold or incomplete check SHALL defer the whole file. Incomplete multipart sessions can still be aborted. Discovery and final verification SHALL resume across timeouts without treating a partial listing as complete.

#### Scenario: Only the last page contains a protected version

- **WHEN** a cancellation or scheduled cleanup finds an unlocked first chunk and a held or unverified version on the last page
- **THEN** no committed version or marker is deleted before all checks permit removal

#### Scenario: Matching a prefix takes several attempts

- **WHEN** unrelated keys consume more than one attempt during discovery and final verification
- **THEN** subsequent attempts resume scanning, leave unrelated keys untouched and finish only after complete verified absence

### Requirement: A connection check owns only its probe version

Every probe SHALL use a unique key inside the configured prefix. It SHALL remove only the version returned by its write, or use ordinary deletion on confirmed unversioned storage. A successful write and read check SHALL still succeed when removal is denied or unsafe.

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker

#### Scenario: No reliable version identity

- **WHEN** a probe has no returned version ID and versioning cannot be ruled out or explicit protection was requested
- **THEN** verification fails and no removal is attempted
- **AND** only a confirmed unversioned destination without requested protection permits a key-only read

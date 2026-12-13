# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup permanently removes owned versions

After whole-file clearance, S3 cleanup SHALL remove all owned data versions, including null versions in enabled or suspended buckets. It SHALL remove delete markers only after a fresh complete listing confirms no owned data versions remain. Only confirmed unversioned storage permits key-only deletion. Success SHALL require confirmation that no owned data, markers or unfinished uploads remain.

#### Scenario: An older backup is hidden behind a marker

- **WHEN** a queued backup has a null version, newer versions and delete markers spanning multiple result pages
- **THEN** cleanup removes them all by version and confirms an empty result across every page

#### Scenario: A hidden version survives a partial deletion

- **WHEN** a batch removes some versions but leaves a data version behind a delete marker
- **THEN** cleanup keeps the marker and an ordinary read still reports the key as absent
- **AND** a retry removes the marker only after confirming the data is gone

#### Scenario: Versioning was suspended

- **WHEN** a bucket has old version IDs and a replacement null version
- **THEN** cleanup removes both without adding a marker

#### Scenario: An unversioned service

- **WHEN** the service has no versioning and confirms ordinary deletion
- **THEN** the complete file disappears without requiring version operations

#### Scenario: Versioning changes during ordinary deletion

- **WHEN** versioning becomes enabled before a key-only delete and an ordinary listing hides the surviving version
- **THEN** cleanup keeps the request pending and starts a fresh version scan before deleting anything else
- **AND** completion requires verified absence of the hidden version and its marker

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
Cleanup SHALL reconfirm unversioned status after the final ordinary listing before accepting it as proof of absence.

#### Scenario: Pagination cannot prove absence

- **WHEN** a listing repeats identity or continuation fields, omits a valid truncation flag or reports a final page with a continuation
- **THEN** the request stays pending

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

### Requirement: Interrupted S3 writes attempt immediate guarded cleanup

An interrupted write SHALL immediately attempt to abort its active multipart upload. After a failed chunked write it SHALL immediately attempt the same version-aware cleanup, including whole-file protection checks. The existing deletion request SHALL cover those objects and any unfinished uploads after the write ends.

#### Scenario: Immediate removal succeeds

- **WHEN** a chunked upload is canceled after a committed chunk and cleanup is permitted
- **THEN** no owned versions, markers or uploads remain when the write reports cancellation

#### Scenario: Cancellation after a chunk was committed

- **WHEN** a write is canceled during the next chunk and immediate cleanup fails
- **THEN** the write reports cancellation without deleting the committed chunk
- **AND** queued cleanup aborts the remaining upload and removes the chunk once protection permits

### Requirement: S3 cleanup verifies the entire file before removal

Before deleting any committed object, cleanup SHALL check all owned data versions for protection. A lock, hold or incomplete check SHALL defer the whole file. Incomplete multipart sessions can still be aborted. Discovery and verification SHALL resume across timeouts and restarts without treating a partial listing as complete. Each attempt that deletes committed objects SHALL complete the whole file’s protection checks in that attempt.

#### Scenario: Only the last page contains a protected version

- **WHEN** cleanup finds an unlocked first chunk and a held or unverified version on the last page
- **THEN** no committed version or marker is deleted before all checks permit removal

#### Scenario: A version has only one protection policy

- **WHEN** the service explicitly reports that one policy is unset but a hold or retention period still applies
- **THEN** the whole file remains pending until the other policy permits removal

#### Scenario: Protection checks time out

- **WHEN** an attempt ends before all owned data versions have been checked for protection
- **THEN** cleanup leaves every committed object intact and keeps the request pending
- **AND** each retry checks protection from the first version, even if this repeatedly delays cleanup
- **AND** once a complete check succeeds in one attempt, cleanup can remove the file

#### Scenario: Matching a prefix takes several attempts

- **WHEN** unrelated keys consume more than one attempt during discovery and final verification
- **THEN** subsequent attempts resume scanning, leave unrelated keys untouched and finish only after complete verified absence

### Requirement: Only the current S3 inventory authorizes removal

If a continuation becomes invalid, the inventory changes or the deletion mode changes, cleanup SHALL discard saved progress and prior clearance. It SHALL scan from the beginning and check the replacement inventory before any further committed deletion.

#### Scenario: A previously checked chunk acquires a hold

- **WHEN** a hold appears on an already checked version during an interrupted protection recheck
- **THEN** cleanup refreshes prior protection results and leaves all committed chunks untouched

#### Scenario: Inspection temporarily fails before deletion

- **WHEN** ordinary mode cannot be reconfirmed before any delete and no version history is known
- **THEN** cleanup defers removal and can resume ordinary deletion once inspection confirms it is safe

#### Scenario: Inspection becomes unavailable after ordinary discovery starts

- **WHEN** a worker resumes an ordinary inventory before any deletion and bucket inspection is denied
- **THEN** it discards that inventory and attempts fresh version discovery
- **AND** if version listing is unavailable and no version history is known, later confirmation of unversioned storage permits ordinary cleanup

#### Scenario: Final inspection returns a temporary refusal

- **WHEN** the server returns HTTP 403 or 503 during final confirmation of an acknowledged ordinary deletion
- **THEN** the request stays pending and can finish after fresh ordinary discovery and confirmation when inspection recovers

#### Scenario: Final confirmation is interrupted

- **WHEN** inspection times out during final confirmation after a key-only deletion
- **THEN** the next claim requires a version listing even if inspection reports stale unversioned status

#### Scenario: A bucket reports stale configuration after a failed version deletion

- **WHEN** a prior scan identified versions or markers and deletion failed
- **THEN** a later unversioned response cannot authorize ordinary deletion or ordinary proof of absence

#### Scenario: Permission returns on unversioned storage

- **WHEN** S3 explicitly refuses an ordinary batch and delete permission is later restored
- **THEN** a fresh scan on confirmed unversioned storage permits retry without version operations

#### Scenario: A worker restarts after acknowledging a batch

- **WHEN** cleanup stops after acknowledging a batch but before the next batch or verification
- **THEN** the next worker rediscovers remaining entries before deleting and never replays removed entries from the old scan

#### Scenario: An abort fails or its response is lost

- **WHEN** a worker restarts after an unsuccessful or unconfirmed multipart abort
- **THEN** it rediscovers outstanding uploads and checks protection again before deleting committed data

#### Scenario: The connection drops before an ordinary batch returns

- **WHEN** the server closes the connection after processing an ordinary delete
- **THEN** cleanup does not replay the request and requires a version scan before further removal

#### Scenario: A version disappears during inspection

- **WHEN** legal hold or retention inspection reports NoSuchKey for a saved version
- **THEN** cleanup discards the inventory and confirms absence through a fresh scan

#### Scenario: An ordinary batch has an unknown outcome

- **WHEN** a worker loses the response to an ordinary delete or an interrupted writer discovers a marker but cannot finish its version scan
- **THEN** the next worker SHALL require a fresh version inventory even if bucket inspection still reports unversioned storage

#### Scenario: An ordinary batch creates a delete marker

- **WHEN** an ordinary delete reports a marker or its version ID despite a stale unversioned configuration
- **THEN** cleanup switches to a fresh version scan before issuing any further delete or accepting absence

#### Scenario: Both inventories exceed the claim budget

- **WHEN** each claim can read only one page and both listings have multiple pages
- **THEN** the worker resumes both comparisons and can finish an unchanged inventory
- **AND** a protected version added behind a saved cursor during either comparison blocks committed deletion when the worker revisits the earlier pages

#### Scenario: A claim stops between version and multipart checks

- **WHEN** a claim finishes comparing versions but stops during multipart revalidation and a protected version appears before restart
- **THEN** cleanup compares versions again before deleting committed data or accepting an earlier empty inventory
- **AND** the request remains pending until the replacement inventory is cleared

#### Scenario: A key-only batch partially succeeds

- **WHEN** S3 confirms deletion of one key and denies another in the same batch
- **THEN** the request retains both the acknowledgement and the refusal until retry
- **AND** if bucket inspection is denied after restart, fresh empty version and multipart listings can complete the request without repeating the delete

#### Scenario: An ordinary deletion was acknowledged before a crash

- **WHEN** the worker restarts after acknowledging an ordinary delete, including after final confirmation but before release, and bucket inspection is denied
- **THEN** it can complete the request using fresh, empty version and multipart inventories without another delete
- **AND** a temporary inspection failure alone does not permanently require version operations

#### Scenario: Bucket inspection recovers only briefly

- **WHEN** version listing fails after an acknowledged ordinary delete and the next ordinary verification is interrupted
- **THEN** the worker can still confirm absence from version and multipart listings if inspection is denied again
- **AND** interruption during final confirmation still requires version discovery even when ordinary inspection later returns stale information

#### Scenario: Restart after an apparently complete scan

- **WHEN** the worker stops after checking the inventory but before removing data or completing the request
- **THEN** it lists again, even if the previous result was empty
- **AND** completed protection checks from the prior claim cannot authorize deletion after a new hold

#### Scenario: A saved scan is no longer valid

- **WHEN** a retry encounters an invalid continuation or a changed inventory and the new first page contains a protected version
- **THEN** cleanup starts at the first page and makes no committed deletion until the new inventory is complete and all versions are cleared

### Requirement: A connection check owns only its probe version

After successful verification, cleanup SHALL attempt to remove the probe at its unique key inside the configured prefix by the returned version ID, including literal `null`. Without an ID it SHALL attempt key-only removal only on confirmed unversioned storage without requested protection. A missing ID on potentially versioned storage SHALL fail verification without deletion. A refusal SHALL leave successful verification unchanged.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified unprotected probe is on unversioned storage or its write returned a version ID, including literal `null` on suspended storage, and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker

#### Scenario: Probe removal is unsafe

- **WHEN** a potentially versioned bucket returns no version ID for a probe
- **THEN** verification fails, cleanup issues no delete request and earlier probes remain untouched

# Spec Delta

## ADDED Requirements

### Requirement: Ordinary S3 cleanup works without multi-object delete

After confirming an unversioned bucket and clearing the entire file, Databasus SHALL delete each owned key individually, without requiring batch support. It SHALL preserve progress across attempts, repeat discovery before resuming, and confirm absence of data and unfinished uploads before completion. Versioned and suspended buckets retain version-specific cleanup.

#### Scenario: An unfamiliar service rejects batches

- **WHEN** a confirmed unversioned service accepts individual deletes but rejects batches or reports internal version IDs in batch results
- **THEN** a small file and a multipart file including its manifest are removed without any batch request
- **AND** cancellation leaves no owned upload or chunk and adjacent names remain intact

#### Scenario: A delete creates a marker or loses its reply

- **WHEN** a key-only delete reports a marker, a version identifier or an uncertain outcome
- **THEN** further deletion and completion require fresh version discovery even after restart

#### Scenario: A large backup spans several cleanup attempts

- **WHEN** a worker deletes individual parts after completing discovery
- **THEN** the recovery record for each in-flight delete SHALL stay bounded independently of the number of parts
- **AND** after interruption between requests the worker lists remaining objects again and skips already removed parts

#### Scenario: An upgrade resumes an older request

- **WHEN** an earlier batch left a durable requirement to check versions
- **THEN** the worker keeps that requirement even if ordinary listings are empty
- **AND** requests without such evidence can finish after fresh clearance and verification

#### Scenario: The service refuses one key

- **WHEN** an explicit refusal interrupts an ordinary file after an acknowledged delete
- **THEN** the next attempt checks remaining keys from scratch and can finish once permission returns

#### Scenario: An offline service reproduces the Garage response

- **WHEN** bucket versioning is empty, version listing returns 501 and batch deletion would return both a version ID and a marker ID
- **THEN** the worker removes the file without batch or version requests and releases the obligation
- **AND** another pass performs no further deletion for that file

## MODIFIED Requirements

### Requirement: Only the current S3 inventory authorizes removal

If a continuation becomes invalid, the inventory changes or the deletion mode changes, cleanup SHALL discard saved progress and prior clearance. It SHALL scan from the beginning and check the replacement inventory before any further committed deletion. An ordinary batch denotes the keys cleared together and deleted in separate requests. Older pending batches may contain outcomes from one multi-object response.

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

- **WHEN** S3 explicitly refuses an ordinary delete and delete permission is later restored
- **THEN** a fresh scan on confirmed unversioned storage permits retry without version operations

#### Scenario: A worker restarts after acknowledging a batch

- **WHEN** cleanup stops after acknowledging a deletion but before the next request or verification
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

- **WHEN** S3 confirms deletion of one key and denies the next individual delete, or a legacy checkpoint records both outcomes together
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

#### Scenario: A legacy batch recorded an acknowledgement and a definitive refusal without marker evidence

- **WHEN** the worker restarts with confirmed unversioned storage, restored delete permission and version listing unavailable
- **THEN** it rediscovers and deletes only the remaining key, confirms absence and releases the request without version calls

#### Scenario: A worker inherits a legacy batch checkpoint

- **WHEN** a due request after restart carries unresolved marker evidence from an earlier batch and version listing returns 501
- **THEN** the worker attempts version discovery and records the inspection failure on the pending request
- **AND** no ordinary delete follows and adjacent keys survive

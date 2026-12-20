# storage-file-cleanup Specification

## Purpose
Defines how Databasus publishes backup files and eventually removes every file that belongs to a failed, canceled, interrupted or deleted backup operation.

## Requirements

### Requirement: A stored file is kept only when a transaction claims it

The system SHALL record a pending deletion for a unique file name before sending bytes to storage, and SHALL remove that record only as part of the transaction that publishes the file as part of a backup. Every other outcome after registration SHALL leave the record for cleanup. Throughout these requirements, eventual deletion of local attempts applies to registered files. A crash or failed unlink before registration may leave only an empty entry.

The explicit lost-server recovery procedure in `databasus-recovery` is an exception for copied source-instance obligations and interrupted-operation normalization. It SHALL not replay those stale obligations against surviving storages and SHALL explain the resulting manual-cleanup limitation. This exception SHALL NOT apply to an ordinary restart, upgrade or failed live operation; their cleanup obligations remain durable and retryable.

#### Scenario: File and backup are published together

- **WHEN** storage accepts a file and the owning backup catalog change commits
- **THEN** the system stops tracking the file for deletion
- **AND** the file remains in storage

#### Scenario: Catalog publication fails after upload

- **WHEN** storage accepts a file but the owning catalog transaction fails
- **THEN** the system keeps the catalog change uncommitted
- **AND** it eventually removes the uploaded file

#### Scenario: Application stops during a write

- **WHEN** the application stops after recording a pending deletion but before publishing the file
- **THEN** the record survives the restart
- **AND** the system eventually removes every storage artifact created by that write

#### Scenario: Provider rejects the write

- **WHEN** a provider returns an error partway through a write
- **THEN** the system requests immediate eligibility even if the write was canceled
- **AND** if that update fails, the pending deletion keeps its original deadline
- **AND** the caller receives the provider error

#### Scenario: Publication arrives too late

- **WHEN** a caller tries to publish a file after cleanup has already taken it
- **THEN** the publishing transaction fails instead of committing
- **AND** the backup is not recorded as successful

### Requirement: Catalog removal and deletion requests are atomic

The system SHALL commit the removal or terminal failure of catalog records together with durable deletion requests for all files those records own. For local storage this includes every stored file and every registered unfinished file. A planned name without a stored file or registration SHALL NOT create a deletion request. The system SHALL NOT perform remote storage deletion while holding that catalog transaction open.

The explicit lost-server recovery procedure in `databasus-recovery` is an exception for copied source-instance obligations and interrupted-operation normalization. It SHALL not replay those stale obligations against surviving storages and SHALL explain the resulting manual-cleanup limitation. This exception SHALL NOT apply to an ordinary restart, upgrade or failed live operation; their cleanup obligations remain durable and retryable.

For retention and manual backup deletion, `backup-deletion-protection` SHALL apply before removal. An outage after this check SHALL NOT cancel the cleanup obligation.

#### Scenario: Backup is removed while storage is unavailable

- **WHEN** retention or a user removes a backup while a non-S3 storage provider is unavailable
- **THEN** the catalog removal and its deletion requests commit together
- **AND** the system retries the remote deletion after storage becomes available

#### Scenario: Deletion request cannot be persisted

- **WHEN** the system cannot persist every required deletion request
- **THEN** the related catalog removal or terminal state change rolls back
- **AND** the catalog continues to identify the files that still exist

#### Scenario: A cascade rolls back after part of it succeeded

- **WHEN** a cascading removal fails partway and its transaction rolls back
- **THEN** every catalog record it touched is restored
- **AND** none of the files those records name have been removed from storage

#### Scenario: A database with physical backups is deleted

- **WHEN** database deletion cascades FULL, INCR, WAL, history or manifest catalog rows
- **THEN** the cascade commits exact deletion requests for every stored artifact, every registered unfinished local file and every referenced remote artifact together with removal of the catalog rows
- **AND** a planned local manifest that was never registered creates no obligation
- **AND** a failure to persist them stops the database removal

#### Scenario: Deletion is requested more than once

- **WHEN** deletion of a file with the same storage identifier and file name is requested repeatedly
- **THEN** the system retains one cleanup obligation
- **AND** each request succeeds without creating competing deletions

#### Scenario: S3 cannot confirm protection

- **WHEN** the original S3 destination cannot be reached during a backup deletion check
- **THEN** the backup stays listed and no deletion request is created

### Requirement: A deletion request is always accepted

Requesting deletion of a file SHALL succeed even while its writer is running. Taking a registered file SHALL invalidate the writer's permission to publish it. A local registration that depends on a storage selection SHALL check it atomically with registration. If a removal invalidates an attempt before its file can be taken, the catalog SHALL prevent late publication.

#### Scenario: Deletion is requested during an active write

- **WHEN** a catalog transaction requests deletion while a registered writer is running
- **THEN** the request succeeds and the transaction can commit
- **AND** the file is eventually absent

#### Scenario: A cascading removal meets an in-flight upload

- **WHEN** a cascading catalog removal covers a WAL segment that is uploading at that moment
- **THEN** the removal commits without waiting for the upload to finish
- **AND** the uploaded object is eventually absent

#### Scenario: A write completes after its file was requested for deletion

- **WHEN** a registered write finishes saving after deletion has taken its file
- **THEN** the write reports that the file was taken for deletion and returns no receipt
- **AND** its caller cannot publish that file as part of a backup

#### Scenario: A local registration reaches the selected storage before a switch

- **WHEN** a local writer validates its selection and a concurrent switch wants to remove that storage
- **THEN** the switch waits for the registration transaction to finish without waiting for the stream
- **AND** a committed switch prevents publication to the removed storage and leaves the registered file subject to cleanup
- **AND** a rollback lets the writer continue

#### Scenario: A storage switch commits before local registration

- **WHEN** the selected destination of a physical backup, manifest, WAL, history file or secondary copy has been removed before local registration
- **THEN** the stale writer reads no payload, creates no queue entry and cannot publish
- **AND** it tries to remove any empty file it created and reports the superseded attempt
- **AND** the attempt does not count as a failed write and neither opens nor extends a storage write incident
- **AND** removing and adding the same storage again does not revive the old selection, while a reorder that keeps it remains valid

#### Scenario: Physical history resets without changing storage

- **WHEN** a physical history reset commits before a local writer registers a file from the previous generation and the same storage selection remains
- **THEN** the writer consumes no payload, creates no deletion request, attempts to remove its empty target and cannot publish
- **AND** the superseded attempt does not count as a failed write and neither opens nor extends a storage write incident

#### Scenario: A superseded writer cannot create its target

- **WHEN** a history reset commits before a WAL or history upload tries to create its local file and creation fails
- **THEN** the caller recognizes the obsolete generation even though registration never ran
- **AND** the attempt does not count as a failed write and neither opens nor extends a storage write incident
- **AND** the same destination failure for a current upload counts as a failed write under the normal incident rules

#### Scenario: Removal without a storage switch commits before local registration

- **WHEN** a cascade invalidates an attempt without switching storage, the writer later registers its file and no earlier cleanup scope is identifiable
- **THEN** the catalog rejects late publication even if the save returns a receipt
- **AND** cleanup takes the registered file without assigning a storage switch scope
- **AND** if the caller stops first, the worker still removes the file when its deadline expires

#### Scenario: A switch cannot attribute an unpublished copy

- **WHEN** a registered copy is discarded after the earlier cleanup requests that identified the accepting workspace have drained
- **THEN** cleanup still removes the unclaimed file even if it is absent from that workspace's cleanup count
- **AND** a later transfer never reassigns an existing cleanup scope

### Requirement: Cleanup never removes a file that is still being written or already published

The system SHALL use an immutable, unique object name for each independent write attempt. It SHALL NOT delete a file whose write is still running in the application process, and it SHALL NOT start a write for a file name that already carries a pending deletion. A deletion attempt that has taken a file SHALL invalidate any outstanding permission to publish it, and an attempt that outlived its own timeout SHALL NOT overwrite the result of a newer attempt.

#### Scenario: A long write outlives the cleanup interval

- **WHEN** a write runs for longer than the cleanup worker's scan interval
- **THEN** the worker does not delete that file while the write is running
- **AND** the write completes normally

#### Scenario: Cleanup takes a file that was uploaded but never published

- **WHEN** cleanup takes a file whose upload finished but whose catalog transaction never committed
- **THEN** any later attempt to publish that file fails
- **AND** the file is removed from storage

#### Scenario: A file name already carries a pending deletion

- **WHEN** a write starts for a file name whose deletion was already requested
- **THEN** the write fails without sending bytes to the provider
- **AND** the existing cleanup obligation keeps its own schedule

#### Scenario: An attempt outlives its own timeout

- **WHEN** a deletion attempt finishes after its timeout and the file was already picked up again
- **THEN** the late attempt does not reschedule or overwrite the newer attempt's state

#### Scenario: Cleanup worker stops after remote deletion

- **WHEN** the worker stops after deleting the remote file but before recording completion
- **THEN** a later worker repeats the idempotent deletion
- **AND** the cleanup obligation is removed only after deletion is confirmed

### Requirement: Deletion removes the complete logical file

Every storage provider SHALL treat deletion as removal of all physical state derived from the requested logical file name. Old local staging files in the instance temporary folder are the sole exception. Startup SHALL clean those separately as specified by `local-storage-file-lifecycle`. Missing state SHALL count as success only when the provider confirms that it is absent. Connection, authorization and lookup failures SHALL remain errors, except where a protocol gives one reply for both absence and refusal.

#### Scenario: Provider write leaves partial state

- **WHEN** a write fails after creating a temporary file, partial remote file, staged block, chunk object, manifest or multipart upload
- **THEN** deletion removes every piece derived from the logical file name, except old local staging files handled by the startup sweep

#### Scenario: S3 manifest is missing

- **WHEN** an interrupted chunked S3 write leaves completed chunk objects or incomplete multipart uploads without a manifest
- **THEN** deletion finds and removes only the exact chunks and uploads derived from that logical file name
- **AND** similarly prefixed files remain untouched

#### Scenario: File is already absent

- **WHEN** the provider confirms that every representation of the requested file is missing
- **THEN** deletion succeeds

#### Scenario: Provider lookup fails

- **WHEN** a connection, permission or other lookup error prevents the provider from confirming absence
- **THEN** deletion returns an error
- **AND** the cleanup obligation remains pending

#### Scenario: A protocol cannot separate absence from refusal

- **WHEN** a provider's only reply for a missing file is also its reply for a refused one
- **THEN** deletion treats that reply as absence
- **AND** every other failure the protocol can distinguish is still an error

#### Scenario: An old staging file survives a failed startup sweep

- **WHEN** the worker confirms the local destination is absent but an old staging file remains in the temporary folder
- **THEN** it completes the destination request and the next startup retries temporary cleanup

### Requirement: Failed deletions remain retryable and observable

The system SHALL retry failed deletions with exponential delay, a maximum delay and jitter, grown from the number of deletion attempts alone. It SHALL persist that attempt count, the next attempt time and a sanitized bounded error message. Each worker pass SHALL have a stable job_name and a fresh job_id, and SHALL report how many obligations are pending, how many are overdue and the age of the oldest one. Every deletion attempt it logs SHALL identify the job, storage, file, attempt and next retry without exposing credentials.

Every deletion obligation, including one created by a storage change, SHALL remain retryable until the file is confirmed absent or the user explicitly abandons cleanup by deleting its storage. Five failures or 24 hours SHALL NOT stop retries or remove an obligation. A failed attempt SHALL remain pending, not become a terminal successful or unresolved operation result.

The explicit lost-server recovery procedure in `databasus-recovery` is an exception for copied source-instance obligations and interrupted-operation normalization. It SHALL not replay those stale obligations against surviving storages and SHALL explain the resulting manual-cleanup limitation. This exception SHALL NOT apply to an ordinary restart, upgrade or failed live operation; their cleanup obligations remain durable and retryable.

#### Scenario: Storage outage persists

- **WHEN** repeated ordinary deletion attempts fail because storage is unavailable
- **THEN** each failure remains recorded and retries continue at a bounded cadence

#### Scenario: Storage credentials cannot delete

- **WHEN** a provider rejects ordinary deletion because the configured credentials lack permission
- **THEN** the recorded sanitized error identifies the permission failure and the obligation stays pending

#### Scenario: A file is requested for deletion more than once before any attempt

- **WHEN** several callers request deletion of the same file before the worker attempts it
- **THEN** the file carries one obligation and its first failed attempt waits the base delay because a request is not an attempt

#### Scenario: Storage recovers

- **WHEN** a later deletion attempt succeeds after earlier failures
- **THEN** the remote file is absent and the cleanup obligation is removed

#### Scenario: Provider error contains sensitive material

- **WHEN** a provider returns an error containing credentials or a signed address
- **THEN** persisted state and logs omit the sensitive value

#### Scenario: A deletion attempt is logged

- **WHEN** the worker attempts or reschedules a deletion
- **THEN** its logs retain job_name, job_id, storage_id, file_name, attempt count and next retry time after centralized redaction

#### Scenario: An operator asks what cleanup is outstanding

- **WHEN** cleanup obligations remain
- **THEN** each worker pass reports pending count, overdue count and oldest age, and recorded state identifies the failing storage and file

### Requirement: Deleting a storage reports the files it leaves behind

After the ordinary permission check, a deletion that would remove the last Databasus backup destination SHALL return 409 with code `databasus_backup_in_use` before the checks of database-backup references and cleanup, even if those also block it. A deletion removes the last destination when there were destinations before it and none would remain after it. If there are no destinations at all, this check does not stop the deletion. Otherwise a database backup config or a retained database backup SHALL give 409 with code `in_use`. None of these refusals SHALL change anything, even if the request explicitly abandons cleanup. Retained references also protect these configs and backup records from an accidental cascading deletion. Historical Databasus backup copies do not block deletion either: their reference to the storage is detached and marked unavailable, and the remote files are not erased automatically.

For a storage without other references, the server SHALL check all unresolved file obligations on deletion, including deferred, failed and already claimed ones. Without explicit abandonment of cleanup, unresolved work gives 409 with code `cleanup_pending`. The storage, its keys and the obligations are kept, and the provider receives no deletion calls. A stale earlier read SHALL NOT override this check.

After such a refusal, the interface SHALL explain that cleanup is still running, recommend waiting and warn that deleting now stops automatic cleanup and the remaining files will have to be removed by hand. It offers "Wait" and "Delete anyway". Only an explicit "Delete anyway" confirms the abandonment of cleanup. "Wait" keeps the storage and the cleanup work.

A permitted deletion with `shouldAbandonCleanup=true` SHALL atomically delete the storage without other references and all its unresolved obligations, and answer 204. No final cleanup happens at the provider, and the external bucket or folder is not deleted. A readable audit log SHALL record the abandonment of cleanup, the number of unresolved files and their names up to a fixed limit, without claiming that these files certainly existed or were deleted. A failed transaction keeps the storage and all obligations. A deletion without queued files succeeds without abandonment of cleanup.

An empty local destination awaiting registration SHALL NOT count as pending cleanup for storage or workspace deletion. If deletion commits before registration, the writer SHALL fail without consuming the stream and attempt to remove any empty entry it created. Queue registration and storage deletion SHALL be ordered so that a new obligation either reaches the server's check or cannot be registered for a deleted storage. An attempt already in progress may finish, but its late response SHALL NOT restore a cancelled obligation, cancel the storage deletion or start another attempt for this storage.

#### Scenario: Storage is deleted while backups still reference it

- **WHEN** a user deletes a storage that database-backup records still reference, and this deletion does not remove the last Databasus backup destination, with or without abandonment of cleanup
- **THEN** the response is 409 with code `in_use`, all records and obligations remain, and the request deletes no file

#### Scenario: Storage is deleted while a backup configuration uses it

- **WHEN** a user explicitly abandons cleanup while deleting a storage that a database backup config uses, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 409 with code `in_use`, and the config, the storage and the obligations remain

#### Scenario: Storage row deleted directly in the database

- **WHEN** a storage is deleted directly in the database while a database backup config or a retained database backup references it
- **THEN** the retained references refuse the deletion rather than cascade-erasing the records through which its files are found

#### Scenario: Storage with reachable pending cleanup is deleted

- **WHEN** a storage without other references has unresolved files, and the deletion does not confirm abandonment of cleanup
- **THEN** the response is 409 with code `cleanup_pending`, a warning is offered, nothing changes, and the provider is not called

#### Scenario: User chooses to wait

- **WHEN** the user chooses "Wait" in the cleanup warning
- **THEN** the warning closes without a deletion request with abandonment, and background cleanup continues

#### Scenario: User explicitly deletes during cleanup

- **WHEN** a user with permissions chooses "Delete anyway" for a storage without other references that has queued files
- **THEN** the storage and its obligations are deleted together, the response is 204, and the abandonment of cleanup is recorded in the audit log
- **AND** the request does not finish cleaning up the files and does not delete the external bucket or folder

#### Scenario: Storage with an unreachable provider is deleted

- **WHEN** the provider is unavailable, and the user confirms abandonment of cleanup
- **THEN** the deletion succeeds without waiting for the provider, and the audit records the unresolved work

#### Scenario: A previously empty queue receives work

- **WHEN** an obligation is registered after the client read an empty queue but before its ordinary deletion request is checked
- **THEN** the deletion returns `cleanup_pending` and does not lose the new work

#### Scenario: A worker returns after abandonment

- **WHEN** an attempt claimed at the provider responds after the explicit deletion is committed
- **THEN** it does not restore its queue record and does not schedule another attempt

#### Scenario: Storage deletion fails after removing obligations

- **WHEN** the storage deletion transaction fails after changing its obligations
- **THEN** the storage, the keys, the obligations and the absence of an audit event about a successful abandonment are restored together

#### Scenario: An unused storage has no obligations

- **WHEN** a user deletes a storage without other references and with an empty queue, without confirming abandonment of cleanup
- **THEN** the deletion returns 204 without contacting the provider

#### Scenario: Storage is deleted while a write to it is still running

- **WHEN** a storage without other references has a running write registered in the deletion queue, and the user asks to delete it
- **THEN** a deletion without explicit abandonment of cleanup returns `cleanup_pending` and does not touch the file
- **AND** a deletion with explicit confirmation can delete the storage and its obligations, warning that the files of this write may remain

#### Scenario: Storage or workspace deletion wins before local registration

- **WHEN** a local writer pauses after exclusive creation and an otherwise permitted deletion of the storage or its workspace commits before registration
- **THEN** deletion succeeds without confirmation of cleanup abandonment
- **AND** registration fails, the writer consumes no bytes and returns no receipt, and no new deletion is queued
- **AND** the writer closes and removes its empty file if possible and reports any removal error alongside the registration failure

#### Scenario: Local registration wins before storage or workspace deletion

- **WHEN** registration commits first and the running local write is the only obstacle to ordinary storage or workspace deletion
- **THEN** deletion returns 409 with `cleanup_pending` and leaves the storage, workspace and registered file intact

#### Scenario: Workspace containing such a storage is deleted

- **WHEN** a workspace without databases, without database-backup references and without the last Databasus backup destination is deleted, and one of its storages has unresolved cleanup
- **THEN** the whole deletion returns `cleanup_pending`, without implicitly abandoning the files and without showing a raw constraint error

#### Scenario: Databasus destination and database references both prevent deletion

- **WHEN** an editor deletes the only Databasus backup destination, which has retained database backups and a cleanup queue
- **THEN** the response is 409 with code `databasus_backup_in_use`, no record changes, and the provider is not called
- **AND** after root admin turns off Databasus backups to this storage, it stops being a destination, and the database-backup references still give `in_use` before the cleanup check

#### Scenario: A non-last destination with queued cleanup is deleted

- **WHEN** a user deletes one of several Databasus backup destinations that nothing else references but that has files in the cleanup queue, without abandonment of cleanup
- **THEN** the response is 409 with code `cleanup_pending`, and the storage remains a destination

### Requirement: Cleanup state contains no provider credentials

Durable cleanup state SHALL contain file identity, database/workspace attribution where needed for authorized current-state reads, scheduling data, retry data and sanitized errors only. It SHALL NOT duplicate provider credentials, tokens, private keys, signed addresses or complete provider configuration.

#### Scenario: Cleanup state is inspected at rest

- **WHEN** an operator or database tool reads durable cleanup state
- **THEN** the record contains no provider authentication material or reusable signed address

### Requirement: Every failed backup attempt discards its files

The system SHALL leave the pending deletion in place for every file produced by an unsuccessful logical or physical backup operation, even when storage accepted the file before another stage failed. The owning backup flow SHALL identify the base file and each manifest, WAL segment or history file that belongs to that operation.

`databasus-recovery` describes the exception for lost-server recovery.

#### Scenario: Logical dump fails after producing output

- **WHEN** a logical backup tool produces bytes and then exits with an error
- **THEN** the backup is marked failed
- **AND** the partial or completed storage file is eventually absent

#### Scenario: Physical backup stream fails after producing output

- **WHEN** a physical FULL or INCR stream writes bytes and then ends unsuccessfully
- **THEN** the backup is not published as completed
- **AND** its base file and manifest are eventually absent

#### Scenario: Manifest creation fails

- **WHEN** the base archive of a physical FULL or INCR is stored but its required manifest cannot be produced or published
- **THEN** every file produced for that attempt is eventually absent

#### Scenario: WAL or history catalog commit fails

- **WHEN** a WAL segment or timeline history file reaches storage but its catalog transaction does not commit
- **THEN** that file is eventually absent
- **AND** a later retry uses a different per-attempt object name

#### Scenario: Active backup is canceled

- **WHEN** a user or scheduler cancels a backup that may still be writing
- **THEN** every file from the canceled attempt is eventually absent
- **AND** no file is removed while its write is still running

### Requirement: Local writes register only files they create

Databasus SHALL create the local destination exclusively and register it for deletion before consuming the stream. An unsuccessful lookup or creation SHALL NOT register a deletion. If registration fails, the writer SHALL close and attempt to remove only the empty file it just created. It SHALL return the failure and any cleanup error without issuing a receipt.

#### Scenario: A worker already claimed the destination

- **WHEN** an earlier pending deletion for the same name is still in progress when the local writer acquires write protection
- **THEN** the writer rejects the name before creating the destination, consuming payload or issuing a receipt
- **AND** the worker may finish the earlier deletion

#### Scenario: Registration fails

- **WHEN** the internal database refuses registration after exclusive creation
- **THEN** the writer consumes no payload and removes the empty file if possible
- **AND** any conflicting queue entry keeps its original schedule

#### Scenario: A failed registration conflicts with an earlier attempt

- **WHEN** a local registration conflicts with a pending deletion for the same storage and filename and the caller discards the failed attempt
- **THEN** the earlier row keeps its ID, generation, deadline, retry state and attribution even after repeated caller cleanup
- **AND** the failed attempt consumes no payload and obtains no receipt

#### Scenario: Crash between exclusive creation and registration

- **WHEN** Databasus stops after creating the destination but before the registration commits
- **THEN** the destination holds no backup bytes and no copy is published
- **AND** restart and repeated discard requests leave the unregistered entry alone

#### Scenario: Crash immediately after registration

- **WHEN** Databasus stops after registration commits but before the first payload byte
- **THEN** ordinary restart cleanup removes the registered empty file and completes the request

### Requirement: Discarding an unpublished local attempt takes only registered files

Discarding an unpublished local attempt SHALL take existing pending deletions in the catalog transaction. It SHALL NOT create a deletion from a planned name alone. Deleting a stored copy SHALL still record deletion of each committed file, even when the same transaction also discards unfinished attempts.

#### Scenario: The existing file is empty

- **WHEN** exclusive creation fails because an empty file already exists
- **THEN** repeated discard requests create no deletion and preserve the existing file

#### Scenario: The archive exists but the manifest was never created

- **WHEN** a physical attempt fails with a registered archive and only a planned manifest name
- **THEN** cleanup takes the archive and leaves any unrelated entry at the manifest name alone

#### Scenario: Removal includes both stored and unfinished copies

- **WHEN** a transaction removes a stored local copy and discards an unfinished one
- **THEN** it records deletion of the stored files and takes any registered unfinished files
- **AND** failure to persist either operation rolls back the entire removal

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

### Requirement: S3 distinguishes an unset protection policy from a missing version

For a version-specific legal hold or retention lookup, deletion preflight and cleanup SHALL accept HTTP 400 or 404 with an unambiguous S3 error code `NoSuchObjectLockConfiguration` as evidence that only the queried policy is unset. On verified regional HTTPS B2 endpoints only, HTTP 404 with unambiguous `ObjectLockConfigurationNotFoundError` SHALL establish the same fact. Both operations SHALL retain all other checks.

#### Scenario: An unlocked AWS version has neither policy

- **WHEN** both lookups for the only version of an otherwise eligible backup return 404 with that code
- **THEN** read-only preflight permits removal and cleanup deletes the exact version and verifies absence without creating a marker

#### Scenario: A version has retention but no legal hold

- **WHEN** legal hold returns that 404 and the version has active retention
- **THEN** preflight blocks removal and cleanup preserves the whole file until retention expires and a fresh check succeeds

#### Scenario: A 404 cannot establish an unset policy

- **WHEN** a policy lookup returns a missing key or version, an incomplete error, conflicting codes or any other 404
- **THEN** preflight blocks removal and cleanup makes no committed deletion on that evidence
- **AND** a missing version requires fresh discovery

#### Scenario: An ordinary version on B2 has no protection

- **WHEN** B2 returns the verified policy-specific 404 for both lookups
- **THEN** cleanup may remove the eligible version
- **AND** an active hold or retention still blocks deletion even if the other lookup reports an unset policy

### Requirement: Neon multipart ownership survives concurrent uploads

Only when a verified Neon endpoint omits the multipart response prefix SHALL preflight and cleanup accept well-formed uploads outside the requested prefix. Both SHALL validate every page and count only uploads for the exact base key, manifest and numbered chunks. Only cleanup may abort those uploads. This exception SHALL NOT apply to object or version listings or override mandatory history checks.

#### Scenario: Another backup is uploading

- **WHEN** a prefixless Neon multipart listing contains unrelated uploads on the first page and an owned upload on a later page
- **THEN** preflight permits an otherwise eligible deletion without mutations
- **AND** cleanup follows the continuation even when it names a neighbor, aborts only the owned upload and removes only the target file
- **AND** confirmed absence of the target completes cleanup while the neighbor remains intact

#### Scenario: A listing cannot establish ownership

- **WHEN** a supplied prefix conflicts, an upload lacks its key or ID, pagination is incomplete or a scoped response includes a key outside its prefix
- **THEN** preflight and cleanup reject the inventory before aborting uploads or deleting objects

### Requirement: Uncertain S3 deletion stays pending

Failed, denied, ambiguous or incomplete lookups alone SHALL NOT establish absent versioning. Only the documented Garage, Neon and R2 exceptions allow ordinary inventory on unsupported versioning. Cleanup SHALL preserve mandatory version scans, never substitute key deletion for a failed required version operation, retry unconfirmed removal across restarts and reconfirm unversioned status after the final ordinary listing before accepting absence.

#### Scenario: Garage or Neon reports unsupported versioning

- **WHEN** a certificate-verified HTTPS bucket versioning query returns structured 501 NotImplemented with a Server header starting with `Garage/2.` or from a host containing `.storage.` and ending in `.neon.tech` with an empty or `/` endpoint path
- **THEN** the existing ordinary path remains available without version listing unless history, markers or a mandatory version scan preclude it
- **AND** only that verified Neon endpoint with an empty or `/` path may omit the multipart listing prefix. In that case the Neon multipart ownership rule applies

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

Before deleting any committed object, cleanup SHALL check all owned data versions for protection. An active lock, hold or unresolved check SHALL defer the whole file. Permitted restricted policy reads count as checked. Incomplete multipart sessions can still be aborted. Discovery and verification SHALL resume across timeouts and restarts without treating a partial listing as complete. Each attempt that deletes committed objects SHALL complete the whole file’s protection checks in that attempt.

#### Scenario: Only the last page contains a protected version

- **WHEN** cleanup finds an unlocked first chunk and a held version or an unresolved check on the last page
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

### Requirement: R2 cleanup verifies the destination

The R2 exception SHALL require a certificate-verified HTTPS root endpoint on port 443 with exactly 32 hexadecimal digits followed by `.r2.cloudflarestorage.com`, a query-signed versioning request rejected with structured 400 InvalidArgument naming X-Amz-Algorithm, irreversible deletion, strongly consistent listings and complete object and multipart inventories. Requested protection on the original write, known history, markers or a mandatory version scan SHALL rule it out.

#### Scenario: An ordinary R2 backup can be removed

- **WHEN** the bucket meets the R2 conditions
- **THEN** read-only preflight and cleanup may use ordinary listings without an extra version listing or location check
- **AND** cleanup removes only owned keys and uploads, checks mode before each key deletion and confirms absence with fresh complete empty listings and a final mode check

#### Scenario: Protection settings change after registration

- **WHEN** a protected write fails and the storage minimum is cleared before a retry
- **THEN** the original request still excludes ordinary R2 cleanup after restart, even without a recorded deadline or after it expires
- **AND** without sufficient version and protection evidence, cleanup remains pending without deleting by key or confirming absence
- **AND** enabling a minimum later does not retroactively protect an ordinary write or waive any independent protection checks

#### Scenario: The exception cannot establish safe removal

- **WHEN** the endpoint fails verification, the error names another parameter such as `x-id`, inspection returns 403 or is malformed, a listing is incomplete or evidence changes
- **THEN** the exception authorizes neither deletion nor confirmation of absence, even after restart
- **AND** any mandatory version scan remains required

### Requirement: R2 bucket lock refusals leave cleanup pending

Databasus SHALL rely on R2 to enforce native bucket locks at deletion. Manual deletion, retention and cleanup SHALL skip native lock probes. Only native R2 bucket locks are exempt from both `backup-deletion-protection` and “S3 cleanup verifies the entire file before removal”. All inventory and whole-file S3 Object Lock checks, including holds and retention, remain mandatory.

#### Scenario: A lock blocks part of a file

- **WHEN** verified R2 returns 409 `ObjectLockedByBucketPolicy` after deleting another part
- **THEN** cleanup stops for the file, reports the refusal and keeps the request pending across restarts without restoring the catalog entry or deleted parts
- **AND** after release a fresh scan permits removal of remaining owned objects and confirmation of absence
- **AND** an ambiguous 409 still requires version discovery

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

### Requirement: Restricted policy reads allow only ordinary version deletion attempts

Across S3 providers, preflight and cleanup SHALL tolerate a consistent S3 403 AccessDenied or 501 NotImplemented on Object Lock configuration, legal hold or retention reads only for writes without requested protection. They SHALL check both policies on every owned version unless the bucket confirms no Object Lock. A restricted read permits an attempt and SHALL NOT prove absence of protection, version history or data.

#### Scenario: An ordinary version has hidden policies

- **WHEN** only the specified policy reads fail and complete inventory identifies the owned versions
- **THEN** preflight permits removal without mutations and cleanup may delete exact versions without bypass
- **AND** a readable active policy on any version blocks the whole file even if a different check was denied or unsupported

#### Scenario: Databasus requested protection on upload

- **WHEN** a required version policy is unreadable after the storage minimum was cleared or the recorded deadline passed
- **THEN** the original request still excludes the exception and the entire file stays intact

#### Scenario: Inspection fails for another reason

- **WHEN** protection remains unresolved due to a timeout, throttling, another server error, malformed or conflicting evidence, or an unexplained denial
- **THEN** preflight blocks removal and cleanup defers the file
- **AND** the exception never authorizes skipping destination, version, multipart or ownership checks

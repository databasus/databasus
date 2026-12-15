# Spec Delta

## ADDED Requirements

### Requirement: S3 storage can request a fixed compliance period

S3 settings SHALL accept an optional positive integer `objectLockDays` on create, replacement and unsaved tests and return it when configured. Omission SHALL disable explicit retention, including on upgrade. The editor SHALL explain the irreversible minimum protection before saving. Only COMPLIANCE SHALL be offered or requested.

#### Scenario: Enable and then disable protection

- **WHEN** an editor saves 30 days, reads the storage and later clears the setting
- **THEN** the saved storage first reports 30 and later omits the field
- **AND** clearing the setting leaves earlier uploads protected and new uploads subject to provider defaults

#### Scenario: Invalid request

- **WHEN** a caller supplies zero, a negative number, a fraction, a duration that would produce an unrepresentable deadline or an explicit mode
- **THEN** the operation returns 400 with `invalid_request` before contacting the provider

### Requirement: Protection applies when data first reaches storage

With an explicit minimum, Databasus SHALL request COMPLIANCE at creation and verify the mode and minimum days from initiation using each object's returned immutable version ID before publication. This covers single objects, independently stored chunks and manifests, including copies, WAL, history and Databasus archives. A missing or literal `null` ID SHALL prevent publication and preserve durable cleanup.

#### Scenario: A large file streams across a day boundary

- **WHEN** the bucket has no default and Databasus uploads several multipart objects and a final manifest across a day boundary and the uploads finish at different times
- **THEN** Databasus requests protection when it creates each object and verifies protection on each committed version
- **AND** the file's effective deadline is the latest verified retention deadline across those versions

#### Scenario: The object cannot be identified

- **WHEN** a single object, a completed chunk or the manifest returns no version ID or the replaceable `null` ID during an upload with explicit Object Lock
- **THEN** the copy is not published, the current object cannot substitute for the written version and cleanup remains queued

#### Scenario: A commit response is lost

- **WHEN** an object with explicit Object Lock might have been committed but the writer lost the response
- **THEN** the writer does not repeat the ambiguous commit or publish the copy and the original cleanup request covers any committed versions

#### Scenario: A service ignores the request

- **WHEN** a provider accepts bytes without confirming the requested lock
- **THEN** the copy is not published as successful and any uploaded data stays subject to durable cleanup

### Requirement: Explicit protection requires a compatible bucket

With a minimum set, Databasus SHALL check immediately before each creation attempt, including retries, for Object Lock enabled with no default retention. Any observed default or unreadable configuration SHALL prevent that attempt. Databasus SHALL NOT change the bucket, grant permissions or request a bypass. The editor SHALL explain that leaving the minimum empty uses bucket rules without verifying a minimum at upload.

#### Scenario: A default appears during a write

- **WHEN** an administrator adds a default after a verified chunk or before a safe retry
- **THEN** the next check prevents the next creation request, including multipart initiation or manifest creation
- **AND** the copy stays unpublished and cleanup still covers previously written versions

#### Scenario: Even a longer bucket default prevents explicit protection

- **WHEN** the bucket applies 30 or 90 days of COMPLIANCE and the requested minimum is 30 days
- **THEN** uploads and both connection tests fail before object creation
- **AND** clearing the minimum allows an ordinary upload under the bucket's rules without a duration check

#### Scenario: Only individual retention is writable

- **WHEN** the bucket allows Object Lock without a default and denies changes to its settings
- **THEN** Databasus requests and verifies the configured COMPLIANCE minimum without changing the bucket

#### Scenario: Shorter COMPLIANCE or GOVERNANCE defaults

- **WHEN** the minimum is 30 days and the bucket defaults to seven days of COMPLIANCE or 90 days of GOVERNANCE
- **THEN** uploads and both connection tests report incompatible protection without initiating multipart uploads or writing any object, including a probe

#### Scenario: Protection cannot be established

- **WHEN** Object Lock is disabled or its configuration is inaccessible, incomplete or ambiguous
- **THEN** an upload or test with explicit Object Lock fails before any object creation request

### Requirement: A verified deadline belongs to the stored file

Databasus SHALL keep the latest verified retention deadline across each file's objects, including after publication, restart or a failed upload awaiting cleanup. A settings change SHALL NOT shorten it. A missing or elapsed deadline SHALL NOT establish that removal is safe. Upgrades SHALL NOT infer deadlines from current settings.

#### Scenario: An archive fails before its manifest starts

- **WHEN** a physical backup queues both planned names after the archive upload fails before manifest registration
- **THEN** cleanup takes the existing archive registration and creates no obligation for the unstarted manifest
- **AND** a missing destination for an existing obligation still prevents deletion

#### Scenario: A later chunk fails

- **WHEN** two chunks have different verified deadlines and a third fails verification
- **THEN** the copy remains unpublished and cleanup still honors the later verified deadline after restart

#### Scenario: The minimum is cleared

- **WHEN** an editor clears the minimum after publishing a protected copy
- **THEN** that copy keeps its verified deadline even after restart

### Requirement: Ordinary writes defer protection checks

Without an explicit minimum, Databasus SHALL leave bucket rules in effect and send no Object Lock configuration, retention or legal hold requests during upload. It SHALL bind the original destination without inferring a deadline. Protection checks SHALL run when removal is considered, even if the storage settings have changed.

#### Scenario: The bucket protects ordinary uploads

- **WHEN** an ordinary upload inherits retention or a legal hold and the writer cannot inspect protection
- **THEN** the upload can succeed with no protection lookup or invented deadline
- **AND** removal must still wait for verified clearance

### Requirement: Evidence identifies the original destination

New files SHALL bind evidence and cleanup to the write destination without credentials. Legacy files and pending requests without a recorded address SHALL use the destination at migration. Only subsequent address changes can be detected. A different endpoint, bucket or prefix SHALL NOT prove absence or receive a deletion meant for the original destination.

#### Scenario: Address changed before upgrade

- **WHEN** a legacy request originally concerned A but settings already name B at upgrade
- **THEN** migration records B before the first worker pass and cannot infer A
- **AND** the upgrade guidance warns that matching versions at B could be removed and leftovers in A require manual reconciliation

#### Scenario: The address changes again before cleanup

- **WHEN** a legacy obligation was bound to B at migration and an editor switches to C before the first worker pass
- **THEN** cleanup stays pending for B and sends no request to C even when C has matching keys

#### Scenario: An editor changes the bucket during a lock

- **WHEN** the current bucket is empty and differs from the bucket of the protected file
- **THEN** verification stays unresolved and cleanup stays pending until the original destination is available again or cleanup is explicitly abandoned

### Requirement: An S3 connection test verifies the requested protection

Saved and unsaved tests SHALL verify their unique probe by returned version ID when available. Without an ID they SHALL read by unique key only on confirmed unversioned storage without requested protection. Unverifiable requested protection SHALL fail the test. A refused removal alone SHALL NOT fail a test. Tests SHALL NOT create markers or remove probes without verified ownership.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection
- **THEN** the test can succeed by reading the unique key and verifying its content
- **AND** a test requesting protection cannot succeed without verifying the exact protected version

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the service omits the version ID and the bucket is not confirmed unversioned
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test verifies the written content without inspecting lock settings or sending retention headers
- **AND** refused removal alone does not fail the test

#### Scenario: A protected test object

- **WHEN** a test verifies a protected probe but cannot remove it
- **THEN** the test succeeds without a bypass and the interface explains that the object may need later cleanup

#### Scenario: The service lacks Object Lock

- **WHEN** a saved or unsaved test requests protection on a service without Object Lock, with any retention default or with unreadable configuration
- **THEN** the result is HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED` and saved settings stay unchanged

#### Scenario: A newer version with identical content exists

- **WHEN** an independent writer deliberately uploads identical bytes to the unique probe key before the read and only that newer version has the requested protection
- **THEN** verification of the original returned version fails and the newer version remains untouched

### Requirement: Protected probe failures have a stable outcome

For both saved and unsaved tests, failure to establish the requested protection before or after a probe write SHALL return HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED`. A protected probe requires an immutable version ID. An ambiguous commit SHALL fail without replay.

#### Scenario: The probe write succeeds without verifiable protection

- **WHEN** the provider ignores the lock, returns no immutable ID, reports too short a period or denies retention inspection
- **THEN** both operations return the same lock failure outcome without changing saved settings
- **AND** a missing or replaceable ID causes no object read or deletion

### Requirement: Replaceable probes require independent ownership checks

A literal `null` version ID and an unversioned key SHALL be treated as replaceable. Ordinary tests SHALL check a unique per-write ownership value independent of the content. They SHALL skip deletion if ownership cannot be established or the provider cannot condition removal on the verified object. Identical bytes alone SHALL NOT establish ownership.

#### Scenario: A suspended bucket replaces the probe

- **WHEN** another writer replaces the null version with identical bytes but different ownership metadata before verification
- **THEN** verification fails and the replacement remains untouched

#### Scenario: Safe removal is unavailable

- **WHEN** an ordinary replaceable probe verifies successfully but the service cannot enforce the removal condition
- **THEN** the test succeeds and leaves the probe in place without an unconditional delete

### Requirement: The test action discloses persistent files

Both S3 test actions SHALL warn that the file may remain even without a minimum. Protected probes SHALL require confirmation naming the bucket and minimum days. Both views SHALL translate lock failures by code. The editor SHALL show them by the test action. Unsaved probes SHALL send only the confirmed draft. Edits SHALL revoke confirmation and prior approval.

#### Scenario: Invalid protection period

- **WHEN** an editor tries to collapse Advanced settings while the duration is invalid
- **THEN** the disclosure is disabled and the field and validation error remain visible

#### Scenario: Refresh a stale confirmation

- **WHEN** a saved probe is rejected because the settings changed
- **THEN** a neutral status explains that settings are refreshing, then the refreshed settings show a neutral notice and the user can confirm them again
- **AND** a failed refresh offers Retry and prevents testing and editing until the settings load
- **AND** during a retry the refresh status replaces the previous error and Retry button
- **AND** the settings editor cannot open during a saved S3 test
- **AND** an open rename cannot be saved while the S3 test is pending, keeps its draft name through a conflict and saves it with the refreshed settings

#### Scenario: A viewer cancels the saved test

- **WHEN** a viewer cancels confirmation of a protected probe
- **THEN** no request is sent and no file is created

#### Scenario: An editor tests an unsaved duration

- **WHEN** an editor opens the confirmation for an unsaved test with a 30-day minimum
- **THEN** the primary action names the protected test file and the dialog explains that the test file can remain protected for at least 30 days even if the editor later cancels editing

#### Scenario: The draft changes before submission

- **WHEN** an editor confirms 30 days for bucket A and changes the bucket to B or changes the duration before dispatch
- **THEN** the stale confirmation sends nothing and the editor must test the new draft with fresh confirmation before saving

## MODIFIED Requirements

### Requirement: S3 and Azure Blob uploads outlast temporary provider refusals

Saving a file to S3 or Azure Blob SHALL retry temporary refusals of repeatable requests. A temporary refusal is a request timeout (`408`), too many requests (`429`), any server error (`5xx`) or a network failure before the provider answers. The upload SHALL send the refused request again with the same content, after a delay that starts at one second, doubles with each further refusal of the same request and never exceeds 30 seconds. It SHALL give up on that request after ten such repeats, and the save SHALL then fail. These repeats SHALL come in addition to any short retries the storage client library makes. Each request gets a fresh budget once the provider accepts it, so refusals spread across a long upload never add up to a failure.

For S3 storage this SHALL cover every request of an upload that is safe to send twice: each piece of a file split into pieces, the start of each multipart object, a file stored as one object and the manifest of a file split into pieces. The request that completes a multipart object is not repeated by the upload. For Azure Blob storage it SHALL cover every request of an upload.

With an explicit S3 protection minimum, a single-object or manifest write SHALL be repeated after a temporary refusal only if the provider conclusively did not commit it. An uncertain commit, including a lost response, SHALL fail the upload with explicit Object Lock without replay at any layer. Multipart completion SHALL be sent only once for an object with explicit Object Lock. Ordinary S3 writes and multipart starts and pieces retain the retry rules above.

A save that fails after the repeats SHALL report which request failed and how many attempts it took. It SHALL leave the storage as any other failed save does, with no file published under the requested name.

#### Scenario: A piece is refused for longer than the storage client library retries

- **WHEN** an S3 storage answers the first several uploads of one piece of a large backup with `503 Service Unavailable` and accepts it within the repeat budget
- **THEN** the backup is saved, and reading it back returns exactly the bytes that were written

#### Scenario: A small file is refused for a while

- **WHEN** an S3 storage without an explicit minimum answers a WAL segment that fits in one piece with `503` several times and then accepts it
- **THEN** the WAL segment is saved and reads back intact

#### Scenario: An Azure Blob piece is throttled

- **WHEN** an Azure Blob storage answers uploads of one piece of a large backup with `503 Server Busy` more times than the storage client library retries, and then accepts it within the repeat budget
- **THEN** the backup is saved and reads back intact

#### Scenario: Refusals spread over a long upload

- **WHEN** different pieces of one upload are each refused a few times, and the total exceeds ten
- **THEN** the upload succeeds, because each piece has its own budget

#### Scenario: The provider stays unavailable

- **WHEN** the storage keeps answering one piece with `503` after ten repeats
- **THEN** the save fails with an error that names the piece and the number of attempts, and no file is published under the requested name

#### Scenario: An upload with explicit Object Lock is conclusively refused

- **WHEN** a provider temporarily rejects a single-object or manifest write with explicit Object Lock before committing it and accepts a retry within budget
- **THEN** the upload retries, verifies the committed version and succeeds

#### Scenario: An object with explicit Object Lock may have been committed

- **WHEN** the response is lost after a single-object write, manifest write or multipart completion with explicit Object Lock
- **THEN** the provider receives exactly one such request, the file remains unpublished and cleanup covers the uncertain result

### Requirement: A connection test only reports its outcome

Testing a saved storage with its applicable preconditions met SHALL run its provider's connection check with the stored settings, and SHALL answer `200` with the outcome: connected, or not connected together with the error the storage gave. Local storage SHALL check only its destination. Other providers SHALL keep their checks, including probe writes and removal for S3 and Azure Blob. A viewer of the workspace SHALL be allowed to test a saved storage. A test SHALL change nothing in the saved storage, its secrets included. A storage recovered from a Databasus backup SHALL be tested like any other storage, and the test SHALL NOT be a precondition for using it.

For saved S3 tests the client SHALL supply the `probeRevision` returned with the displayed storage, even when explicit protection is disabled. After authorization, an omitted revision SHALL return 400 `invalid_request` with a field error on `probeRevision`. A stale revision SHALL return 409 `storage_test_changed`. Neither case SHALL contact the provider. The test SHALL use the exact settings snapshot that matched the revision. Other providers SHALL require no revision.

#### Scenario: Test of a working storage

- **WHEN** a viewer tests a saved local storage whose destination is writable
- **THEN** the response is `200` and reports the storage as connected without changing the saved storage

#### Scenario: Test of a storage that refuses the write

- **WHEN** a member supplies the current revision when testing a saved S3 storage whose bucket does not exist
- **THEN** the response is `200` and reports the storage as not connected with an error that names the missing bucket

#### Scenario: Test of a recovered local storage

- **WHEN** an editor tests a local storage right after a Databasus recovery
- **THEN** the response reports the outcome of the ordinary check and no column of the storage changes

#### Scenario: An instance temporary folder error does not describe a local destination

- **WHEN** a member tests a saved local storage with a writable destination while the instance temporary folder is unavailable
- **THEN** the response is `200` and reports the storage as connected

#### Scenario: The saved destination or minimum changes

- **WHEN** an editor changes the bucket, enables protection or increases the minimum after a viewer loads the settings
- **THEN** testing the stale view returns 409 without a provider call
- **AND** the interface reloads the storage and requires a fresh action and any applicable confirmation before a new test

#### Scenario: A client omits the revision

- **WHEN** an authorized client tests a saved S3 storage without sending the revision
- **THEN** the request returns 400 with a field error on `probeRevision` and makes zero provider calls

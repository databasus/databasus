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

With an explicit minimum, Databasus SHALL ensure COMPLIANCE for at least that many days from each object's upload initiation. It SHALL inherit a sufficient COMPLIANCE default or request protection at creation. Every single object, independently stored chunk and manifest SHALL be covered, including copies, WAL, history and Databasus archives. Databasus SHALL confirm effective protection before reporting a successful protected write.

#### Scenario: A large file streams across a day boundary

- **WHEN** the bucket has no default and Databasus uploads several multipart objects and a final manifest across a day boundary and the uploads finish at different times
- **THEN** Databasus requests protection when it creates each object and verifies protection on each committed version
- **AND** the file's effective deadline is the latest verified retention deadline across those versions

#### Scenario: A service ignores the request

- **WHEN** a provider accepts bytes without confirming the requested lock
- **THEN** the copy is not published as successful and any uploaded data stays subject to durable cleanup

### Requirement: S3 protection never weakens storage policy

Databasus SHALL NOT change bucket configuration, grant permissions, request a bypass or override a stronger default with a shorter deadline. If explicit protection cannot safely coexist with the bucket policy, the test or write SHALL fail with an actionable diagnostic. A provider denying configuration changes SHALL still work when it allows the necessary inspection and per-object protection.

#### Scenario: A longer default applies

- **WHEN** the bucket applies 90 days of COMPLIANCE and allows the requested seven-day minimum
- **THEN** the upload succeeds by inheriting the default and verifies at least 90 days of COMPLIANCE

#### Scenario: A longer default allows privileged overrides

- **WHEN** a bucket defaults to GOVERNANCE for 90 days and allows a seven-day minimum to be strengthened
- **THEN** the upload succeeds with an explicit COMPLIANCE request preserving at least the 90-day period and verifies it

#### Scenario: Only individual retention is writable

- **WHEN** the bucket allows Object Lock without a default and denies changes to its settings
- **THEN** a verified COMPLIANCE upload succeeds without a bucket mutation

#### Scenario: The bucket default cannot be established

- **WHEN** a protected connection test or backup upload encounters denied, incomplete or ambiguous default inspection
- **THEN** it fails before any object creation request, including multipart initiation and probe creation

### Requirement: Retention evidence belongs to the stored copy

Publication and restart SHALL preserve each copy's latest verified deadline, any legal hold and any unresolved inspection together. Confirmed absence SHALL differ from unknown. Provider protection SHALL count even with explicit protection disabled. A settings edit SHALL NOT recompute past protection or shorten a known deadline. Existing uploads SHALL NOT acquire a fictitious date on upgrade.

#### Scenario: Existing bucket policy

- **WHEN** the bucket places a hold or a retention deadline on an upload without an explicit request
- **THEN** the effective protection follows that version even after the storage settings change

#### Scenario: Inspection is unavailable

- **WHEN** ordinary uploads work but the provider withholds protection details
- **THEN** a write without requested protection can succeed with unknown protection and no invented deadline

#### Scenario: Overlapping evidence

- **WHEN** an ordinary upload has two known deadlines, a held chunk and an unreadable protection state on another chunk
- **THEN** after publication and restart the later date, hold and uncertainty all remain recorded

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

Saved and unsaved tests SHALL verify their unique probe by returned version ID when available. Without an ID they SHALL read by unique key only on confirmed unversioned storage without requested protection. Unverifiable requested protection SHALL fail the test. A refused removal alone SHALL NOT fail a test. Checks SHALL never delete another version or create a marker.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection
- **THEN** the test can succeed by reading the unique key and verifying its content
- **AND** a test requesting protection cannot succeed without verifying the exact protected version

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the service omits the version ID and the bucket is not confirmed unversioned
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A protected test object

- **WHEN** a test verifies a protected probe but cannot remove it
- **THEN** the test succeeds without a bypass and the interface explains that the object may need later cleanup

#### Scenario: The service lacks Object Lock

- **WHEN** a user tests a requested lock on a service without that capability
- **THEN** the result is HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED` and saved settings stay unchanged

#### Scenario: A newer version with identical content exists

- **WHEN** an independent writer deliberately uploads identical bytes to the unique probe key before the read and only that newer version has the requested protection
- **THEN** verification of the original returned version fails and the newer version remains untouched

### Requirement: The test action discloses persistent files

Both saved and unsaved S3 test actions SHALL warn that the bucket may retain the test file even without an explicit duration. For an explicit duration the interface SHALL require confirmation naming the bucket and minimum days before sending the test. Both views SHALL translate lock failures by stable code.

#### Scenario: A viewer cancels the saved test

- **WHEN** a viewer cancels confirmation of a protected probe
- **THEN** no request is sent and no file is created

#### Scenario: An editor tests an unsaved duration

- **WHEN** an editor opens the confirmation for an unsaved test with a 30-day minimum
- **THEN** before the editor confirms, the dialog explains that the test file can remain protected for at least 30 days even if the editor later cancels editing

## MODIFIED Requirements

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

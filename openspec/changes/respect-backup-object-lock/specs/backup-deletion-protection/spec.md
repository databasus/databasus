# Spec Delta

## Purpose

Keep a backup restorable while any affected copy is protected and make delayed removal of its files visible to operators.

## ADDED Requirements

### Requirement: Protection is checked before removing history

Before catalog removal Databasus SHALL check every owned version, including hidden ones, in the removal set. This set includes all stored copies of a logical backup, all affected artifacts and copies of a physical cascade, or one Databasus archive in one destination. Each set SHALL wait for its latest deadline, release of all holds and resolution of unknown protection.

#### Scenario: An older version is protected

- **WHEN** the current version is unlocked but a hidden version of the same owned key remains protected
- **THEN** manual deletion is refused and retention keeps the whole backup without issuing deletion calls

#### Scenario: Copies finish at different times

- **WHEN** a local copy is unprotected and two S3 copies expire on different dates
- **THEN** all three remain available until the later date, including when a copy was added after the original backup

#### Scenario: An administrator extends a lock

- **WHEN** the recorded date has passed but the provider reports a later date or a legal hold
- **THEN** the whole deletion waits for the extension or release and the backup remains restorable

#### Scenario: A backup predates the upgrade

- **WHEN** cleanup selects an older backup without recorded protection
- **THEN** Databasus checks actual provider protection before removal and retains the backup if that check fails

### Requirement: Ordinary S3 writes defer inspection until removal

For a file uploaded without an explicit minimum, Databasus SHALL first inspect protection when considering removal. Listing backups or restarting SHALL NOT trigger an initial lookup. A missing or elapsed deadline SHALL NOT authorize removal. The check SHALL cover inherited protection regardless of the current storage settings. A failed check SHALL block removal and remain distinguishable from a file awaiting its first check.

#### Scenario: An ordinary upload inherits a bucket lock

- **WHEN** a backup uploaded without a minimum inherits GOVERNANCE or COMPLIANCE and a member lists it after restart
- **THEN** the list triggers no protection query and shows no invented deadline or failed check
- **AND** a manual delete discovers the active deadline, returns 409 `backup_protected` with that deadline and leaves the backup available

#### Scenario: An ordinary upload inherits a hold

- **WHEN** policy first selects a backup uploaded without a minimum and S3 reports a legal hold
- **THEN** the backup remains available and the last known hold survives restart
- **AND** changing the policy to keep the backup forever stops automatic hold checks for that backup

#### Scenario: Inspection rights are missing

- **WHEN** a write without a minimum succeeds but inspection of an owned version is denied at removal
- **THEN** manual deletion returns 409 `backup_protection_unknown` and automatic removal skips the backup
- **AND** neither path queues deletion or treats the failed check as clearance

### Requirement: A refused manual deletion changes nothing

After authorization and existing conflicts, a protected deletion SHALL return 409 with `backup_protected` and the latest UTC `protectedUntil` when expiry is known. A hold SHALL take precedence over uncertainty and return 409 `backup_protected` without a date. Otherwise uncertainty SHALL override dates with 409 `backup_protection_unknown` without a date. Neither refusal SHALL remove records, interrupt work, queue deletion or schedule the user's request for later.

#### Scenario: Twenty days remain

- **WHEN** an authorized member tries to delete a backup protected for another 20 days
- **THEN** the interface disables deletion for a known active deadline when there is no hold or unresolved check, shows the local expiry date and time and preserves existing restore or download actions
- **AND** a direct request receives the same protection decision even if the screen is stale

#### Scenario: An indefinite hold or an unavailable check

- **WHEN** deletion depends on an indefinite hold or unreadable protection
- **THEN** the interface distinguishes a hold from a failed check, explains the next step and shows no invented date

#### Scenario: A timed copy, a held copy and an unreadable copy

- **WHEN** a request includes all three copies
- **THEN** the interface shows a hold and the response is 409 `backup_protected` without `protectedUntil`
- **AND** after a fresh request confirms release of the hold, unresolved inspection gives 409 `backup_protection_unknown` and a retry message without a date
- **AND** once inspection succeeds only the latest active deadline is shown and returned with `backup_protected`

#### Scenario: A failed check overlaps a known deadline

- **WHEN** one stored copy has a future deadline, another fails inspection and no hold is known
- **THEN** the response is 409 `backup_protection_unknown` with `inspectionState=FAILED` and no date
- **AND** the interface permits a confirmed retry and disables deletion for the deadline only after all checks succeed without a hold

#### Scenario: Manual deletion after expiry

- **WHEN** protection has ended and other deletion guards allow a fresh manual request
- **THEN** deletion can proceed even before the automatic retention period ends

### Requirement: A large manual removal can finish inspection in the background

If inspection exceeds the request budget without a confirmed hold, Databasus SHALL return 409 `backup_protection_unknown` without a date and continue only the check. It SHALL preserve the backup and schedule no deletion. A fresh authorized request SHALL reuse completed inspection for the unchanged removal set after revalidation. Changed membership or destinations SHALL invalidate that result.

#### Scenario: Inspection continues after the response

- **WHEN** a member requests deletion of a large unlocked backup and the initial response reports pending verification
- **THEN** the backup remains available while inspection advances and after it completes
- **AND** a fresh confirmed request for the same eligible set succeeds without repeating the full inspection

### Requirement: Pending and failed checks are distinguishable

For `backup_protection_unknown`, the 409 response and the refreshed backup list SHALL expose `inspectionState` as `PENDING` during inspection or `FAILED` after a failed check. The interface SHALL disable Delete while pending, refresh the status and require a new confirmation when retry becomes available. A failed check SHALL allow a confirmed retry and explain how to check storage access.

#### Scenario: An ongoing check finishes

- **WHEN** a deletion conflicts because inspection is still running
- **THEN** the conflict and list report `PENDING`, the interface asks the user to wait and Delete is disabled
- **AND** after clearance the refreshed list omits the pending state and enables Delete without replaying the request

#### Scenario: The pending backup is on a later page

- **WHEN** inspection completes for a loaded backup beyond the first page
- **THEN** its row updates without manual navigation and deletion after clearance requires fresh confirmation

#### Scenario: Storage refuses inspection

- **WHEN** the provider denies inspection and there is no confirmed hold
- **THEN** the conflict and refreshed list report `FAILED` and the interface offers a confirmed retry and suggests checking storage access

### Requirement: Published holds are rechecked only on removal attempts

Databasus SHALL recheck a published backup's legal hold only when retention selects it or an authorized user retries deletion. It SHALL NOT poll holds independently. A recorded hold SHALL leave the delete action available with a warning and fresh confirmation. A retry SHALL check the provider and proceed only after clearance of the entire removal set. An earlier refusal SHALL never schedule deletion.

#### Scenario: An administrator releases a hold on a backup kept forever

- **WHEN** a manual delete finds a hold, the administrator later releases it and the backup is still kept forever
- **THEN** restart, list refresh and retention passes do not recheck the hold and the last known status remains visible
- **AND** canceling the retry sends no request and leaves the backup available
- **AND** a fresh confirmed request verifies release and deletes the backup if all other checks permit it

#### Scenario: A retry finds the hold still active

- **WHEN** the user confirms deletion again while the provider still reports a hold
- **THEN** Databasus returns 409 `backup_protected` without a date and preserves the backup without queuing deletion

#### Scenario: Retention selects the held backup again

- **WHEN** the hold has been released and the next eligible retention check selects the backup
- **THEN** Databasus rechecks protection and removes the backup only if every affected copy and dependency permits removal

### Requirement: Protection details obey existing access boundaries

Protection checks SHALL respect existing workspace and role rules before contacting storage or reporting a deadline. Neither the interface nor errors SHALL expose provider credentials, raw errors or inaccessible storage identities. Databasus SHALL never request a protection override.

#### Scenario: Another workspace requests deletion

- **WHEN** a nonmember without instance administrator rights supplies a protected backup ID
- **THEN** the ordinary 404 response reveals no protection information and no storage request occurs

#### Scenario: Instance administrator outside the workspace

- **WHEN** an instance administrator without membership tries to remove a protected backup
- **THEN** the same protection conflict applies as for an authorized member

### Requirement: Administrative removal preserves deferred cleanup

Deleting a database or changing storage assignments SHALL remain possible after a warning, subject to existing guards. These operations SHALL NOT wait for provider availability or lock expiry. Each removed file SHALL retain a durable cleanup obligation. A locked file alone SHALL NOT make an unpublished or cancelled upload appear as a restorable backup.

#### Scenario: Cleanup outlives the source database

- **WHEN** a database is deleted while a file is protected and Databasus restarts
- **THEN** the database stays deleted and cleanup waits for protection to end before permanently removing the file
- **AND** ordinary deletion of an otherwise deletable storage returns 409 `cleanup_pending` until completion or explicit abandonment, preserving precedence for `databasus_backup_in_use` and `in_use`

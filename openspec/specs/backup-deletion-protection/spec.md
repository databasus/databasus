# backup-deletion-protection Specification

## Purpose
Keeps backups available for restore when S3 protects their files or Databasus cannot confirm that the files can be deleted.

## Requirements

### Requirement: S3 protection is checked before catalog removal

Manual deletion and retention SHALL check every selected S3 file and its versions at the original destination. Except for restricted policy reads permitted by `storage-file-cleanup`, uncertainty SHALL block removal without interrupting copies, queuing deletions or losing restore access. Known active retention or a hold SHALL always block removal. Retention SHALL continue with other candidates and recheck blocked ones when next eligible.

#### Scenario: An ordinary backup has restricted policy reads

- **WHEN** every selected copy passes the original destination and inventory checks and only permitted policy reads fail
- **THEN** manual deletion succeeds and schedules cleanup atomically with catalog removal
- **AND** retention removes eligible backups on the same terms, including backups previously blocked by that denial

#### Scenario: A different copy is protected

- **WHEN** one ordinary copy has restricted policy reads and another has a known active hold
- **THEN** manual deletion returns 409 and retention skips the backup
- **AND** all copies remain available without queued deletion

#### Scenario: An older version is protected

- **WHEN** inspection confirms active retention on an older version of a secondary copy beneath a newer unlocked version
- **THEN** manual deletion returns 409 and the backup remains restorable from its readable copies
- **AND** expiry of protection does not delete the backup until another deletion attempt succeeds

#### Scenario: Versioning changes during an ordinary listing

- **WHEN** S3 initially reports an unversioned bucket but the check after listing finds version history or cannot confirm the mode
- **THEN** the backup stays listed and no deletion is queued, even if the listing was empty
- **AND** a later attempt checks the destination again, including all versions if versioning was enabled

#### Scenario: A copy appears during the check

- **WHEN** a stored copy publishes after the check and the deletion would remove that unchecked file
- **THEN** the attempt leaves the backup and all copies in place without requesting deletion

#### Scenario: Retention selects a protected chain

- **WHEN** inspection confirms protection on an incremental, manifest, WAL segment or timeline history selected for deletion in a physical chain
- **THEN** retention skips the chain before removing any of its WAL, even if removal would span several passes
- **AND** a later eligible pass after release can resume ordinary budgeted removal

#### Scenario: A later WAL segment gains a copy during inspection

- **WHEN** a new copy of a segment beyond the first batch publishes during inspection and the system confirms its protection
- **THEN** the pass keeps the entire chain and queues no files, including those in the first batch

#### Scenario: Protected files outside the removal set

- **WHEN** deleting a chain leaves WAL with confirmed protection in use by another full backup
- **THEN** the deletion succeeds and the other full backup can still use that WAL

#### Scenario: A protected full backup is retained

- **WHEN** retention keeps a full backup with confirmed protection and selects only its eligible dependents
- **THEN** the dependents are removed and the full backup stays available

#### Scenario: An orphan segment is locked

- **WHEN** retention confirms protection on one orphan WAL segment and clears another for deletion
- **THEN** only the cleared segment is removed

### Requirement: Protection checks respect backup access

Manual deletion SHALL check access before contacting S3. A refusal SHALL NOT disclose provider errors, object keys or storage names.

A blocked manual deletion SHALL return 409 `backup_deletion_blocked` without scheduling a retry. The list SHALL keep the row and show one message suggesting a retry and checks of deletion protection and storage permissions.

#### Scenario: An authorized user cannot delete a backup

- **WHEN** S3 refuses required inspection outside the restricted policy exception or confirms protection
- **THEN** the user receives the same conflict and a single translated message in either backup list

#### Scenario: A nonmember requests deletion

- **WHEN** a user who is neither a workspace member nor an instance admin requests deletion of a protected backup
- **THEN** the response is 404 without a protection check

#### Scenario: An instance admin has no workspace membership

- **WHEN** an instance admin who is outside the workspace requests deletion of an otherwise eligible backup with confirmed protection
- **THEN** the system checks protection and returns 409 `backup_deletion_blocked`

### Requirement: Manual inspection has one deadline

An authorized manual deletion SHALL allow at most 30 seconds for the entire protection check, starting before selection of the files. If the check is incomplete at the deadline, the system SHALL cancel inspection, return 409 `backup_deletion_blocked` and leave the backup and copies untouched. No background inspection or deletion SHALL follow from that request.

#### Scenario: The final file is slow

- **WHEN** checks for earlier files take 25 seconds and S3 has not answered for the last file five seconds later
- **THEN** the operation stops at the shared deadline without queuing any deletion
- **AND** a late answer cannot remove the backup, and a new request checks every selected file again

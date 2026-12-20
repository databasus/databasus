# Spec Delta

## MODIFIED Requirements

### Requirement: Retention removes the backups the policy no longer keeps

Databasus SHALL remove, on a regular check, the logical backups of each database that its config's retention no longer keeps, and SHALL request the deletion of the file of each of their copies in its storage. A backup that the policy drops but that is still running, or that a running restore reads, SHALL stay until a check after that work has ended. A running copy SHALL NOT prevent removal. Only successful removal SHALL interrupt the copy. A backup younger than one hour SHALL always be kept. The time period policy SHALL remove every eligible backup older than the period. The count policy SHALL keep the newest completed backups up to the count. The grandfather-father-son policy SHALL select completed logical backups by the independent calendar rules in `backup-retention/gfs`, including completed weekly, monthly and yearly periods and protected current candidates. The count and grandfather-father-son policies SHALL keep failed and cancelled backups.

After policy selection, retention SHALL also keep backups blocked under `backup-deletion-protection` without displacing policy survivors.

#### Scenario: Keeping the last five

- **WHEN** a database has seven completed backups older than one hour, and its config keeps the last five
- **THEN** after the next check its two oldest backups are no longer listed, and the deletion of the files of all their copies is requested
- **AND** deletion is requested for exactly one file of each copy of those backups

#### Scenario: A protected copy does not use a count slot

- **WHEN** the policy keeps one of three completed backups older than one hour and `backup-deletion-protection` confirms protection on the middle backup
- **THEN** retention requests deletion only for the oldest backup and keeps the newest and the protected backup
- **AND** after release the next pass removes the middle backup

#### Scenario: A restore reads an expired backup

- **WHEN** a backup is older than its config's time period, and a restore of it is running at the next check
- **THEN** the backup is still listed after that check
- **AND** after the first check once the restore has ended, it is no longer listed

#### Scenario: Two daily periods preserve older GFS points through repeated cleanup

- **WHEN** a database completes one logical backup daily at 12:00 UTC from October 12 through November 5, 2026, its GFS settings are two daily periods, one completed week and one completed month with other levels disabled, and cleanup runs two hours after each completion
- **THEN** after November 5 cleanup, listing its backups returns only November 5, November 4, November 1 and October 31
- **AND** the retained backups' files remain available

#### Scenario: Failed and cancelled backups do not change GFS candidates

- **WHEN** a failed or cancelled logical backup is newer than the successful backup that currently serves as a GFS candidate
- **THEN** cleanup keeps the failed or cancelled backup and the successful candidate
- **AND** the failed or cancelled backup does not advance the GFS reference instant

#### Scenario: An expired backup is being copied

- **WHEN** retention removes a backup while its copy is being written to storage B
- **THEN** the backup disappears from the list and the upload stops
- **AND** the unfinished file stays in durable cleanup until deletion is confirmed or cleanup is explicitly abandoned
- **AND** if protection delays cleanup, the worker removes the file once protection permits it

### Requirement: Deleting a backup removes it and its file

Deleting a logical backup SHALL remove it from the backup list and SHALL request the deletion of the file of each of its copies in its storage, in one step. A completed, failed or cancelled backup SHALL be deletable subject to `backup-deletion-protection`, and the interface SHALL offer the delete action for each of them. A successful deletion SHALL interrupt any running copy. A refusal SHALL leave it running. A failed or cancelled backup whose files are already gone SHALL leave no pending file deletion behind. A backup that is running SHALL get `409` with `code` `already_running`, and a backup that a running restore reads SHALL get `409` with `code` `in_use`. Neither refusal SHALL change anything.

#### Scenario: A backup stays restorable during a legal hold

- **WHEN** a member with delete permission tries to delete a backup and `backup-deletion-protection` confirms a legal hold on one stored copy
- **THEN** the request returns 409 and restoring the backup still returns the original records

#### Scenario: A protected backup is still copying

- **WHEN** a user tries to delete a backup while another copy is being written and `backup-deletion-protection` confirms protection on a stored copy
- **THEN** the request returns 409 and the same upload can finish without a new attempt or a deletion request

#### Scenario: A restore reads the backup

- **WHEN** a member deletes a backup while a restore of it is running
- **THEN** the response is `409` with `code` `in_use`, and the backup is still listed

#### Scenario: A failed backup is deleted

- **WHEN** a member deletes a failed backup
- **THEN** the response is `204`, the backup is no longer listed, and no deletion of its files stays pending after the next file deletion pass
- **AND** deleting the backup queues no file: the file of a failed backup was queued for deletion when the backup failed

#### Scenario: A backup stored in three storages is deleted

- **WHEN** a member deletes a backup stored in A, B and C
- **THEN** the response is `204`, the backup is not listed, and the deletion of its file in A, B and C is requested

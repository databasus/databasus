# Spec Delta

## MODIFIED Requirements

### Requirement: A manual backup answers with the backup it started

Starting a backup of a database SHALL answer `202` with the new backup in the status `IN_PROGRESS`, and the backup SHALL appear in the database's backup list at once. When a backup of the database is already running, the request SHALL get `409` with `code` `already_running` and SHALL start nothing. When the storage list of the database's backup config is empty, or the database is a physical PostgreSQL database, which has no logical backups, the request SHALL get `400` with `code` `invalid_request` and SHALL start nothing.

#### Scenario: Starting a backup

- **WHEN** a member starts a backup of a database whose config's storage list contains a storage
- **THEN** the response is `202` with a backup in `IN_PROGRESS`, and reading that backup later shows `COMPLETED` with its size

#### Scenario: A backup is already running

- **WHEN** a member starts a backup of a database while another backup of it is running
- **THEN** the response is `409` with `code` `already_running`, and the database has still one backup in progress

#### Scenario: No storage

- **WHEN** a member starts a backup of a database whose storage list is empty
- **THEN** the response is `400` with `code` `invalid_request`, and the backup list is unchanged

### Requirement: Backups are listed newest first

The backup list of a database SHALL return its logical backups newest first, filtered by status and by a creation time before which they were made when the request names them. Each backup SHALL show its status, its fail message, its size, its duration, its encryption, the time it was made and its copies, each with its storage and status.

#### Scenario: Only failed backups

- **WHEN** a member lists a database's backups with the status filter `FAILED`
- **THEN** the response holds only its failed backups, newest first

#### Scenario: A backup stored in two storages

- **WHEN** a member lists the backups of a database whose completed backup is stored in A and waits for a copy in B
- **THEN** that backup lists a copy in A with the status `STORED` and a copy in B with the status `PENDING`

### Requirement: Retention removes the backups the policy no longer keeps

Databasus SHALL remove, on a regular check, the logical backups of each database that its config's retention no longer keeps, and SHALL request the deletion of the file of each of their copies in its storage. A backup that the policy drops but that is still running, or that a running restore reads, SHALL stay until a check after that work has ended. A running copy SHALL NOT hold the backup back: the copying is interrupted. A backup younger than one hour SHALL always be kept. The time period policy SHALL remove every backup older than the period. The count policy SHALL keep the newest completed backups up to the count. The grandfather-father-son policy SHALL select completed logical backups by the independent calendar rules in `backup-retention/gfs`, including completed weekly, monthly and yearly periods and protected current candidates. The count and grandfather-father-son policies SHALL keep failed and cancelled backups.

#### Scenario: Keeping the last five

- **WHEN** a database has seven completed backups older than one hour, and its config keeps the last five
- **THEN** after the next check its two oldest backups are no longer listed, and the deletion of the files of all their copies is requested
- **AND** deletion is requested for exactly one file of each copy of those backups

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
- **THEN** the backup disappears from the list, the copying is interrupted, and its file remains in no storage

### Requirement: Deleting a backup removes it and its file

Deleting a logical backup SHALL remove it from the backup list and SHALL request the deletion of the file of each of its copies in its storage, in one step. A completed, failed or cancelled backup SHALL be deletable, and the interface SHALL offer the delete action for each of them. Deleting a backup that is being copied to another storage SHALL be allowed and SHALL interrupt the copying. A failed or cancelled backup whose files are already gone SHALL leave no pending file deletion behind. A backup that is running SHALL get `409` with `code` `already_running`, and a backup that a running restore reads SHALL get `409` with `code` `in_use`. Neither refusal SHALL change anything.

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

### Requirement: Deleting a database deletes its logical backups in one step

Deleting a database SHALL remove all its logical backups, their copies, their restores and their download tokens in the deletion's step, and SHALL request the deletion of the file of each copy of those backups in its storage. When the deletion is refused or fails, every backup SHALL stay listed with its copies and no file SHALL be requested for deletion. When a deletion is refused is stated in the `databases` spec.

#### Scenario: A database with restored backups

- **WHEN** a member deletes a database with two logical backups, one of which was restored and has a download token
- **THEN** the response is `204`, and reading the backups, the restore and a download with the token each answers as for a backup, a restore or a token that does not exist
- **AND** deletion is requested for exactly one file of each copy of the two backups, the backup file itself

#### Scenario: A database with backups in two storages

- **WHEN** a member deletes a database whose backups are stored in A and B
- **THEN** the response is `204`, and the deletion of the files of each backup is requested in both A and B

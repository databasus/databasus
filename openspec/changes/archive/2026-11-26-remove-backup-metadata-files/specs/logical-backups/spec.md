## MODIFIED Requirements

### Requirement: Retention removes the backups the policy no longer keeps

Databasus SHALL remove, on a regular check, the logical backups of each database that its config's retention no longer keeps, and SHALL request the deletion of their files. A backup that the policy drops but that is still running, or that a running restore reads, SHALL stay until a check after that work has ended. A backup younger than one hour SHALL always be kept. The time period policy SHALL remove every backup older than the period. The count policy SHALL keep the newest completed backups up to the count. The grandfather-father-son policy SHALL select completed logical backups by the independent calendar rules in `backup-retention/gfs`, including completed weekly, monthly and yearly periods and protected current candidates. The count and grandfather-father-son policies SHALL keep failed and cancelled backups.

#### Scenario: Keeping the last five

- **WHEN** a database has seven completed backups older than one hour, and its config keeps the last five
- **THEN** after the next check its two oldest backups are no longer listed, and the deletion of their files is requested
- **AND** deletion is requested for exactly one file of each of those backups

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

### Requirement: Deleting a backup removes it and its file

Deleting a logical backup SHALL remove it from the backup list and SHALL request the deletion of its file, in one step. A completed, failed or cancelled backup SHALL be deletable, and the interface SHALL offer the delete action for each of them. A failed or cancelled backup whose files are already gone SHALL leave no pending file deletion behind. A backup that is running SHALL get `409` with `code` `already_running`, and a backup that a running restore reads SHALL get `409` with `code` `in_use`. Neither refusal SHALL change anything.

#### Scenario: A restore reads the backup

- **WHEN** a member deletes a backup while a restore of it is running
- **THEN** the response is `409` with `code` `in_use`, and the backup is still listed

#### Scenario: A failed backup is deleted

- **WHEN** a member deletes a failed backup
- **THEN** the response is `204`, the backup is no longer listed, and no deletion of its files stays pending after the next file deletion pass
- **AND** deletion is requested for exactly one file, the file of that backup

### Requirement: Deleting a database deletes its logical backups in one step

Deleting a database SHALL remove all its logical backups, their restores and their download tokens in the deletion's step, and SHALL request the deletion of every file of those backups. When the deletion is refused or fails, every backup SHALL stay listed and no file SHALL be requested for deletion. When a deletion is refused is stated in the `databases` spec.

#### Scenario: A database with restored backups

- **WHEN** a member deletes a database with two logical backups, one of which was restored and has a download token
- **THEN** the response is `204`, and reading the backups, the restore and a download with the token each answers as for a backup, a restore or a token that does not exist
- **AND** deletion is requested for exactly one file of each of the two backups, the backup file itself

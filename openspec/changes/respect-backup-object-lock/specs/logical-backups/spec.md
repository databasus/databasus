# Spec Delta

## MODIFIED Requirements

### Requirement: Retention removes the backups the policy no longer keeps

Databasus SHALL remove, on a regular check, the logical backups of each database that its config's retention no longer keeps, and SHALL request the deletion of the file of each of their copies in its storage. A backup that the policy drops but that is still running, or that a running restore reads, SHALL stay until a check after that work has ended. A running copy SHALL NOT hold the backup back: the copying is interrupted. A backup younger than one hour SHALL always be kept. The time period policy SHALL remove every eligible backup older than the period. The count policy SHALL keep the newest completed backups up to the count. The grandfather-father-son policy SHALL select completed logical backups by the independent calendar rules in `backup-retention/gfs`, including completed weekly, monthly and yearly periods and protected current candidates. The count and grandfather-father-son policies SHALL keep failed and cancelled backups.

The protection rules of `backup-deletion-protection` SHALL apply after ordinary selection. Protection SHALL NOT displace a newer count candidate or a retained calendar representative. A blocked candidate SHALL NOT stop unrelated cleanup.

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
- **THEN** the backup disappears from the list, the copying stops without publication and any protected unfinished file stays queued until protection ends and removal succeeds or cleanup is explicitly abandoned

#### Scenario: A secondary finishes during inspection

- **WHEN** a protected secondary publishes before the deletion transaction completes its final membership check
- **THEN** both retention and manual deletion recheck the published set, retention skips it and the manual request returns 409 with no new deletion obligations
- **AND** if deletion commits first instead, late publication fails and its file stays queued until protection ends

#### Scenario: Time and protection both constrain expiry

- **WHEN** a backup exceeds a seven-day retention but is protected for 30 days
- **THEN** it stays restorable until protection ends and the next eligible pass removes it
- **AND** a 30-day policy with seven days of protection still keeps the backup for 30 days

#### Scenario: An extra protected backup

- **WHEN** count or GFS drops a protected backup
- **THEN** the selected backups and that extra backup remain and unprotected expired backups can be removed

### Requirement: Deleting a backup removes it and its file

Deleting a logical backup SHALL remove it from the backup list and SHALL request the deletion of the file of each of its copies in its storage, in one step. An unprotected completed, failed or cancelled backup SHALL be deletable, and the interface SHALL offer the delete action for each of them. Deleting an eligible backup that is being copied to another storage SHALL be allowed and SHALL interrupt the copying. For a failed or cancelled backup, cleanup SHALL retire the original obligation only after confirmed absence or explicit abandonment. Inconclusive verification SHALL preserve it without duplication. A backup that is running SHALL get `409` with `code` `already_running`, and a backup that a running restore reads SHALL get `409` with `code` `in_use`. Neither refusal SHALL change anything.

The manual refusals of `backup-deletion-protection` SHALL apply before any interruption or removal.

#### Scenario: A restore reads the backup

- **WHEN** a member deletes a backup while a restore of it is running
- **THEN** the response is `409` with `code` `in_use`, and the backup is still listed

#### Scenario: A failed backup is deleted

- **WHEN** a member deletes a failed backup whose unfinished files are unprotected and accessible
- **THEN** the response is `204`, the backup immediately leaves the list and deletion adds no duplicate request for the already queued files
- **AND** the original obligation survives backoff and partial passes until successful cleanup confirms absence

#### Scenario: The storage cannot confirm absence

- **WHEN** a failed or cancelled backup is deleted after an interrupted upload and the provider denies the check for remaining versions
- **THEN** the catalog deletion succeeds and the original cleanup request remains pending without duplication until confirmed absence or explicit abandonment

#### Scenario: A backup stored in three storages is deleted

- **WHEN** a member deletes a backup stored in A, B and C
- **THEN** the response is `204`, the backup is not listed, and the deletion of its file in A, B and C is requested

#### Scenario: A protected logical backup

- **WHEN** an authorized member attempts to delete a completed backup with a protected copy
- **THEN** the operation returns 409 and all copies and their existing restore or download actions remain available
- **AND** SQLite and Files backups keep their download action without gaining a restore action

#### Scenario: Failed backup with protected unpublished data

- **WHEN** a member deletes the failed record while its unfinished upload remains protected
- **THEN** the response is 204 and the original cleanup obligation survives without duplication until protection ends and removal succeeds or cleanup is explicitly abandoned

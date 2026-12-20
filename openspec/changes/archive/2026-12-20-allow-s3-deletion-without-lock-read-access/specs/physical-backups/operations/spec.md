# Spec Delta

## MODIFIED Requirements

### Requirement: Deleting removes a backup and the backups built on it

Both full and incremental deletions SHALL satisfy `backup-deletion-protection`. On success, the system SHALL remove the selected backup and all its descendants and return `204`. If a removed backup is running, its row SHALL disappear before the response and its process SHALL stop afterwards.

An ID that names no full or incremental backup, the ID of a WAL segment included, SHALL get `404` with `code` `not_found` and SHALL delete nothing. The `physical-backup-wal-ranges` spec holds the scenario for a WAL segment.

#### Scenario: A manifest is protected

- **WHEN** a member with delete permission requests full backup deletion and `backup-deletion-protection` confirms protection on its manifest
- **THEN** the request returns 409 and the whole chain stays available

#### Scenario: A protected descendant blocks incremental deletion

- **WHEN** a member with delete permission requests incremental deletion and `backup-deletion-protection` confirms protection on a stored copy of a descendant
- **THEN** the response is 409 `backup_deletion_blocked`, the entire subtree stays restorable and no file deletion is queued
- **AND** after release a new request removes only that subtree and returns 204

#### Scenario: Deleting a full backup with incrementals

- **WHEN** a member deletes a completed full backup that has two incremental backups
- **THEN** the response is `204`, and neither the full backup nor its incremental backups are listed

#### Scenario: Deleting a running backup

- **WHEN** a member deletes a full backup that is running
- **THEN** the response is `204`, the list read right after it no longer shows the backup, and its `pg_basebackup` process ends

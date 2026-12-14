# Spec Delta

## MODIFIED Requirements

### Requirement: A database is deleted completely or not at all

Deleting a database while one of its logical backups or a restore of one of them is in progress SHALL get `409` with `code` `in_use` and SHALL delete nothing. Otherwise deleting a database SHALL remove, in one step, the database, its settings, its notifier attachments, its backup configs, its healthcheck config and attempts, and the records of its logical backups with their restores and download tokens, of its physical backups and of its WAL. It SHALL ask for the deletion of every stored file those records describe. When any part fails, nothing SHALL be removed. Only after the deletion has succeeded SHALL a running backup of the database be cancelled, its WAL streaming stopped and its replication slots dropped on the source server.

Before deleting a database with potentially protected backups, the interface SHALL warn that removal ends access through Databasus immediately and protected files may incur storage charges until cleanup succeeds. Object Lock alone SHALL NOT block database deletion. The deferred cleanup rules of `backup-deletion-protection` SHALL apply.

#### Scenario: Deleting a database with backups

- **WHEN** a member deletes a database that has unprotected logical backups in an available storage permitting inspection and deletion
- **THEN** the response is `204`, the database and its backups immediately leave the catalog and their files are queued
- **AND** the cleanup worker eventually removes the files and confirms absence

#### Scenario: Deleting a database with physical backups

- **WHEN** a member deletes a physical PostgreSQL database that has, in a storage, a full backup, incremental backups that continue each other, archived WAL segments and a timeline history file, and also has a WAL streamer, an in-flight claim and WAL stream samples
- **THEN** the response is `204`, no record of any of them remains, and the deletion of every file they name is requested

#### Scenario: Deleting a database with healthcheck attempts

- **WHEN** a member deletes a database that has a healthcheck config and recorded attempts
- **THEN** the response is `204`, and no healthcheck config or attempt of the database remains

#### Scenario: A logical backup is running

- **WHEN** a member deletes a database while its logical backup is in progress
- **THEN** the response is `409` with `code` `in_use`, and the database and its backups are still listed

#### Scenario: A restore of the database is running

- **WHEN** a member deletes a database while a restore of one of its backups is running
- **THEN** the response is `409` with `code` `in_use`, and the database and its backups are still listed

#### Scenario: A failure during the deletion

- **WHEN** the deletion of a database's backup records fails
- **THEN** the database and all its backups are still listed, and no backup file is removed

#### Scenario: Deleting a database that streams WAL

- **WHEN** a member deletes a physical PostgreSQL database with WAL streaming
- **THEN** the streaming stops, and the replication slots Databasus created on the source server are dropped after the database is gone

#### Scenario: Database with protected backups

- **WHEN** an authorized member confirms removal of an otherwise deletable database with a locked S3 backup
- **THEN** the database and backup leave the catalog, the response is 204 and the file remains queued until eligible

#### Scenario: Cancel removal with protected or unverified S3 data

- **WHEN** a member opens the deletion confirmation for a database with a locked or unverified S3 copy
- **THEN** it warns of immediate loss of access through Databasus and possible continuing charges
- **AND** cancellation leaves the database, backups and cleanup queue unchanged

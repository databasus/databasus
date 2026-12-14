# Spec Delta

## MODIFIED Requirements

### Requirement: A restore is checked before it starts and answers with itself

A request to restore a completed logical backup SHALL specify a target database of the same engine, connection parameters and engine-specific restore settings. Before responding, Databasus connects to the target through the configured SSH tunnel if present and detects the server version. Success returns `202` with the new operation in state `IN_PROGRESS`.

Databasus SHALL reject the following requests without starting an operation.

- For a SQLite backup, return `400 invalid_request` before connecting regardless of the target. Restore these backups by downloading them.
- For a file backup, return `400 invalid_request` before connecting regardless of the target. Restore these backups by downloading them as well.
- For an incomplete backup, a different target engine or an incompatible version, return `400 invalid_request`.
- For an unreachable target or failed authentication, return `400 database_connection_failed`.
- If another restore from the same source database is running, return `409 already_running`.
- When a required PostgreSQL archive exceeds available disk space, return `409` with `code` set to `insufficient_disk_space` and include required and free bytes in `detail`. Under `backup-streaming` this applies to requests for more than one core even if TimescaleDB limits execution to one job, excluded extensions, skipped user mappings and Windows clients 12 and 13.

#### Scenario: Starting a restore

- **WHEN** a member restores a completed PostgreSQL backup to a reachable server of the same major version
- **THEN** the response contains `202` and an operation in state `IN_PROGRESS`, and reading the operation after completion returns `COMPLETED`

#### Scenario: The target is unreachable

- **WHEN** the target host refuses the connection
- **THEN** the response contains `400 database_connection_failed` and no new operation exists

#### Scenario: A second restore of the same database

- **WHEN** a member requests a restore while another restore from the same database is running
- **THEN** the response contains `409 already_running`

#### Scenario: The backup is not completed

- **WHEN** a member requests a restore of a failed backup
- **THEN** the response contains `400 invalid_request` and no new operation exists

#### Scenario: A target of another engine

- **WHEN** a member tries to restore a PostgreSQL backup to MySQL
- **THEN** the response contains `400 invalid_request` and no new operation exists

#### Scenario: A target version that cannot take the backup

- **WHEN** a member tries to restore a PostgreSQL 17 backup to PostgreSQL 15
- **THEN** the response contains `400 invalid_request` and no new operation exists

#### Scenario: Not enough disk for a parallel restore

- **WHEN** a PostgreSQL restore requests more than one core and the backup exceeds free space
- **THEN** the response contains `409 insufficient_disk_space` with required and free bytes in `detail` and no new operation exists

#### Scenario: Restoring a SQLite backup through the API

- **WHEN** a member selects a reachable PostgreSQL target for a completed SQLite backup
- **THEN** the response contains `400 invalid_request`, no new operation exists and Databasus never connects to PostgreSQL

#### Scenario: Restoring a file backup through the API

- **WHEN** a member selects a reachable PostgreSQL target for a completed file backup
- **THEN** the response contains `400 invalid_request`, no new operation exists and Databasus never connects to PostgreSQL

#### Scenario: Insufficient space for an incompatible Windows client

- **WHEN** an unfiltered restore requests one core with Windows client 12 or 13 and the archive exceeds available space
- **THEN** the response contains `409 insufficient_disk_space` with required and free bytes in `detail`
- **AND** no new operation exists, the tool never starts and target data stays intact

#### Scenario: A compatible client needs no file

- **WHEN** the same valid request uses a streaming client and the archive exceeds available space
- **THEN** the response contains `202` and a new operation in state `IN_PROGRESS`

# Spec Delta

## MODIFIED Requirements

### Requirement: A restore is checked before it starts and answers with itself

Starting a restore of a completed logical backup SHALL name a target database of the backup's engine with its connection settings and the restore options of that engine. Before it answers, Databasus SHALL connect to the target, through its SSH tunnel when one is given, and detect its server version. The request SHALL then answer `202` with the new restore in the status `IN_PROGRESS`.

The request SHALL be refused, and SHALL start nothing, when:
- the backup is a backup of a SQLite database, whatever target the request names: `400` with `code` `invalid_request`, before any connection to the target, as the requirement "A SQLite backup is restored by downloading it, not through Databasus" states;
- the backup is a backup of a Files database, whatever target the request names: `400` with `code` `invalid_request`, before any connection to the target, as the requirement "A file backup is restored by downloading it, not through Databasus" states;
- the backup is not completed, the target is of another engine, or the target's version cannot take the backup: `400` with `code` `invalid_request`;
- the target cannot be reached or refuses the credentials: `400` with `code` `database_connection_failed`;
- a restore into the same database of the backup is already running: `409` with `code` `already_running`;
- a PostgreSQL restore that needs the archive as a file, because it runs with parallel jobs, excludes extensions or skips user mappings, lacks disk space: `409` with `code` `insufficient_disk_space`, whose detail names the bytes needed and the bytes free, as the `backup-streaming` spec states.

#### Scenario: Starting a restore

- **WHEN** a member restores a completed PostgreSQL backup into a reachable PostgreSQL server of the same major version
- **THEN** the response is `202` with a restore in `IN_PROGRESS`, and reading it later shows `COMPLETED`

#### Scenario: The target is unreachable

- **WHEN** a member restores a backup into a host that refuses the connection
- **THEN** the response is `400` with `code` `database_connection_failed`, and the backup has no new restore

#### Scenario: A second restore of the same database

- **WHEN** a member starts a restore of a backup while another restore of a backup of the same database is running
- **THEN** the response is `409` with `code` `already_running`

#### Scenario: The backup is not completed

- **WHEN** a member restores a backup that failed
- **THEN** the response is `400` with `code` `invalid_request`, and the backup has no new restore

#### Scenario: A target of another engine

- **WHEN** a member restores a PostgreSQL backup into a MySQL target
- **THEN** the response is `400` with `code` `invalid_request`, and the backup has no new restore

#### Scenario: A target version that cannot take the backup

- **WHEN** a member restores a backup of PostgreSQL 17 into a PostgreSQL 15 server
- **THEN** the response is `400` with `code` `invalid_request`, and the backup has no new restore

#### Scenario: Not enough disk for a parallel restore

- **WHEN** a member starts a parallel PostgreSQL restore of a backup larger than the free disk
- **THEN** the response is `409` with `code` `insufficient_disk_space`, its detail names the bytes needed and the bytes free, and the backup has no new restore

#### Scenario: Restoring a SQLite backup through the API

- **WHEN** a member starts a restore of a completed backup of a SQLite database and names a reachable PostgreSQL server as the target
- **THEN** the response is `400` with `code` `invalid_request`, the backup has no new restore, and no connection to the PostgreSQL server is opened

#### Scenario: Restoring a file backup through the API

- **WHEN** a member starts a restore of a completed backup of a Files database and names a reachable PostgreSQL server as the target
- **THEN** the response is `400` with `code` `invalid_request`, the backup has no new restore, and no connection to the PostgreSQL server is opened


## ADDED Requirements

### Requirement: A file backup is restored by downloading it, not through Databasus

Databasus SHALL NOT restore a backup of a Files database itself. The interface SHALL NOT offer a restore of a file backup and SHALL offer its download. The tooltip of the download button SHALL say that the file is a `.tar.gz` archive, that the built-in archive tools of Windows 11 and macOS open it, and that `tar -xzf` run as root on a Linux server extracts it with the original owners and modes.

#### Scenario: The list of file backups

- **WHEN** a user opens the list of backups of a Files database
- **THEN** a completed backup has a download button and no restore action

#### Scenario: The download tooltip

- **WHEN** a user points at the download button of a file backup
- **THEN** the tooltip, in the selected language, names the `.tar.gz` format, the built-in archive tools of Windows 11 and macOS, and the `tar -xzf` command run as root for the original owners and modes

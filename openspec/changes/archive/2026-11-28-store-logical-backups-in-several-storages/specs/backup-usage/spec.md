# Spec Delta

## MODIFIED Requirements

### Requirement: Backup usage is calculated from the retained catalog

Databasus SHALL calculate backup usage from the recorded sizes of the stored copies of retained completed logical backups, retained completed full and incremental physical backups, and committed archived WAL segments. Each stored copy of a logical backup SHALL contribute separately, because it takes space in its own storage. Each WAL segment SHALL contribute once, independently of how many backups depend on it. A database total SHALL cover that database's eligible records, including every stored copy; a storage total SHALL cover eligible records kept in that storage, across all databases. Neither total SHALL depend on list filters, pagination, or the storage list of a database's current configuration.

Running, failed and canceled backups, waiting, copying and failing copies, unpublished WAL uploads and pending file deletions SHALL NOT contribute. Removing an eligible catalog record SHALL remove its contribution even if file deletion has not finished. An empty eligible set SHALL yield zero. Reads SHALL NOT connect to the source database or storage provider to measure usage.

#### Scenario: All supported database kinds

- **WHEN** usage is read for physical PostgreSQL or logical PostgreSQL, MySQL, MariaDB or MongoDB with completed backups
- **THEN** the database total includes the recorded stored size of every eligible backup of that database
- **AND** physical PostgreSQL also includes its committed archived WAL

#### Scenario: Shared WAL

- **WHEN** two completed physical backups depend on the same committed WAL segment
- **THEN** the database and storage totals each include that segment's recorded stored size exactly once

#### Scenario: A storage contains backups from several databases

- **WHEN** one storage holds a stored copy of a completed logical backup of 100 MB, a completed physical backup of 200 MB and a committed WAL segment of 4 MB
- **THEN** its total usage is 304 MB
- **AND** records kept in another storage do not contribute

#### Scenario: A logical backup stored in two storages

- **WHEN** a completed logical backup of 100 MB is stored in A and B, and its copy in C is still waiting
- **THEN** the database total is 200 MB, the totals of A and B are 100 MB each, and the total of C is zero

#### Scenario: A copy fails to be stored

- **WHEN** a completed logical backup of 100 MB is stored in A, and its copy in B has the status `FAILING`
- **THEN** the database total is 100 MB, the total of A is 100 MB, and the total of B is zero

#### Scenario: A storage is removed from the list

- **WHEN** a completed logical backup of 100 MB is stored in A and B, and the user removes B from the list while the file in B is still awaiting deletion
- **THEN** the database total drops from 200 MB to 100 MB, the total of A stays 100 MB, and the total of B becomes zero

#### Scenario: A filtered page

- **WHEN** a database has 150 MB of eligible records and a filtered page contains only a 10 MB backup
- **THEN** the page reports a database total of 150 MB
- **AND** following its next-page cursor preserves the full database scope of the total

#### Scenario: Uploads and failed attempts

- **WHEN** a database has a completed 100 MB backup and running, failed or canceled attempts with recorded progress sizes
- **THEN** its total remains 100 MB until another backup completes
- **AND** a WAL upload contributes only after it is committed as archived

#### Scenario: Catalog removal precedes file cleanup

- **WHEN** a completed backup's catalog record is removed and its file is still awaiting deletion
- **THEN** subsequent totals exclude that backup

#### Scenario: Stored attribution differs from the current configuration

- **WHEN** a stored copy of a backup is kept in storage A, and the list of its database's current configuration is empty
- **THEN** that copy contributes to A

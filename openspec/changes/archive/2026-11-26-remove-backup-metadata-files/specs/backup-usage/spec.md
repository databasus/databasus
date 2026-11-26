## MODIFIED Requirements

### Requirement: Backup usage is calculated from the retained catalog

Databasus SHALL calculate backup usage from the recorded stored sizes of retained completed logical backups, retained completed full and incremental physical backups, and committed archived WAL segments. Each WAL segment SHALL contribute once, independently of how many backups depend on it. A database total SHALL cover that database's eligible records; a storage total SHALL cover eligible records whose recorded storage is that storage, across all databases. Neither total SHALL depend on list filters, pagination, or the storage selected in a database's current configuration.

Running, failed and canceled backups, unpublished WAL uploads and pending file deletions SHALL NOT contribute. Removing an eligible catalog record SHALL remove its contribution even if physical file cleanup has not finished. An empty eligible set SHALL yield zero. Reads SHALL NOT connect to the source database or storage provider to measure usage.

#### Scenario: All supported database kinds

- **WHEN** usage is read for physical PostgreSQL or logical PostgreSQL, MySQL, MariaDB or MongoDB with completed backups
- **THEN** the database total includes the recorded stored size of every eligible backup of that database
- **AND** physical PostgreSQL also includes its committed archived WAL

#### Scenario: Shared WAL

- **WHEN** two completed physical backups depend on the same committed WAL segment
- **THEN** the database and storage totals each include that segment's recorded stored size exactly once

#### Scenario: A storage contains backups from several databases

- **WHEN** one storage holds a completed logical backup of 100 MB, a completed physical backup of 200 MB and a committed WAL segment of 4 MB
- **THEN** its total usage is 304 MB
- **AND** records belonging to another storage do not contribute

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

- **WHEN** a retained backup names storage A and its database's current configuration names storage B
- **THEN** that backup contributes to A and not B

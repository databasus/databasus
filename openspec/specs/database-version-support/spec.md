# Database Version Support Specification

## Purpose

Defines which PostgreSQL, MySQL, MariaDB and MongoDB server versions Databasus accepts for backup, how the version it detects governs the tooling and the safety checks applied to that database, and how it behaves when it meets a server it ships no client for.

## Requirements

### Requirement: Supported MySQL server versions are accepted

The system SHALL accept a MySQL server reporting major version 5, 8, 9 or 26 when it ships a client for that server's release line on the running architecture, and SHALL record a version identity that names the line the server belongs to rather than its exact version.

#### Scenario: Add a MySQL server on a previously supported line

- **WHEN** an authorized user tests the connection to a reachable MySQL server reporting version 5.7, 8.0, 8.4 or 9.x with sufficient backup privileges
- **THEN** the connection test succeeds and the database records the matching version identity

#### Scenario: Add a MySQL server on the calendar scheme

- **WHEN** an authorized user tests the connection to a reachable MySQL server reporting version 26.7 with sufficient backup privileges
- **THEN** the connection test succeeds and the database records a version identity of 26 rather than the identity of an earlier line

#### Scenario: A later release inside the calendar line

- **WHEN** an authorized user tests the connection to a MySQL server on a release later than the newest 26.x client the product ships, while still inside the 26 line
- **THEN** the connection test succeeds, the database records the identity 26, and the shipped 26 client is used

#### Scenario: Managed MySQL reporting a vendor suffix

- **WHEN** the MySQL server reports its version with a vendor suffix, such as `26.7.0-cloud` on a managed instance
- **THEN** the system reads the version from the leading numbers and accepts the server

### Requirement: Supported MariaDB server versions are accepted

The system SHALL accept a MariaDB server reporting major version 5, 10, 11, 12 or 13, and SHALL record a version identity that names the line the server belongs to rather than its exact version.

#### Scenario: Add a MariaDB 13 server

- **WHEN** an authorized user tests the connection to a reachable MariaDB server reporting version 13.0 with sufficient backup privileges
- **THEN** the connection test succeeds and the database records a version identity of 13.0

#### Scenario: A later minor inside the MariaDB 13 line

- **WHEN** an authorized user tests the connection to a MariaDB server reporting a 13.x version later than the client the product ships for that line, such as 13.2 against a 13.0 client
- **THEN** the connection test succeeds and the server is served by the shipped 13 client, because the client and the server belong to the same release line

#### Scenario: Add a MariaDB server on a previously supported line

- **WHEN** an authorized user tests the connection to a reachable MariaDB server reporting version 5.5, 10.x, 11.x or 12.x with sufficient backup privileges
- **THEN** the connection test succeeds and the database records the matching version identity

### Requirement: A server on an unserved release line is refused, never dumped by a client from an older line

The system SHALL refuse a MySQL or MariaDB server whose release line no shipped client serves, and SHALL never dump such a server with a client from an earlier line, so that no backup is produced by a program from a generation that does not know the server's features. Within one release line the client may be older than the server: that gap is closed by refreshing the bundle, not by refusing the database.

#### Scenario: Server on a release line the product ships no client for

- **WHEN** an authorized user tests the connection to a reachable MySQL or MariaDB server whose release line is newer than every line the product ships a client for, such as a MariaDB 14.1 server while the newest MariaDB client serves the 13 line
- **THEN** the connection test fails, names the versions the product supports, and no database is added

#### Scenario: Server ahead of its client inside a served line

- **WHEN** an authorized user tests the connection to a server whose release line is served but whose own version is newer than the client shipped for that line, such as a MariaDB 13.2 server against a 13.0 client
- **THEN** the connection test succeeds and the database is served by that line's client

#### Scenario: Release line whose client exists on one architecture only

- **WHEN** an authorized user tests the connection to a server whose client is absent for the architecture the product runs on, such as MySQL 5.7 on an arm64 deployment
- **THEN** the connection test fails and reports that this version is unsupported on this architecture

#### Scenario: A database recorded before its client became unavailable

- **WHEN** a backup starts for a database whose recorded version has no client on the architecture the product now runs on
- **THEN** the backup fails with a message naming the version and the architecture, rather than with a missing-file error

#### Scenario: A newer client serves an older line by design

- **WHEN** a server's release line has no client of its own but a newer shipped client is designated to serve that line, as the modern MariaDB client serves every line from 10.2 up
- **THEN** the server is accepted and that client is used

### Requirement: An unusable server is rejected with a reason

The system SHALL refuse a server it cannot serve and SHALL name what it found, so that the user can correct the choice rather than discover the problem when a backup fails.

#### Scenario: MariaDB server added under the MySQL type

- **WHEN** an authorized user tests a connection to a MariaDB server while the database type is MySQL
- **THEN** the connection test fails, reports the version it found and directs the user to the MariaDB type

#### Scenario: Version string cannot be read

- **WHEN** the server answers the version query with a value the system cannot parse
- **THEN** the connection test fails and reports the value it received

#### Scenario: MySQL major below the supported range

- **WHEN** a MySQL server reports a major version below 5
- **THEN** the connection test fails and names the versions the system supports

#### Scenario: MariaDB major below the supported range

- **WHEN** a MariaDB server reports a major version below 5
- **THEN** the connection test fails and names the versions the system supports

### Requirement: The downgrade guard covers every accepted version

The system SHALL refuse to restore a backup taken from a newer server onto an older server for every PostgreSQL, MySQL, MariaDB and MongoDB version it accepts, including versions added after the guard was written. The guard SHALL compare the target's version with the version the backup was taken from, not with the version currently recorded for the backup's database.

#### Scenario: Restore a calendar-scheme MySQL backup onto an earlier line

- **WHEN** an authorized user requests a restore of a backup taken from a MySQL 26.x server onto a MySQL 9.x or 8.x server
- **THEN** the system refuses the restore and explains that the backup comes from a newer server

#### Scenario: Restore a MariaDB 13 backup onto MariaDB 12

- **WHEN** an authorized user requests a restore of a backup taken from a MariaDB 13.x server onto a MariaDB 12.x server
- **THEN** the system refuses the restore and explains that the backup comes from a newer server

#### Scenario: Restore a MongoDB 9 backup onto MongoDB 8

- **WHEN** an authorized user requests a restore of a backup taken from a MongoDB 9.x server onto a MongoDB 8.x server
- **THEN** the system refuses the restore and explains that the backup comes from a newer server

#### Scenario: Restore onto an equal or newer server

- **WHEN** an authorized user requests a restore of a backup onto a server of the same or a newer version identity
- **THEN** the system allows the restore

#### Scenario: Restore an earlier backup onto its own version after an upgrade

- **WHEN** a backup was taken while the database ran PostgreSQL 18, the server was then upgraded to 19 and backed up again, and an authorized user restores the first backup onto a PostgreSQL 18 server
- **THEN** the system allows the restore and the restore completes

#### Scenario: Restore a newer backup after a downgrade

- **WHEN** a backup was taken while the database ran MySQL 8.4, the server was then downgraded to MySQL 8.0 and backed up again, and an authorized user restores the first backup onto a MySQL 8.0 server
- **THEN** the system refuses the restore and the refusal names MySQL 8.4 as the backup's version and 8.0 as the target's

### Requirement: Backups of new versions use the modern transfer settings

The system SHALL apply the same network compression negotiation to newly supported MySQL versions as it applies to MySQL 8.0 and later, rather than falling back to the legacy setting reserved for MySQL 5.7.

#### Scenario: Back up a calendar-scheme MySQL server

- **WHEN** a backup of a MySQL 26.x database starts
- **THEN** the system negotiates compression from the modern algorithm set and falls back through it to an uncompressed transfer if the server or its proxy refuses

### Requirement: The displayed version is never blank

The system SHALL display a version for every MySQL and MariaDB database it accepted, for every version identity it can record.

#### Scenario: View a database on a newly supported version

- **WHEN** an authorized user views a MySQL 26.x or MariaDB 13.x database
- **THEN** the version field shows that version rather than an empty value

### Requirement: Supported MongoDB server versions are accepted

The system SHALL accept a MongoDB server reporting version 4.2 or later up to and including the 9 line, and SHALL record a version identity that is the server's major version alone, so that every release inside one major line shares one identity.

#### Scenario: Add a MongoDB 9 server

- **WHEN** an authorized user tests the connection to a reachable MongoDB server reporting version 9.0 with sufficient backup privileges
- **THEN** the connection test succeeds and the database records a version identity of 9

#### Scenario: A later minor inside the MongoDB 9 line

- **WHEN** an authorized user tests the connection to a MongoDB server reporting a 9.x version later than 9.0, such as 9.2
- **THEN** the connection test succeeds and the database records a version identity of 9

#### Scenario: Add a MongoDB server on a previously supported line

- **WHEN** an authorized user tests the connection to a reachable MongoDB server reporting version 4.2, 4.4, 5.x, 6.x, 7.x or 8.x with sufficient backup privileges
- **THEN** the connection test succeeds and the database records the server's major version as its identity

#### Scenario: A database recorded before this change

- **WHEN** the product starts with MongoDB databases recorded under identities 4 to 8, and a backup and a restore run for one of them
- **THEN** the database keeps its recorded identity, and the backup and the restore succeed with the shipped MongoDB client

### Requirement: A MongoDB server outside the supported range is refused with a reason

The system SHALL refuse a MongoDB server older than 4.2 or newer than the 9 line, and SHALL name the version it found and the range it supports, so that no backup is attempted against a server whose major line the shipped client's vendor compatibility statement does not list. Inside an accepted major line the server may be newer than the releases that statement names, such as 9.2 against a client listed for 9.0: that gap is closed by refreshing the client, not by refusing the database.

#### Scenario: MongoDB server below 4.2

- **WHEN** an authorized user tests the connection to a MongoDB server reporting version 4.0 or 3.6
- **THEN** the connection test fails, reports the version it found, names 4.2 as the minimum supported version, and no database is added

#### Scenario: MongoDB server above the newest supported line

- **WHEN** an authorized user tests the connection to a MongoDB server reporting version 10.0
- **THEN** the connection test fails, reports the version it found and the supported range, and no database is added

#### Scenario: MongoDB version string cannot be read

- **WHEN** the MongoDB server answers the version query with a value the system cannot parse
- **THEN** the connection test fails and reports the value it received

### Requirement: Supported PostgreSQL server versions are accepted

The system SHALL accept a PostgreSQL server for logical backups when it reports major version 12 or later and the product ships a client for that major. It SHALL record the major version alone as the version identity, so that every minor release of one major shares one identity and is served by that major's client.

#### Scenario: Add a PostgreSQL 19 server for logical backups

- **WHEN** an authorized user tests the connection to a reachable PostgreSQL 19 server with sufficient backup privileges, as a logical backup source
- **THEN** the connection test succeeds and the database records the version identity 19

#### Scenario: A later minor inside a served major

- **WHEN** an authorized user tests the connection to a PostgreSQL server reporting 19.3 while the product ships a 19.0 client
- **THEN** the connection test succeeds, the database records the identity 19, and the shipped 19 client is used

#### Scenario: View a PostgreSQL 19 database

- **WHEN** an authorized user views a PostgreSQL 19 logical backup database
- **THEN** the version field shows 19 rather than an empty value

### Requirement: A PostgreSQL server on a major without a shipped client is refused

The system SHALL refuse a PostgreSQL logical backup source whose major version has no shipped client, and SHALL never back it up with a client of an older major. The refusal SHALL name the major version it found and the versions the product supports, so the user learns that the product does not support that release yet rather than that the server is broken.

#### Scenario: A server on a major newer than every shipped client

- **WHEN** an authorized user tests the connection to a reachable PostgreSQL 20 server while the newest shipped client serves PostgreSQL 19
- **THEN** the connection test fails, reports that it found version 20 and names the supported versions, and no database is added

#### Scenario: A server below the supported range

- **WHEN** an authorized user tests the connection to a PostgreSQL 11 server as a logical backup source
- **THEN** the connection test fails, reports that it found version 11 and names the supported versions, and no database is added

### Requirement: SQLite is accepted by its file format, not by the version of programs on the server

The system SHALL accept any database in the SQLite 3 format that SQLite inside the SQLite reader opens, whether or not the server has `sqlite3` and whatever its version. The system SHALL NOT detect or store a version for a SQLite database. A file that is not a SQLite 3 database SHALL be refused by the connection test with the class `NOT_SQLITE_DATABASE`.

#### Scenario: A SQLite database has no version

- **WHEN** a member tests the connection to a SQLite database, creates it and reads it
- **THEN** neither the test response, nor the create response, nor the read response contains a database version or the version of the server's `sqlite3`

#### Scenario: An old-format file on a server without sqlite3

- **WHEN** the database was created by SQLite 3.7.17 with schema format 1 and sits on a server that has no `sqlite3`
- **THEN** the connection test passes, and the backup completes successfully

#### Scenario: A SQLite 2 file

- **WHEN** a member gives the path to a SQLite 2 database file
- **THEN** the connection test reports a failure with the class `NOT_SQLITE_DATABASE`

### Requirement: The recorded version follows the server at every logical backup

At the start of every logical backup of a PostgreSQL, MySQL, MariaDB or MongoDB database, the system SHALL read the server's version identity. When it differs from the recorded one, upwards or downwards, and the product serves it, the system SHALL record the new identity and SHALL dump with the client designated for it, without any action from the user.

#### Scenario: A PostgreSQL server upgraded from 18 to 19

- **WHEN** a database was saved while its server ran PostgreSQL 18, the server is upgraded to PostgreSQL 19, and a backup of the database starts
- **THEN** the backup completes, the database shows version 19, and the backup is restorable onto a PostgreSQL 19 server

#### Scenario: A PostgreSQL server downgraded from 19 to 18

- **WHEN** a database was saved while its server ran PostgreSQL 19, the server is replaced by a PostgreSQL 18 server with the same data, and a backup of the database starts
- **THEN** the backup completes, the database shows version 18, and the backup is restorable onto a PostgreSQL 18 server

#### Scenario: A MySQL server moved to another release line

- **WHEN** a database was saved while its server ran MySQL 8.0, the server is upgraded to MySQL 8.4 or downgraded back, and a backup starts
- **THEN** the backup completes with the client of the line the server now runs, and the database shows that line

#### Scenario: A MariaDB server moved to another release line

- **WHEN** a database was saved while its server ran MariaDB 10.11, the server is upgraded to MariaDB 11.4 or downgraded back, and a backup starts
- **THEN** the backup completes with the client designated for the line the server now runs, and the database shows that line

#### Scenario: A MongoDB server moved to another major

- **WHEN** a database was saved while its server ran MongoDB 7, the server is upgraded to MongoDB 8 or downgraded back, and a backup starts
- **THEN** the backup completes and the database shows the major the server now runs

#### Scenario: A minor update keeps the recorded version

- **WHEN** the server of a database recorded as PostgreSQL 18 is replaced by a PostgreSQL 18 server of another minor release, such as 18.0 by 18.1, and a backup starts
- **THEN** the backup completes, the database still shows 18, and no audit event about a version change is written

### Requirement: A version change found by a backup is written to the audit log

When a backup records a new version identity for a database, the audit log SHALL gain an event of the database's workspace without an author. The event SHALL name the database, the version recorded before and the version recorded now. A backup that finds the recorded version unchanged SHALL write no such event.

#### Scenario: The audit log shows an upgrade

- **WHEN** a backup finds that the server of the database `orders` now runs PostgreSQL 19 while 18 was recorded
- **THEN** the workspace's audit log shows an event without an author that names `orders`, version 18 and version 19

#### Scenario: An unchanged version writes no event

- **WHEN** a backup finds the version that is already recorded
- **THEN** the audit log gains no event about the database's version

### Requirement: A backup refuses a server the product cannot serve and keeps the recorded version

When the version a backup reads is one the product does not serve, the backup SHALL fail with the reason the version check of the connection test gives for that server. The recorded version SHALL stay unchanged, and no audit event about a version change SHALL be written.

#### Scenario: A PostgreSQL server replaced by an unsupported major

- **WHEN** the address of a database recorded as PostgreSQL 13 now reaches a PostgreSQL 11 server, and a backup starts
- **THEN** the backup fails with a message that reports version 11 and names the supported versions, and the database still shows 13

#### Scenario: A MySQL address now reaches a MariaDB 11 server

- **WHEN** the address of a MySQL database recorded as 8.0 now reaches a MariaDB 11.4 server, which reports major version 11, and a backup starts
- **THEN** the backup fails with a message that reports the unsupported MySQL major version 11 and the supported MySQL versions, and the database still shows 8.0

### Requirement: A dump refused for a server newer than its client says so

When `pg_dump` refuses a logical backup because the server's version is newer than the client's, the backup's fail message SHALL say that the server and the client versions do not match and SHALL contain the tool's error output. It SHALL NOT call the failure a connection or authentication error.

#### Scenario: The server is upgraded between the version check and the dump

- **WHEN** a backup reads PostgreSQL 18, and the server is upgraded to 19 before `pg_dump` connects
- **THEN** the backup fails with a message that says the server and client versions do not match, contains the `pg_dump` error output, and does not call the failure a connection or authentication error

### Requirement: A backup does not overwrite a version that changed after it read the record

A backup SHALL record the version it detected only while the database's recorded version is still the one the backup read before detecting. When a user's change saved another version in between, that version SHALL stay. The settings a user's change saved SHALL always stay, because a backup writes only the version.

#### Scenario: The user points the database at a server of another version during a backup

- **WHEN** a backup reads the recorded PostgreSQL 18 and detects 19 on the database's server, and before it records 19 the user saves the database with the address of a PostgreSQL 17 server
- **THEN** the database keeps the user's address and shows version 17

#### Scenario: The user points the database at a server of the same version during a backup

- **WHEN** a backup reads the recorded PostgreSQL 18 and detects 19 on the database's server, and before it records 19 the user saves the database with the address of another PostgreSQL 18 server
- **THEN** the database keeps the user's address, the backup records 19, and the next backup detects 18 on the new address, records 18 and completes with the PostgreSQL 18 client

### Requirement: A logical backup keeps the version it was taken from

Every completed logical backup of a PostgreSQL, MySQL, MariaDB or MongoDB database SHALL keep the version identity its dump was taken with. A backup cannot complete without one, because it detects the version before the dump starts. A later change of the database's recorded version, by a backup or by a user, SHALL NOT change the version of an earlier backup.

#### Scenario: An earlier backup after an upgrade

- **WHEN** a backup is taken while the database runs PostgreSQL 18, and the server is later upgraded to 19 and backed up again
- **THEN** the first backup is still treated as a PostgreSQL 18 backup and the second as a PostgreSQL 19 backup

### Requirement: An upgrade gives existing backups the version of their database

After an upgrade from a release whose logical backups kept no version, every existing logical backup of a PostgreSQL, MySQL, MariaDB or MongoDB database SHALL take the version identity recorded for its database at the moment of the upgrade. A database with a completed backup always has a recorded version, because a backup needs the database name and saving a database with a name records its version. No backup SHALL be lost or change its status, size, time or files.

#### Scenario: Backups made before the upgrade

- **WHEN** an instance with a PostgreSQL 17 database that has three completed backups is upgraded to this release
- **THEN** the three backups are treated as PostgreSQL 17 backups and stay listed unchanged

### Requirement: A Files database has no version

The system SHALL NOT detect, store or return a version for a Files database.

#### Scenario: A Files database has no version

- **WHEN** a member tests the connection to a Files database, creates it and reads it
- **THEN** neither the test response, nor the create response, nor the read response contains a version

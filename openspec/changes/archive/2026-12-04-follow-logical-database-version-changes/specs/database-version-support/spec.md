# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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

# Spec Delta

## ADDED Requirements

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

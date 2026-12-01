# postgresql-documentdb-databases Specification

## Purpose

Keeps users from taking PostgreSQL backups of DocumentDB collections, which restore without their collection catalog, and points them to adding the database as MongoDB, which backs the collections up completely.

## Requirements

### Requirement: A logical PostgreSQL database that stores DocumentDB collections is refused

When a logical PostgreSQL database is created, changed or has its connection tested, Databasus SHALL refuse it if the selected database has the DocumentDB extension and the backup would contain at least one DocumentDB collection. A test SHALL fail with the reason code `DOCUMENTDB_COLLECTIONS`, and creating or changing SHALL get `400` with `code` `database_connection_failed` and save nothing.

#### Scenario: A database with DocumentDB collections is tested as PostgreSQL

- **WHEN** a user tests a logical PostgreSQL connection to a database whose DocumentDB extension holds a DocumentDB collection
- **THEN** the test fails with the reason code `DOCUMENTDB_COLLECTIONS`

#### Scenario: A database with DocumentDB collections is added as PostgreSQL

- **WHEN** a user creates a logical PostgreSQL database for a database whose DocumentDB extension holds a DocumentDB collection
- **THEN** the response is `400` with `code` `database_connection_failed`, and no database is created

#### Scenario: A database saved before its first DocumentDB collection is changed

- **WHEN** a user changes the name of a logical PostgreSQL database that was saved while it had no DocumentDB collection and has one now
- **THEN** the response is `400` with `code` `database_connection_failed`, and the database keeps its stored name and settings

### Requirement: The refusal tells the user to add the database as MongoDB

The reason the server reports for the refusal SHALL say that the database stores DocumentDB collections and that it must be added to Databasus as MongoDB, through the address of its MongoDB-compatible gateway, instead of PostgreSQL. DocumentDB runs with or without FerretDB in front of it, so the reason SHALL NOT name FerretDB. It SHALL NOT contain `pg_dump`, `pg_restore` or `psql` either.

#### Scenario: The reason of a refused test

- **WHEN** a connection test is refused because the database stores DocumentDB collections
- **THEN** the reported reason contains "DocumentDB" and "MongoDB", and contains none of `FerretDB`, `pg_dump`, `pg_restore` and `psql`

### Requirement: Only the selected database and the backup's own scope count

The check SHALL look only at the selected database, not at other databases of the same server. A DocumentDB collection SHALL count as contained in the backup by the same rules the backup applies to its table, so a schema filter or a whole-table exclusion that leaves out every collection table SHALL let the database pass. A table whose data is excluded SHALL still count as contained.

#### Scenario: Another database on the same server

- **WHEN** a user tests a logical PostgreSQL connection to a database without the DocumentDB extension, on a server where another database holds DocumentDB collections
- **THEN** the test succeeds

#### Scenario: A schema filter leaves out the collections

- **WHEN** a user tests a logical PostgreSQL connection to a database that holds DocumentDB collections, with a schema filter that names only `public`
- **THEN** the test succeeds

#### Scenario: Whole-table exclusions leave out every collection table

- **WHEN** a user tests a logical PostgreSQL connection to a database that holds DocumentDB collections, whose whole-excluded tables match the table of every one of its DocumentDB collections
- **THEN** the test succeeds

#### Scenario: Only the rows of the collection tables are excluded

- **WHEN** a user tests a logical PostgreSQL connection to a database that holds DocumentDB collections, whose data-excluded tables match the table of every one of its DocumentDB collections
- **THEN** the test fails with the reason code `DOCUMENTDB_COLLECTIONS`

#### Scenario: The extension holds no collection yet

- **WHEN** a user tests a logical PostgreSQL connection to a database with the DocumentDB extension that holds no DocumentDB collection yet
- **THEN** the test succeeds

### Requirement: A backup of a database that stores DocumentDB collections fails before it reads data

A logical backup of a PostgreSQL database that the refusal applies to SHALL fail before it reads any data, with the refusal's reason as its fail message, and SHALL leave no backup file in any storage. It SHALL be recorded like any other failed backup, and notified when its backup config notifies on failed backups. This SHALL also hold for a database saved before it held a DocumentDB collection.

#### Scenario: A backup of a database saved before its first collection

- **WHEN** a backup starts for a logical PostgreSQL database that was saved while it had no DocumentDB collection, has one now, and whose backup config notifies on failed backups
- **THEN** the backup is recorded as failed with the refusal's reason as its fail message, the database's notifiers get the failure notification, and no backup file is stored

#### Scenario: A manual backup after the collections were left out

- **WHEN** a user starts a backup of a database that holds DocumentDB collections, with a schema filter that names only a schema of the user's own tables
- **THEN** the backup completes, and a restore of it has the tables of that schema with their rows

### Requirement: The health check and physical PostgreSQL ignore DocumentDB collections

The scheduled health check of a logical PostgreSQL database SHALL NOT apply the DocumentDB check, so a saved database that stores DocumentDB collections SHALL count as available while its server answers. A connection test of a physical PostgreSQL database SHALL NOT fail with the reason code `DOCUMENTDB_COLLECTIONS`, because a physical backup copies the collection catalog with the rest of the server.

#### Scenario: A saved database with DocumentDB collections is checked for availability

- **WHEN** the health check runs for a logical PostgreSQL database that was saved while it had no DocumentDB collection, has one now and answers
- **THEN** the attempt is recorded as `AVAILABLE`

#### Scenario: A server with DocumentDB collections is tested as a physical PostgreSQL database

- **WHEN** a user tests a physical PostgreSQL connection to a server where a database holds DocumentDB collections
- **THEN** the test reports no `DOCUMENTDB_COLLECTIONS` failure

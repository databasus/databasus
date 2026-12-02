# mysql-mariadb-logical-backup-scope Specification

## Purpose

Defines which tables a MySQL or MariaDB logical backup contains when the database lists included tables, excluded tables or both, what the backup carries besides tables, and how saving, testing, the privilege check, the size estimate and the form treat these lists.

## Requirements

### Requirement: Included tables limit the backup to those tables

A MySQL or MariaDB logical database SHALL have a list of included tables. When the list is empty, the backup SHALL contain every table and view of the database, as before. When it holds names, the backup SHALL contain only the tables and views it names, with their structure, rows and triggers, and a restore SHALL create only those. Each entry SHALL match one table or view by its exact name.

#### Scenario: One included table

- **WHEN** a MySQL database has the tables `orders`, `items` and `logs`, lists `orders` as an included table, a backup completes and that backup is restored into an empty database
- **THEN** the restored database has `orders` with its rows and has neither `items` nor `logs`

#### Scenario: Empty list backs up the whole database

- **WHEN** a MariaDB database has an empty list of included tables and a backup completes
- **THEN** a restore of that backup has every table and view of the database with their rows

#### Scenario: Triggers of included tables only

- **WHEN** a database lists `items` as an included table, has the triggers `trg_items` on `items` and `trg_logs` on `logs`, and its user may read triggers
- **THEN** a restore of its backup has the trigger `trg_items` and no trigger `trg_logs`

#### Scenario: Restore leaves other tables of the target alone

- **WHEN** a backup that includes only `orders` is restored into a database that already holds the tables `orders` and `customers`
- **THEN** `orders` holds the backed-up rows, and `customers` keeps its rows

### Requirement: Routines and events stay whole-database

A backup limited by included tables SHALL still contain the stored procedures, functions and events of the whole database, as a backup without the list does. The events of a MariaDB database whose events are excluded SHALL stay out of the backup.

#### Scenario: Procedure and event with an included table

- **WHEN** a MySQL database lists `items` as an included table and has the procedure `p_count` and the event `ev_clean`, and its user may read events
- **THEN** a restore of its backup has `p_count` and `ev_clean`

### Requirement: Excluded tables are taken out of the included tables

When a database lists both included and excluded tables, the backup SHALL contain the included tables that are not excluded. When the list of included tables is empty, the excluded tables SHALL be left out of the whole database, as before.

#### Scenario: Both lists

- **WHEN** a database lists `orders` and `items` as included tables and `items` as an excluded table
- **THEN** a restore of its backup has `orders` and no `items`

### Requirement: A selection that leaves no table is refused

Creating or updating a MySQL or MariaDB database whose included tables are all excluded SHALL get `400` with `code` `invalid_request` and a field problem on `includeTables`, SHALL change nothing and SHALL attempt no connection.

#### Scenario: Every included table is excluded

- **WHEN** a member saves a MySQL database with `orders` as an included table and `orders` as an excluded table
- **THEN** the response is `400` with `code` `invalid_request` and a problem on `includeTables`, and no connection is attempted

### Requirement: Included tables must exist and be visible

Creating, updating or testing the connection of a MySQL or MariaDB database SHALL fail when an included table that is not excluded does not exist in the database or is invisible to the connecting user. The error SHALL name every such table. An included table dropped after the save SHALL make the next backup fail with the dump tool's error, which names the table. Such a backup SHALL NOT complete without the table.

#### Scenario: Missing included table on a test

- **WHEN** a member tests a MySQL database that lists `orders` and `ordrs` as included tables, and only `orders` exists
- **THEN** the test reports a failure that names `ordrs`

#### Scenario: Included table dropped after the save

- **WHEN** a MariaDB database lists `orders` as an included table, `orders` is dropped and a backup starts
- **THEN** the backup fails, and its error names `orders`

#### Scenario: Missing table that is also excluded

- **WHEN** a member saves a database that lists `orders` and `ordrs` as included tables and `ordrs` as an excluded table, and only `orders` exists
- **THEN** the save succeeds

### Requirement: The privilege check covers only the backed-up tables

When a MySQL or MariaDB database is saved or has its connection tested, the check that the connecting user can read what the backup contains SHALL consider only the tables and views the backup will contain. A table that the lists leave out SHALL NOT make the check fail.

#### Scenario: Unreadable table outside the included tables

- **WHEN** a database lists `orders` as an included table, its user can read `orders` and has no read access to `salaries`
- **THEN** testing the connection succeeds

#### Scenario: Unreadable included table

- **WHEN** a database lists `orders` as an included table, and its user can see `orders` but lacks the `SELECT` privilege on it
- **THEN** testing the connection fails with an error that reports the missing `SELECT` privilege

### Requirement: The estimated size counts only the backed-up tables

The estimated database size of a MySQL or MariaDB logical backup SHALL sum the data and index size of only the tables the backup contains. Tables left out by the included list or by the excluded list SHALL NOT count.

#### Scenario: Large table outside the included tables

- **WHEN** a database lists `orders` as an included table and also holds a large table `logs`
- **THEN** the estimated size of its next backup is smaller than the size of `logs`

#### Scenario: Large excluded table

- **WHEN** a database with an empty list of included tables lists the large table `logs` as excluded
- **THEN** the estimated size of its next backup is smaller than the size of `logs`

### Requirement: Table names never act as dump tool options

An included table name SHALL reach the dump tool only as a table name, never as an option, whatever characters it holds. A name that looks like an option SHALL be treated as a table that does not exist.

#### Scenario: Included name shaped like an option

- **WHEN** a member tests a MySQL database that lists `--result-file=/tmp/out.sql` as an included table
- **THEN** the test reports a failure that names `--result-file=/tmp/out.sql` as a missing table, and no file `/tmp/out.sql` is created

### Requirement: The included list is saved, shown and copied

The included list SHALL be accepted when a MySQL or MariaDB database is created or updated, SHALL be returned when the database is read and SHALL be carried over when the database is copied. It SHALL accept entries pasted as one value separated by commas or new lines, SHALL drop surrounding whitespace and empty entries, and SHALL keep each entry once. A create or update request without the list SHALL save an empty list.

#### Scenario: Saving and reading the list

- **WHEN** a member saves a MySQL database with `orders, items` pasted as included tables
- **THEN** reading the database returns `orders` and `items` as two included tables

#### Scenario: Request without the list

- **WHEN** a script updates a MariaDB database that lists `orders` as an included table and leaves the included list out of the request
- **THEN** the database has an empty list of included tables, and its next backup contains the whole database

#### Scenario: Copying a database

- **WHEN** a member copies a MySQL database that lists `orders` as an included table
- **THEN** the copy lists `orders` as an included table

#### Scenario: Existing databases after the upgrade

- **WHEN** Databasus is upgraded and a MySQL or MariaDB database created before the upgrade is backed up
- **THEN** the database has an empty list of included tables, and its backup contains the same tables as before the upgrade

### Requirement: The form offers the included list

The backup settings of a MySQL or MariaDB database SHALL show an "Include tables" field directly above "Exclude tables" in the advanced settings, which SHALL open on their own when the list is not empty. The database page SHALL show the list under the same label when it is not empty. The restore target form SHALL NOT offer the field.

#### Scenario: Editing a database with included tables

- **WHEN** a member opens the edit form of a MariaDB database that lists `orders` as an included table
- **THEN** the advanced settings are open, and the "Include tables" field holds `orders` above the "Exclude tables" field

#### Scenario: Database page

- **WHEN** a member opens the page of a MySQL database that lists `orders` and `items` as included tables
- **THEN** the page shows `orders` and `items` under "Include tables"

#### Scenario: Restore target form

- **WHEN** a member opens the advanced settings of the restore target form for a MySQL backup
- **THEN** the form offers no "Include tables" field

### Requirement: The included list explains its limits

The tooltip of the "Include tables" field SHALL say that only the listed tables are backed up, that an empty list backs up the whole database, that names are exact, that procedures, functions and events are still backed up whole, and that a view needs its base tables in the list to restore. The label and the tooltip SHALL be available in every interface language.

#### Scenario: Reading the tooltip in another language

- **WHEN** a member with the interface in Russian hovers the tooltip of the "Include tables" field
- **THEN** the tooltip is in Russian and mentions exact names, whole-database procedures and events, and the base tables of a view

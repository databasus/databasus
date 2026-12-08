# physical-backups/slot-wal-limit Specification

## Purpose
Defines when Databasus requires the source to bound the WAL a replication slot may hold, so a slot left behind by a crashed, stopped or removed Databasus cannot fill the source's disk, and how Databasus proposes, checks and on request sets that bound.

## Requirements

### Requirement: Saving a physical database requires a slot WAL limit on its source

A slot WAL limit is any `max_slot_wal_keep_size` other than `-1`. Without one on the source, creating a physical PostgreSQL database of any backup type, or updating its name, settings or notifiers, SHALL get `400` with `code` `slot_wal_limit_missing` and save nothing. Without a slot WAL limit on the source, every connection test of a physical database SHALL fail with the reason `NO_SLOT_WAL_LIMIT`. Copying, moving and backup config saves do not connect and are not refused.

#### Scenario: Creating a database on a source without a limit

- **WHEN** a member creates a physical database with full backups on a source whose `max_slot_wal_keep_size` is `-1`
- **THEN** the answer is `400` with `code` `slot_wal_limit_missing`
- **AND** the database is not created

#### Scenario: Every backup type

- **WHEN** a member tests and then creates a physical database with full backups, with full and incremental backups, or with continuous WAL streaming, on a source whose `max_slot_wal_keep_size` is `-1`
- **THEN** each test fails with the reason `NO_SLOT_WAL_LIMIT`
- **AND** each creation gets `400` with `code` `slot_wal_limit_missing`

#### Scenario: Renaming a saved database whose source lost its limit

- **WHEN** a member renames a saved physical database whose source's `max_slot_wal_keep_size` was reset to `-1` after the database was created
- **THEN** the answer is `400` with `code` `slot_wal_limit_missing`
- **AND** the database keeps its name and settings

#### Scenario: Switching a saved database to streaming

- **WHEN** a member changes a saved physical database from full backups to continuous WAL streaming on a source without a slot WAL limit
- **THEN** the answer is `400` with `code` `slot_wal_limit_missing`
- **AND** the database keeps its backup type

#### Scenario: Copying and moving a database whose source has no limit

- **WHEN** a member copies a saved physical database whose source has no slot WAL limit, and moves it to another workspace
- **THEN** both succeed, because neither connects to the source

#### Scenario: Testing a saved database without a limit

- **WHEN** a viewer tests the connection of a saved physical database whose source has no slot WAL limit
- **THEN** the test fails with the reason `NO_SLOT_WAL_LIMIT` and a message that names `max_slot_wal_keep_size`

#### Scenario: Testing changed settings of a saved database

- **WHEN** a member tests unsaved settings that name a saved physical database and change its user name, on a source without a slot WAL limit
- **THEN** the test fails with the reason `NO_SLOT_WAL_LIMIT`

#### Scenario: Any limit is enough

- **WHEN** a member creates a physical database on a source whose `max_slot_wal_keep_size` is `1GB` or `100GB`
- **THEN** the slot WAL limit check passes

#### Scenario: Replication-only credentials

- **WHEN** a member creates a physical database with the credentials of a replication-only user on a source that has a slot WAL limit
- **THEN** the slot WAL limit check passes, because reading the limit needs no privilege beyond those credentials

### Requirement: Running backups are not stopped for a missing slot WAL limit

A saved physical database whose source has no slot WAL limit SHALL keep its scheduled backups and its WAL stream running. The scheduled healthcheck SHALL NOT check the limit, so the database's health status SHALL NOT change for that reason.

#### Scenario: A streaming database after its source lost the limit

- **WHEN** the source of a saved streaming database has its `max_slot_wal_keep_size` reset to `-1`
- **THEN** its WAL stream keeps receiving WAL and its next scheduled full backup runs

#### Scenario: Healthcheck without a limit

- **WHEN** the scheduled healthcheck probes a saved physical database whose source has no slot WAL limit
- **THEN** the probe does not fail for the missing limit

### Requirement: Databasus proposes a slot WAL limit sized from the database

The proposed limit SHALL be a quarter of the total size of the source's databases that the connecting user may connect to, at least 10 GB, rounded up to whole gigabytes as PostgreSQL counts them. A full backup needs the WAL the source writes while it runs, and that grows with the size of the database.

#### Scenario: A small cluster

- **WHEN** the source's databases total 20 GB
- **THEN** the proposed limit is 10 GB

#### Scenario: A medium cluster

- **WHEN** the source's databases total 100 GB
- **THEN** the proposed limit is 25 GB

#### Scenario: A large cluster

- **WHEN** the source's databases total 1 TB
- **THEN** the proposed limit is 256 GB

#### Scenario: A database the user may not connect to

- **WHEN** the source holds a 40 GB database the connecting user may connect to and a 400 GB database the user may not connect to
- **THEN** the proposed limit is 10 GB

### Requirement: The slot WAL limit of a source can be checked

Checking the slot WAL limit SHALL connect with the given settings and report the current limit, the proposed limit, whether the connecting user may set it, whether other replication slots exist, whether one holds more WAL than the proposed limit (false in recovery, where it cannot be measured), and whether the source is a managed PostgreSQL service, recognized by the platform roles of Amazon RDS, Azure or Google Cloud SQL. It SHALL change nothing.

#### Scenario: A self-managed source without a limit, checked as a superuser

- **WHEN** a member checks the slot WAL limit of a self-managed source without a limit, as a superuser, and the source has no other slots
- **THEN** the answer says that no limit is set, gives the proposed limit, says that the user may set it, that there are no other slots and that the source is not a managed PostgreSQL service

#### Scenario: A source with a limit

- **WHEN** a member checks the slot WAL limit of a source whose `max_slot_wal_keep_size` is `5GB`
- **THEN** the answer says that a limit of 5 GB is set

#### Scenario: A user without the privilege

- **WHEN** a member checks the slot WAL limit as a user who is neither a superuser nor granted `ALTER SYSTEM` on `max_slot_wal_keep_size`
- **THEN** the answer says that the user may not set the limit

#### Scenario: A non-superuser with the parameter privilege on a self-managed source

- **WHEN** a member checks the slot WAL limit of a self-managed source as a user who is not a superuser and is granted `ALTER SYSTEM` on `max_slot_wal_keep_size` and `EXECUTE` on `pg_reload_conf()`
- **THEN** the answer says that the user may set the limit and that the source is not a managed PostgreSQL service

#### Scenario: A non-superuser who cannot reload the configuration

- **WHEN** a member checks the slot WAL limit as a user granted `ALTER SYSTEM` on `max_slot_wal_keep_size` but not `EXECUTE` on `pg_reload_conf()`
- **THEN** the answer says that the user may not set the limit, because the new value would not apply without a reload

#### Scenario: A source with a cloud platform role

- **WHEN** a member checks the slot WAL limit of a source that has the `rds_replication` role
- **THEN** the answer says that the source is a managed PostgreSQL service

#### Scenario: A lagging replica

- **WHEN** a member checks the slot WAL limit of a source whose proposed limit is 10 GB and where the slot of a replica holds 12 GB of WAL
- **THEN** the answer says that other slots exist and that one of them holds more than the proposed limit

#### Scenario: A source in recovery

- **WHEN** a member checks the slot WAL limit of a source that is in recovery and has a replication slot of its own
- **THEN** the check succeeds and says that the user may not set the limit
- **AND** it says that other slots exist and that none holds more than the proposed limit

### Requirement: The slot WAL limit operations refuse targets they cannot serve

Checking and setting the slot WAL limit SHALL answer `400` with `code` `invalid_request` without connecting when the database is not physical PostgreSQL, and `400` with `code` `database_connection_failed` when the source cannot be reached. Neither SHALL record an audit event.

#### Scenario: A database that is not physical PostgreSQL

- **WHEN** a member checks or sets the slot WAL limit for a SQLite database
- **THEN** the answer is `400` with `code` `invalid_request`, no connection is attempted and no audit event is recorded

#### Scenario: An unreachable source

- **WHEN** a member checks or sets the slot WAL limit for settings whose host does not answer
- **THEN** the answer is `400` with `code` `database_connection_failed` and no audit event is recorded

### Requirement: Databasus sets the proposed slot WAL limit on request

Setting the slot WAL limit SHALL set `max_slot_wal_keep_size` to the proposed limit and apply it without restarting PostgreSQL. A source that already has a limit SHALL keep it, and the answer SHALL be `201` with that limit. Otherwise setting SHALL be refused with `409` and `code` `slot_wal_limit_not_settable`, changing nothing, when the user may not set it, the source is in recovery, another slot holds more than the proposed limit, or the source refuses `ALTER SYSTEM`.

#### Scenario: Setting the limit as a superuser

- **WHEN** a member sets the slot WAL limit of a self-managed source without a limit whose databases total 100 GB, as a superuser
- **THEN** the answer is `201` with a limit of 25 GB
- **AND** the source reports `max_slot_wal_keep_size` as `25GB` without a restart

#### Scenario: Setting the limit with the parameter privilege

- **WHEN** a member sets the slot WAL limit as a user granted `ALTER SYSTEM` on `max_slot_wal_keep_size` and `EXECUTE` on `pg_reload_conf()`, and nothing else
- **THEN** the answer is `201` and the source reports `max_slot_wal_keep_size` as the proposed limit

#### Scenario: A user without the privilege

- **WHEN** a member sets the slot WAL limit as a user without the privilege
- **THEN** the answer is `409` with `code` `slot_wal_limit_not_settable`
- **AND** the source's `max_slot_wal_keep_size` stays `-1`

#### Scenario: A replica would lose its slot

- **WHEN** a member sets the slot WAL limit as a superuser on a source whose proposed limit is 10 GB and where the slot of a replica holds 12 GB of WAL
- **THEN** the answer is `409` with `code` `slot_wal_limit_not_settable`
- **AND** the source's `max_slot_wal_keep_size` stays `-1` and the replica's slot is not lost

#### Scenario: A source in recovery

- **WHEN** a member sets the slot WAL limit of a standby without a limit, as a superuser
- **THEN** the answer is `409` with `code` `slot_wal_limit_not_settable`
- **AND** the standby's `max_slot_wal_keep_size` stays `-1`

#### Scenario: The source refuses ALTER SYSTEM

- **WHEN** a member sets the slot WAL limit as a superuser on a source started with `allow_alter_system = off`
- **THEN** the answer is `409` with `code` `slot_wal_limit_not_settable`
- **AND** the source's `max_slot_wal_keep_size` stays `-1`

#### Scenario: A limit is already set

- **WHEN** a member sets the slot WAL limit of a source whose `max_slot_wal_keep_size` is `2GB`, as a user without the privilege
- **THEN** the answer is `201` with a limit of 2 GB
- **AND** the source keeps `2GB`

### Requirement: Setting the slot WAL limit changes one setting and is audited

Setting the slot WAL limit SHALL change only `max_slot_wal_keep_size` on the source. It SHALL grant no privilege, create no role and change no other setting. Every newly set limit SHALL leave an audit event in the workspace that names the database, or says that it was set for a new database. A refused attempt, and an answer with a limit that was already set, SHALL leave no audit event.

#### Scenario: The source after the limit is set

- **WHEN** a member sets the slot WAL limit as a superuser
- **THEN** every other setting and every role's privileges on the source are as they were before

#### Scenario: Audit event for a saved database

- **WHEN** a member sets the slot WAL limit for a saved database named `prod-db`
- **THEN** the workspace's audit log holds an event that a slot WAL limit was set for `prod-db`

#### Scenario: Audit event for a database not saved yet

- **WHEN** a member sets the slot WAL limit from unsaved settings that name no saved database
- **THEN** the workspace's audit log holds an event that a slot WAL limit was set for a new database

#### Scenario: A refused attempt

- **WHEN** setting the slot WAL limit is refused
- **THEN** no audit event is recorded

### Requirement: A backup whose slot the limit dropped says which setting to raise

When a full or incremental backup fails and the source has marked its per-backup slot as lost, the backup's fail message SHALL say that the source dropped the WAL the backup needed because of `max_slot_wal_keep_size`, and that the setting must exceed the WAL the source writes during one full backup. The rest of the fail message SHALL stay as before.

#### Scenario: A full backup outgrows the limit

- **WHEN** a full backup runs on a source whose `max_slot_wal_keep_size` is smaller than the WAL written during the backup, and the backup fails
- **THEN** the backup's fail message names `max_slot_wal_keep_size` and says that it must exceed the WAL written during one full backup
- **AND** the fail message still contains the backup tool's exit status and the end of its error output

#### Scenario: A backup fails for another reason

- **WHEN** a full backup fails because the source rejects the backup tool's connection and its per-backup slot is not lost
- **THEN** the fail message does not mention `max_slot_wal_keep_size`

# Physical Backup Source Clusters Specification

## Purpose

Defines the source clusters of a physical PostgreSQL database: the PostgreSQL clusters its backups and WAL came from, when Databasus moves the database to a new cluster by itself after an upgrade or a downgrade, and how recovery, verification and retention stay inside one cluster.

## Requirements

### Requirement: Physical history belongs to one source cluster

A physical database SHALL have one current source cluster: the PostgreSQL cluster with the system identifier, major version and WAL segment size Databasus streams from. Every physical backup, WAL segment and timeline history file SHALL belong to the source cluster it was taken or received from, and SHALL keep it after the database moves to another one.

#### Scenario: Backups of two source clusters

- **WHEN** a database's FULL and WAL were taken from a PostgreSQL 17 cluster, and the database then moved to a PostgreSQL 18 cluster and took a FULL there
- **THEN** the 17 backup and WAL belong to the first source cluster, and the 18 backup to the second

### Requirement: A cluster of another major becomes the new source cluster

When an identity check reaches a cluster whose system identifier differs from the saved one and whose PostgreSQL major differs from the current source cluster's, upwards or downwards, and physical backups support that major, Databasus SHALL adopt it as the new source cluster without any action from the user. The identity checks that adopt are the start or reconnect of a WAL session, the preflight of a backup and the recheck after a failed backup stream.

#### Scenario: pg_upgrade from 17 to 18

- **WHEN** the source of a physical database is upgraded from PostgreSQL 17 to 18 with `pg_upgrade` and restarted at the same address
- **THEN** WAL streaming resumes from the PostgreSQL 18 cluster, the database shows version 18, and the WAL received from it belongs to the new source cluster

#### Scenario: A downgrade from 18 to 17 by dump and reload

- **WHEN** the address of a physical database recorded as PostgreSQL 18 now reaches a PostgreSQL 17 cluster loaded from a dump
- **THEN** Databasus adopts the 17 cluster as the new source cluster and streams WAL from it

### Requirement: Adoption takes over the database's identity

Adoption SHALL record the new cluster's system identifier, version and WAL segment size as the database's saved identity, make the new source cluster current and close the previous one, create the replication slot on the new cluster and, when the database streams WAL, start WAL streaming from it at once. Until an identity check adopts the cluster, a save of the database SHALL still be refused with `SYSTEM_IDENTIFIER_MISMATCH`.

#### Scenario: A database without a WAL stream notices the upgrade at its next backup

- **WHEN** the source of a physical database with backup type `FULL_INCREMENTAL` is upgraded from PostgreSQL 17 to 18, and a member starts a FULL backup
- **THEN** the backup's preflight adopts the 18 cluster, and the FULL of the 18 cluster completes

#### Scenario: Saving the database before the upgrade is noticed

- **WHEN** the user saves the settings of a physical database with backup type `FULL_INCREMENTAL` after its source was upgraded from 17 to 18 and before any backup ran
- **THEN** the save is refused with `SYSTEM_IDENTIFIER_MISMATCH`, as today

#### Scenario: Saving the database after the upgrade

- **WHEN** the user saves the settings of a physical database after Databasus adopted the upgraded cluster
- **THEN** the save's connection test passes against the adopted cluster

### Requirement: Adoption starts a new chain at once

Adopting a new source cluster SHALL request a FULL backup of it at once, as a slot rebuild does, so that the new cluster is restorable without waiting for the schedule. No incremental backup SHALL continue a chain of a previous source cluster.

#### Scenario: The first backup after adoption

- **WHEN** Databasus adopts a new source cluster for a database with backups turned on
- **THEN** a FULL of the new cluster starts on the next pass of the backup request job and completes

#### Scenario: An incremental backup is due right after adoption

- **WHEN** the schedule asks for an incremental backup before the first FULL of the new source cluster completed
- **THEN** a FULL of the new source cluster is taken instead, and no incremental backup references the previous source cluster's chain

### Requirement: Adoption is announced

Adopting a new source cluster SHALL send a notification through the database's notifiers when the database notifies about chain failures, naming the previous and the new PostgreSQL major. The workspace's audit log SHALL gain an event without an author that names the database and both majors. Neither SHALL contain a connection secret.

#### Scenario: A team is told about the new cluster

- **WHEN** Databasus adopts a PostgreSQL 18 cluster for the database `orders`, which was on 17 and notifies about chain failures
- **THEN** its notifiers receive a message naming `orders`, 17 and 18, and the audit log shows an event without an author naming the same

### Requirement: A new cluster of the same major is still refused

When the database's address reaches a cluster with another system identifier and the same PostgreSQL major as the current source cluster, Databasus SHALL refuse it and SHALL keep the rules for an unresolved system identifier mismatch, because an equal major does not show an upgrade.

#### Scenario: Another PostgreSQL 17 cluster behind the address

- **WHEN** the address of a physical database on PostgreSQL 17 now reaches an unrelated PostgreSQL 17 cluster
- **THEN** WAL reception and backups are refused with `SYSTEM_IDENTIFIER_MISMATCH`, scheduling pauses, and the source cluster does not change

### Requirement: A cluster of an unsupported major is refused with a reason

When an identity check reaches a cluster with another system identifier and another major that physical backups do not support, Databasus SHALL NOT adopt it, and the source cluster SHALL NOT change. A backup SHALL end as `CHAIN_BROKEN` with reason `SYSTEM_IDENTIFIER_MISMATCH` and an error message that names the version found and the versions physical backups support. WAL reception SHALL be refused with `SYSTEM_IDENTIFIER_MISMATCH`, and its chain-failure notification SHALL name the same versions.

#### Scenario: A downgrade to PostgreSQL 16

- **WHEN** the address of a physical database on PostgreSQL 17 now reaches a PostgreSQL 16 cluster
- **THEN** the next backup ends as `CHAIN_BROKEN` with `SYSTEM_IDENTIFIER_MISMATCH` and a message that reports version 16 and names PostgreSQL 17 to the newest shipped client as supported, scheduling pauses, the WAL stream is refused, and the database still shows 17

### Requirement: A pause for an unsupported major ends like any identity pause

Scheduling paused by a cluster of an unsupported major SHALL resume as for any system identifier mismatch: when a later FULL completes, either against the saved cluster or after Databasus adopts a cluster of a supported major. While scheduling is paused, only a WAL session or the preflight of an operator-requested FULL can adopt such a cluster; Databasus runs no other check.

#### Scenario: The address reaches a supported cluster again

- **WHEN** scheduling of a database that streams WAL paused because the address reached a PostgreSQL 16 cluster, and the address then reaches a PostgreSQL 18 cluster
- **THEN** the next WAL session adopts the 18 cluster, its requested FULL completes, and scheduling resumes

#### Scenario: A database without a WAL stream after the pause

- **WHEN** scheduling of a database with backup type `FULL_INCREMENTAL` paused because the address reached a PostgreSQL 16 cluster, the address then reaches a PostgreSQL 18 cluster, and a member starts a FULL
- **THEN** the FULL's preflight adopts the 18 cluster, the FULL completes, and scheduling resumes

### Requirement: The previous source cluster's archive stays restorable

Adoption SHALL keep every backup, WAL segment and history file of the previous source cluster. Completed WAL segments of the previous cluster still waiting in the local queue SHALL be archived into that cluster, and no WAL of the new cluster SHALL enter it.

#### Scenario: Queued WAL at the moment of the upgrade

- **WHEN** completed WAL segments of the PostgreSQL 17 cluster are still queued locally when Databasus adopts the 18 cluster
- **THEN** those segments are archived as WAL of the 17 source cluster, and a recovery to the latest moment of that cluster includes them

### Requirement: Recovery stays inside one source cluster

A restore set SHALL hold backups, WAL and history of one source cluster only. A restore of a chosen backup SHALL use that backup's source cluster. A restore to a target time SHALL use the newest source cluster with a completed FULL that ends at or before the target. A restore to the latest moment SHALL use the newest source cluster with a completed FULL.

#### Scenario: A target before the upgrade

- **WHEN** a viewer asks for a restore token to a time when the database still ran its PostgreSQL 17 cluster, after Databasus adopted the 18 cluster
- **THEN** the token is issued, the restore set holds only backups and WAL of the 17 cluster, and the recovered cluster contains the rows of that time

#### Scenario: A target after the first FULL of the new cluster

- **WHEN** a viewer asks for a restore token to a time after the first FULL of the 18 cluster completed
- **THEN** the token is issued and the restore set holds only backups and WAL of the 18 cluster

#### Scenario: The latest moment before the new cluster's first FULL

- **WHEN** a viewer asks for a restore token to the latest moment after Databasus adopted the 18 cluster and before its first FULL completed
- **THEN** the token is issued, and the restore set ends with the last archived WAL of the 17 cluster

#### Scenario: A WAL lookup cannot mix clusters

- **WHEN** the 17 cluster archived WAL on timeline 1 and the 18 cluster, created by `pg_upgrade`, archives WAL on timeline 1 at later positions
- **THEN** a recovery from a 17 backup never includes 18 WAL, and a recovery from an 18 backup never includes 17 WAL

### Requirement: The window between source clusters cannot be restored

A target after the last archived WAL of a closed source cluster and before the end of the first completed FULL of the next one SHALL get `409` with `code` `target_time_unreachable`, as a target behind a WAL gap does.

#### Scenario: A target inside the upgrade window

- **WHEN** a viewer asks for a restore token to a time after the last archived WAL of the 17 cluster and before the first FULL of the 18 cluster completed
- **THEN** the response is `409` with `code` `target_time_unreachable`

### Requirement: Timeline history belongs to its source cluster

Each source cluster SHALL keep its own timeline history. A history file of one source cluster SHALL NOT be reused, replaced or required by a restore set of another, even when both have the same timeline number.

#### Scenario: Timeline 2 in two source clusters

- **WHEN** the 17 cluster had been promoted to timeline 2 before the upgrade, and the 18 cluster created by `pg_upgrade` is later promoted to its own timeline 2
- **THEN** both histories of timeline 2 are published, and a restore set of each cluster holds only its own

### Requirement: Retention treats each source cluster's history on its own

Retention SHALL remove the backups and WAL of a closed source cluster by the database's retention policy, like any other chain that is not extendable. Only the current source cluster SHALL have an extendable chain. WAL of a source cluster SHALL be kept while a retained backup of that cluster needs it, and SHALL NOT be kept or removed because of backups of another source cluster.

#### Scenario: An old cluster's chain expires

- **WHEN** the retention policy keeps backups for 7 days and the last FULL of the closed 17 source cluster is older than that
- **THEN** retention removes the 17 backups and their WAL, and the backups of the 18 cluster stay

### Requirement: Existing physical history becomes the first source cluster

After an upgrade from a release without source clusters, every physical database SHALL have one current source cluster built from its recorded system identifier, version and WAL segment size, even when no system identifier is recorded, and every existing physical backup, WAL segment and history file SHALL belong to it. No backup, segment or history file SHALL be lost or change, and every restore token that the previous release could issue SHALL still be issued.

#### Scenario: A database with a chain before the upgrade

- **WHEN** an instance with a PostgreSQL 17 physical database that has a FULL, an incremental backup and archived WAL is upgraded to this release
- **THEN** all of them belong to the database's first source cluster, and a restore token to the latest moment is issued as before

#### Scenario: A database without a recorded system identifier

- **WHEN** an instance has a physical database with FULL backups and no recorded system identifier, and is upgraded to this release
- **THEN** its backups belong to its first source cluster, which has no system identifier and the database's recorded version

### Requirement: WAL queued at the upgrade reaches the first source cluster

Completed WAL segments still queued locally when Databasus is upgraded SHALL be archived into the database's first source cluster.

#### Scenario: WAL queued during the upgrade

- **WHEN** Databasus stops with completed WAL segments queued locally and starts again as this release
- **THEN** the queued segments are archived into the database's first source cluster

### Requirement: A new physical database gets its first source cluster before its first backup

A physical database created after the upgrade SHALL get its first source cluster from its saved identity when its first backup or WAL session needs one. Two such requests at once SHALL create one source cluster.

#### Scenario: The first backup of a new database

- **WHEN** a member adds a physical PostgreSQL 18 database and its first FULL completes
- **THEN** the FULL belongs to the database's only source cluster, which has the database's system identifier and version 18

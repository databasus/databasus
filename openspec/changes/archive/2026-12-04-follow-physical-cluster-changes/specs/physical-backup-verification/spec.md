# Spec Delta

## ADDED Requirements

### Requirement: A physical verification restores on the major of its source cluster

A physical verification SHALL restore its set on the PostgreSQL major of the source cluster the set comes from, not on the major currently recorded for the database. The claimed assignment SHALL name that major.

#### Scenario: A backup taken before an upgrade

- **WHEN** a member starts a manual verification of a FULL taken from the database's PostgreSQL 17 source cluster after Databasus adopted an 18 cluster
- **THEN** the claimed assignment names major 17, and the agent restores the FULL on the PostgreSQL 17 minor its release names

#### Scenario: An automatic verification after adoption

- **WHEN** an automatic verification runs after the first FULL of an adopted PostgreSQL 18 cluster completed
- **THEN** the claimed assignment names major 18, and the restore set holds only backups and WAL of the 18 cluster

## MODIFIED Requirements

### Requirement: An automatic physical verification restores the latest restorable moment

Every automatic verification of a physical database, after a backup or on a schedule, SHALL restore the same restore set the user gets when restoring to the latest restorable moment: the newest chain of FULL and INCREMENTAL, the WAL after it and the needed history files. The restore set SHALL be fixed when the agent starts receiving it, not when the verification is created, and its latest restorable moment SHALL be taken within the source cluster the verification was claimed for, even when a FULL of a newer source cluster completed in between.

#### Scenario: Chain with WAL after the last backup

- **WHEN** the database has a FULL, two INCREMENTAL on top of it and archived WAL after the second INCREMENTAL, and the agent starts the verification
- **THEN** the agent receives the FULL, both INCREMENTAL and the WAL after the second INCREMENTAL
- **AND** the verification succeeds if the cluster restores

#### Scenario: A backup completed while the verification waited for an agent

- **WHEN** the verification is created, then a new INCREMENTAL completes, and only after that the agent starts receiving the restore set
- **THEN** the restore set also contains the new INCREMENTAL

#### Scenario: Promoted timeline

- **WHEN** the source was promoted to timeline 2, the history of timeline 2 is published and WAL is archived without a gap through the fork point
- **THEN** the verification replays the WAL of timeline 2 and restores its last archived transactions

#### Scenario: A new cluster's FULL completes while the verification waits

- **WHEN** an automatic verification is claimed for the PostgreSQL 17 source cluster, then the first FULL of an adopted 18 cluster completes, and only after that the agent starts receiving the restore set
- **THEN** the restore set is the latest restorable moment of the 17 cluster, and the verification succeeds if that cluster restores

#### Scenario: Two source clusters of one major

- **WHEN** a database moved from a PostgreSQL 17 cluster to an 18 cluster and back to another 17 cluster, an automatic verification is claimed while the second 17 cluster is current, and the agent starts receiving the restore set
- **THEN** the restore set holds only backups and WAL of the second 17 cluster

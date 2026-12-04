# Spec Delta

## MODIFIED Requirements

### Requirement: Backup failures are rechecked for promotion
The system SHALL check PostgreSQL cluster identity again when a physical backup stream fails unexpectedly while the backup is still active.

#### Scenario: Promotion interrupts an incremental stream
- **WHEN** the live timeline advances past the timeline observed at incremental preflight and the stream fails
- **THEN** the system records the incremental as `ERROR` with reason `FAILOVER_DURING_BACKUP`
- **AND** the chain stays extendable, so the next due incremental backup applies the rules for continuing along the timeline line

#### Scenario: Stream failure on a chain that already crossed a promotion
- **WHEN** a chain's root FULL is on timeline 1, its newest incremental is on timeline 2, the live timeline stays 2 and an incremental stream fails
- **THEN** the system keeps the original stream failure and does not classify it as a promotion

#### Scenario: Promotion interrupts a FULL stream
- **WHEN** the timeline advances after FULL preflight and the stream fails
- **THEN** the system records the FULL as `ERROR` with reason `FAILOVER_DURING_BACKUP`

#### Scenario: Backup was canceled
- **WHEN** an operator or configuration change cancels the backup
- **THEN** the system preserves the cancellation result and does not classify it as a promotion

#### Scenario: Recheck cannot connect
- **WHEN** the second identity check fails
- **THEN** the system preserves the original backup result

#### Scenario: Cluster identity changed
- **WHEN** the second identity check reaches a cluster with a different system identifier and either the same PostgreSQL major or another major that physical backups do not support
- **THEN** the system records the backup as `CHAIN_BROKEN` with reason `SYSTEM_IDENTIFIER_MISMATCH`, whose message names the version found and the supported versions when the major differs, rejects that cluster and pauses automatic backup scheduling until a later FULL completes, either an operator-requested FULL against the expected cluster or the FULL that Databasus requests when it adopts a cluster of a supported major through a WAL session or an operator-requested FULL's preflight

#### Scenario: Operator requests a FULL after cluster identity changed
- **WHEN** automatic scheduling is paused by a system identifier mismatch and an operator requests a FULL
- **THEN** the system runs preflight again and refuses to write a backup unless the live system identifier matches the configured database

#### Scenario: Forced FULL still reaches a different cluster
- **WHEN** the operator-requested FULL is refused with `SYSTEM_IDENTIFIER_MISMATCH`
- **THEN** automatic backup scheduling remains paused

#### Scenario: Forced FULL fails without proving cluster identity
- **WHEN** an operator-requested FULL fails for another reason or is canceled
- **THEN** automatic backup scheduling remains paused because no later FULL has completed against the expected cluster

#### Scenario: Forced FULL reaches the expected cluster
- **WHEN** an operator-requested FULL completes against the configured system identifier
- **THEN** that newer completed FULL supersedes earlier mismatch results and normal automatic scheduling resumes

#### Scenario: Cluster identity and major changed
- **WHEN** the second identity check reaches a cluster with a different system identifier and another PostgreSQL major that physical backups support
- **THEN** the system adopts that cluster as the database's new source cluster, as the `physical-backups/source-clusters` spec defines, and records the backup as `CHAIN_BROKEN` with reason `SOURCE_CLUSTER_CHANGED`
- **AND** automatic backup scheduling is not paused

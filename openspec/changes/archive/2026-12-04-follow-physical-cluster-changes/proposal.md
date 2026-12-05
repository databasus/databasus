# Proposal

## Why

A physical PostgreSQL backup is bound to one cluster: Databasus records the cluster's system identifier once and refuses any other cluster at the database's address. A major version change always produces a new cluster. A check on 2026-12-04 showed that `pg_upgrade` from 17 to 18 gives the new cluster a new system identifier, starts it on timeline 1 and continues the WAL position after the old cluster's last one. A dump and reload starts a cluster whose WAL position begins again from the start. So after any upgrade or downgrade of its source, a physical database stops. WAL streaming and backups fail with `SYSTEM_IDENTIFIER_MISMATCH`, scheduling pauses, and saving the database again does not help, because the save checks the new cluster against the recorded identifier. Today the user's only way out is to create a new database in Databasus and lose the single history of backups.

## What Changes

- A physical database gets a sequence of source clusters. A source cluster is one PostgreSQL cluster the database was backed up from: its system identifier, PostgreSQL major and WAL segment size. Every physical backup, WAL segment and timeline history file belongs to one source cluster.
- When a physical database's address reaches a cluster with a different system identifier and a different PostgreSQL major, upwards or downwards, Databasus adopts it automatically as the database's new source cluster. It closes the previous source cluster, records the new identity, creates the replication slot on the new cluster, starts WAL streaming, requests an immediate FULL and notifies through the database's notifiers. A workspace audit event without an author records the change.
- A new cluster with the same major and a different system identifier keeps today's behavior: Databasus refuses it and pauses scheduling, because an equal major does not indicate an upgrade.
- A new cluster on a major that physical backups do not support, such as PostgreSQL 16 after a downgrade from 17, is refused. The backup failure and the chain-failure notification name the version found and the supported versions, and scheduling pauses.
- Databasus notices a new cluster at the start or reconnect of a WAL session, at a backup's preflight and at the recheck after a failed backup stream. A save of the database before that is still refused.
- Recovery stays inside one source cluster. A recovery point inside a closed source cluster restores from that cluster's chain and WAL. A point between the last WAL of a closed source cluster and the first FULL of the next one is refused like any other gap. The restore token answer names the PostgreSQL major of the restore set, the token keeps that source cluster until its download, and the recovery form uses the major for its commands.
- A physical verification restores on the major of the verified backup's source cluster. An automatic verification keeps the source cluster it was claimed for.
- Only a FULL of the current source cluster can head an extendable chain.
- WAL ranges in the physical backup list never span two source clusters, and the first range of a source cluster is not marked as following a gap.
- Retention treats a closed source cluster's backups and WAL like any other expired history.
- An upgrade of Databasus puts every existing physical backup, WAL segment and history file into a first source cluster built from the database's recorded identity.

## Out of scope

- Logical backups. They follow their server's version in the change `follow-logical-database-version-changes`.
- Recognizing a new cluster of the same major as an upgrade. Without a major change Databasus cannot tell an upgrade from a wrong address, so it keeps pausing.
- Restoring across a source cluster boundary, such as replaying WAL of one cluster onto a backup of another. PostgreSQL cannot do this.
- Switching a physical database to logical backups when its new major is below 17.
- Detecting the cluster change in scheduled health checks. Every upgrade restarts the source, WAL streaming reconnects at once, and the reconnect runs the identity check.
- Any change to how Patroni and CloudNativePG failovers are handled. They keep one system identifier and stay within one source cluster.
- Showing the source cluster in the physical backup list.

## Capabilities

### New Capabilities

- `physical-backups/source-clusters`: what a source cluster is, when Databasus adopts a new cluster automatically, what adoption does, what it refuses, how recovery and retention treat source clusters, and how existing history becomes the first source cluster.

### Modified Capabilities

- `postgresql-physical-backup-failover`: a system identifier change that comes with a major version change adopts a new source cluster instead of pausing scheduling.
- `physical-backups/wal-archiving`: identity verification refuses a foreign cluster of the same major, and accepts a cluster of another major only as a new source cluster whose WAL never enters the previous one.
- `physical-backups/wal-stream-monitoring`: adoption clears a recorded mismatch and does not leave the stream broken with `SYSTEM_IDENTIFIER_MISMATCH`, and the chain-failure notification for an unsupported major names the version found and the supported versions.
- `physical-backups/operations`: the restore token answer names the PostgreSQL major of its restore set, and the token keeps that source cluster until its download.
- `physical-backups/background-load`: only a FULL of the current source cluster can head an extendable chain.
- `physical-backup-wal-ranges`: ranges end at a source cluster boundary, the newest range grows only within its source cluster, and gap marking compares segments within one source cluster.
- `physical-backup-verification`: a physical verification restores on the major of the verified backup's source cluster, and an automatic one takes the latest moment within the source cluster it was claimed for.

## Impact

- Backend: the physical backup, WAL streaming, restore set and retention code of the `backups` module, a trusted change of a physical database's identity in the `databases` module, and physical verification planning in the `verification` module. The change answers to `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.
- HTTP contract: the response of `createPhysicalRestoreToken` gains the required field `postgresqlVersion`, typed by the existing `PostgresqlVersion` schema. Adding a response field breaks no client. The WAL statistics contract does not change.
- Internal database: a migration adds the source cluster table and a source cluster reference to physical backups, WAL segments and history files, changes their uniqueness keys to include it, and builds the first source cluster from existing data.
- Frontend: the physical recovery form takes the PostgreSQL major from the restore token answer instead of the database's settings.
- Documentation: `docs/glossary.md` gains "Source cluster", with adoption and current and closed source clusters, next to "History generation", and `docs/architecture.md` "Physical backups" describes the source cluster as the boundary of WAL continuity.

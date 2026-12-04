# Proposal

## Why

The verification agent can restore only logical backups. A user of physical PostgreSQL backups does not learn whether the FULL and INCREMENTAL chain assembles and the WAL replays to the end until a real restore is needed. A physical restore is more complex than a logical one: the chain, WAL, timelines and the configuration inherited from the source. An error in it is therefore more likely, and finding that error before an outage matters more.

The change builds on `run-verification-without-network`: the restore container already has no network, and the agent works with the database only through exec.

## What Changes

- An automatic verification restores a physical PostgreSQL database to its latest restorable moment: the newest FULL and INCREMENTAL chain plus the WAL after it. This is the same set a user gets when restoring to the latest moment.
- The restored cluster is checked:
  - the chain is assembled, and each backup is checked against its manifest;
  - an automatic verification replays WAL and promotes; a manual backup verification restores the chosen backup to its end; a manual WAL verification replays WAL up to the moment and promotes;
  - the WAL position reached is compared with the expected end of the set, so corrupted WAL in the middle does not pass silently;
  - the agent connects to each database of the cluster and collects a summary: the number of databases, their total size, and the number of schemas and tables;
  - page checksums are verified if they are enabled on the source.
- The schedule for a physical database has two modes:
  - **after each backup**, with the kinds chosen in a multi-select dropdown: FULL, INCREMENTAL or both, with only FULL by default;
  - **on a schedule**, with the same editor as logical verifications; each run restores the latest moment.

  Preset: on a schedule, daily at 04:00. Automatic verification stays off by default, as it is now.
- A manual verification starts from a FULL or INCREMENTAL row in the physical backup list, as it does for logical backups. It restores the chosen backup with its chain and without the WAL after it. This is the same set a user gets when restoring from that backup.
- A manual verification also starts from a WAL range row. It restores the database to the end of that range: the FULL, the INCREMENTAL backups before it and the WAL, stopping at the latest moment a user can restore to from that WAL. The moment is fixed at start.
- The "Verifications" tab and the verification section of the settings appear for physical PostgreSQL databases.
- The server assigns physical verifications only to agents that report at claim that they can run them. Agents of the previous version receive only logical ones until they self-update.
- The source configuration from the backup does not control the startup: the agent substitutes its own access rules, disables library loading and prevents the server in the container from archiving WAL or connecting to the source.
- The recovery script moves into the PostgreSQL engine code, so that both the server and the agent use it. It gains a flag that checks backups against their manifests.
- `zstd` is added to the `databasus/verification-postgres` image.
- **BREAKING** in `openapi.yaml`:
  - in `Verification` and `VerificationDetails`, the `backupId` field becomes nullable, because an automatic physical verification is not tied to one backup; `method` appears, along with an optional `physical` block holding the restored moment `restoredToAt`, the database count `databaseCount` and the checksum state `checksumsStatus`;
  - `VerificationConfigInput` and `VerificationConfig` gain `afterBackupKinds` with the enum `PhysicalBackupKind` (`FULL`, `INCREMENTAL`).

  Compatible: `StartVerificationInput.backupId` becomes optional and may name a physical backup, an optional `walSegmentId` appears, and a request sets exactly one of them; `PhysicalBackupListRow` gains `lastWalSegmentId` of the WAL range. Logical verifications respond as before. The `no_restorable_backup` code already exists in `ProblemCode`.
- In `agent.yaml`, compatible with previous agents:
  - `ClaimRequest` gains an optional `canVerifyPhysicalBackups` flag;
  - `VerificationAssignment.backupId` becomes nullable, and an optional restore moment `targetTime` appears;
  - `AssignedDatabase` gains a `postgresqlPhysical` variant with `version` and `username`;
  - `VerificationReport` gains an optional `physical` block with `reachedLsn`, `databaseCount` and `checksumsStatus`.
- **BREAKING** in the schema: `verification_runs.backup_id` becomes nullable, the row gains a verification method, and the details of a physical verification live in the `verification_runs_physical` table, linked to the row by the composite key `(run_id, method)`.
- The `backups` module publishes an event about a completed physical backup inside the completion transaction, whether or not the notifier is called.

## Capabilities

### New Capabilities

- `physical-backup-verification`: what a verification of a physical database restores, when it starts, which checks it runs, how it reports the result, which agents receive it, how the startup of a cluster from a backup is isolated, and how it appears in the interface.

### Modified Capabilities

- `backup-verification`: the verification config gains a choice of physical backup kinds for the "after each backup" mode and its own preset for a physical database; a physical verification does not fall back to the official image; the rules for parallel jobs and the disk budget messages apply to logical verification.
- `verification-container-resources`: the readiness timeout does not apply while the restored cluster of a physical verification replays WAL and its server is alive.

## Impact

- Server:
  - `verification` module: the registry of verification methods, the config, the scheduler, the start after a backup, a manual start from a physical backup and from a WAL range, claim and the disk plan, the restore set stream, report handling, notifications;
  - `backups` module: the physical backup completion event in the completion transaction; serving a restore set to the latest moment, from a chosen backup or to the moment of a WAL range without a user token; the restore moment of a WAL range `GetPhysicalWalSegmentTargetTime`; `lastWalSegmentId` in the physical backup list; a batch estimate of set sizes; a batch read of physical backups `GetPhysicalBackups`;
  - `databases` module: the batch read `GetPostgresqlPhysicalVerificationSettings` with the version, the connection role and the WAL segment size of physical databases;
  - a migration of the `verification_runs` schema and the new details table.
- PostgreSQL engine code: the recovery script moves to `internal/engines/postgresql/physical`.
- Agent: an execution branch for physical verification in `runner`, the cluster startup and the checks in the container, the flag in claim.
- The `openapi.yaml` and `agent.yaml` contracts, the generated clients and the frontend types.
- The image `backend/cmd/verification-agent/images/postgres/Dockerfile`.
- Frontend: `frontend/src/pages/databases/verification/`, the verification action in `frontend/src/pages/databases/physical-backups/`, the tabs and the settings section of a database, and the dictionaries of all interface languages.
- Documentation: the "Verification agent" and "Data" sections in `docs/architecture.md` (an exception to the `RESTRICT` rule for a historical record's reference to a backup or a WAL segment), and `docs/glossary.md` for the new term and refined definitions of "Verification", "Backup method", "Restore peak" and "Disk budget".
- The change answers to the root `AGENTS.md`, `backend/AGENTS.md` (including "Verification agent" and "Migrations") and `frontend/AGENTS.md`.

## Out of scope

- Verifying a restore to an arbitrary moment that a member enters: a manual WAL verification restores only the end of the chosen range.
- A deep verification that replays all WAL from the FULL, bypassing INCREMENTAL backups.
- `pg_amcheck` and other checks of table contents.
- Per-table statistics for physical verification: the catalog is copied from the source as is, and its row estimates say nothing about the restore.
- A verification status on individual physical backups in their list: the result of a manual verification is visible on the "Verifications" tab.
- Protection against retention deleting artifacts while the set is being read: such a verification fails on the agent side and is retried.
- Moving the logical backup completion event into the publisher's transaction.
- Loading the source's extension libraries, including TimescaleDB, inside the verification cluster.
- Changing the behavior of logical verifications, apart from the shared code and the contract fields named above.
- MySQL, MariaDB and MongoDB.

# Design

## Context

The motivation is in proposal.md, section Why. This change applies after `run-verification-without-network`: the restore container is created without a network, and the agent runs all SQL through the `psql` package and exec. Paths below are relative to `backend/` unless they start with another top-level directory.

How verification works now:

- A verification row in `verification_runs` requires a `backup_id` with a foreign key to `backups_logical` (`migrations/20261029122104_move_verification_into_module.sql`, `fk_verification_runs_backup`). The `Verification` entity mirrors this (`internal/modules/verification/internal/verifications/verification.go:9-37`).
- The config (`internal/modules/verification/internal/configs/config.go:9-45`) knows the modes `INTERVAL` and `AFTER_BACKUP`. Saving does not look at the database type (`configs/service.go:67-112`).
- A verification after a backup arrives through the `OnLogicalBackupCompleted` event (`internal/app/wiring.go:66-68`, `verifications/after_backup_service.go:14-75`) and replaces pending automatic verifications. The logical event is published after commit, and handler errors are only logged (`internal/modules/backups/internal/logical/backup_run_service.go:87`, `:293-300`). This departs from the rule in `docs/architecture.md`, "How modules talk", under which handlers run in the publisher's transaction.
- The scheduler (`verifications/scheduler_service.go:29-98`) takes the latest logical backup.
- Claim (`verifications/claim_service.go:38-115`) takes up to one hundred pending verifications (`LockOldestPendingTop100`), finds only logical backups for them and plans disk through `PlanRestore` (`verifications/restore_plan.go:35-88`). Physical databases are filtered out by an empty logical version (`claim_service.go:84`, `scheduler_service.go:60`, `assigned_database.go:22-41`).
- The stream for the agent serves the decrypted dump (`verifications/report_service.go:16-41`, `agentapi/handler.go:86-104`). The report checks the minimum size of the restored database (`report_service.go:123-150`).
- A manual start accepts `StartVerificationInput{backupId}` and looks up only a logical backup (`verifications/service.go:78-113`, `lookup_service.go:11-21`).
- The agent accepts only `POSTGRES_LOGICAL` (`internal/agent/runner/runner.go:351-366`). The restore container runs initdb from the image, and `Spawn` waits for an answer to the readiness query for no longer than `containerReadyTimeout`, 60 seconds (`internal/agent/container/manager.go`).
- The agent distinguishes two kinds of failure. A report with a tool exit code means a backup failure, and the server does not retry the verification. A report without an exit code means an agent-side fault (`AgentSetupFailed`), and the server retries the verification. A reached disk budget is reported without an exit code (`internal/agent/runner/job_execution.go`).

Physical backups:

- `chains.ResolveRestoreSet(ctx, databaseID, nil)` builds the "latest moment" set from the catalog alone (`internal/modules/backups/internal/physical/chains/restore_set_service.go:52`). The set knows FULL, INCREMENTAL, WAL segments, history files and `LastIncludedStopLSN`, but not the size of the data directory.
- `chains.ResolveRestoreSetForBackup(ctx, databaseID, backupID)` builds the "from this backup" set: a FULL without INCREMENTAL, or an INCREMENTAL with its FULL and the preceding INCREMENTAL backups, without WAL (`restore_set_service.go:296`). The user restore from a backup row uses it: a token with `BackupID` checks the set when issued (`physical/restore_token_service.go:35-38`) and opens the stream from it (`restore_stream_service.go:100-104`). Backups are taken with `--wal-method=fetch` (`internal/engines/postgresql/physical/base_backup.go:195`), so such a set is consistent at the `stop_lsn` of its last backup without external WAL.
- `ResolveRestoreSet(ctx, databaseID, &targetTime)` builds a restore set for a point in time: the chain whose FULL completed no later than the moment, the INCREMENTAL backups completed by then, and the WAL after the last of them. A user token with `TargetTime` checks the set when issued, and the script receives the moment through the `--target-time` flag and writes `recovery_target_time` with `recovery_target_action = 'promote'` if the set contains WAL (`restorestream/recovery_script.sh:844-901`). The restorable moment by WAL is the time of the segment's last transaction minus one microsecond: point-in-time recovery stops before the first transaction later than the target, and that transaction must be in the set's WAL (`chains/timeline_line_walk.go:77-83`). The time of the last transaction is stored on the segment in `LastTransactionAt`.
- A WAL row in the physical backup list is a range of consecutive segments. Its ID is the ID of the earliest segment, and its end grows with new segments (`catalog/backup_list.go:10-17`). The WAL row has no actions of its own (`PhysicalBackupActions.tsx:29-31`).
- In the physical backup list, completed FULL and INCREMENTAL backups have restore and delete actions, while logical backups also have a restore verification with confirmation (`frontend/src/pages/databases/physical-backups/ui/PhysicalBackupActions.tsx`, `frontend/src/pages/databases/logical-backups/ui/LogicalBackupActions.tsx`).
- The set stream opens only with a user token (`physical/restore_stream_service.go:24-97`). It registers the stream in a per-database counter (`restorestream/running_streams.go:12-49`), because of which storage deletion answers `409 in_use` (`physical/storage_list_change_service.go:49`), and writes a tar: `full/base.tar<ext>`, `incr-N/base.tar<ext>` with `backup_manifest`, `wal/<seg>.zst`, `wal/*.history`, `RECOVERY_TARGET_TIMELINE`, `MANIFEST.sha256` (`restorestream/writer.go:35-124`).
- Only a FULL has `RawSizeMb`, and it equals the sum of `pg_database_size` of the source's databases (`backuping/run_backup.go:65-67`, `engines/postgresql/physical/source.go:57-70`). `BackupSizeMb` is the compressed size, and WAL segments have `CompressedSizeMb`.
- Completion of a physical backup goes through `catalog/backup_lifecycle_service.go:79` (`Complete`, the transition transaction) and is published to no one. After it only the notifier is called, and only under the `options.IsCallNotifier` flag (`backuping/run_backup.go:119-136`).
- The recovery script lives in `internal/modules/backups/internal/physical/restorestream/recovery_script.sh` and is served to the user as is. It assembles the chain with `pg_combinebackup`, cleans up inherited configuration and writes `restore_command`, `recovery.signal` and `recovery_target_timeline`, but does not start the cluster. It does not delete intermediate files: the disk keeps the set file, the unpacked set, the unpacked backups in `bundle/recon`, the assembled data directory and the unpacked WAL segments in `databasus_wal_restore` inside it. The pg17–pg19, Patroni and CloudNativePG e2e scenarios run it through the `internal/app/apptest/physicaltest` helpers.
- The version of a physical database is read only one at a time and with decryption of the settings (`internal/modules/databases/internal/providers/connection_settings.go:48-61`). The source's WAL segment size is stored on the physical database in `databases_postgresql_physical.wal_segment_size_bytes`.

The frontend shows the "Verifications" tab and the verification section only for `POSTGRES_LOGICAL` (`frontend/src/pages/databases/ui/DatabaseComponent.tsx:103`, `:134-136`, `frontend/src/pages/databases/lib/getDatabaseTab.ts:9-10`, `frontend/src/pages/databases/settings/ui/DatabaseConfigComponent.tsx:237`, `:443-455`).

Constraints:

- `backend/AGENTS.md`, "Verification agent": the agent imports only `lib`, `engines` and the `agent.yaml` client, and talks to containers only through the Docker Engine API.
- `backend/AGENTS.md`, "Engines and providers", and `docs/architecture.md`, "Engines": a consumer maps the database type to an implementation in one registry and branches on the type nowhere else.
- `docs/architecture.md`, "How modules talk": modules communicate through `module.go`, sets of records are read by batch methods, and event handlers run in the publisher's transaction.
- `docs/architecture.md`, "Data", and `backend/AGENTS.md`, "Migrations": invariants live in the schema, a variant row references its parent with the composite key `(id, type)`, and an enum is stored as `TEXT` or `TEXT[]` without a `CHECK` on the values.
- `docs/architecture.md`, "HTTP API": agent operations normally stay compatible with the previous release, because the agent is not updated at once.

## Goals / Non-Goals

**Goals:**

- A physical verification follows the same path as a logical one: verification row, claim, stream, report, notifications, retries.
- The cluster is restored from the same restore set and with the same configuration preparation that the user gets.
- Corrupted WAL, a damaged backup and a damaged page produce a failure, not a success.

**Non-Goals:**

- A separate protocol or a separate queue for physical verifications.
- Protecting the restore set from retention while it is read.
- Moving the logical backup-completed event into the publisher's transaction.

## Decisions

### 1. What a verification restores: the latest moment, a chosen backup or the end of a WAL range

An automatic verification, after a backup or on schedule, answers the question "will the database restore now". The mode and the trigger decide only when to create it. What to restore is decided when the agent opens the stream: the server calls `ResolveRestoreSet(databaseID, nil)` and writes the expected WAL end and the set's latest restorable moment into the verification details. A verification after an INCREMENTAL gets that INCREMENTAL, because it is the newest backup of the chain, and the WAL after it as well.

A manual verification starts from a backup row, as with logical backups, and answers the question "will this backup restore". When the stream starts, the server calls `ResolveRestoreSetForBackup(databaseID, backupID)`, the same set the user gets when restoring from this backup. The set has no WAL, so the script does not write `recovery.signal`, and on startup the server goes through ordinary crash recovery using `backup_label` and the WAL the backup itself contains. The expected end is the `stop_lsn` of the chosen backup. The restored moment is the backup's completion time (`CompletedAt`). This is an approximation: the cluster is consistent at `stop_lsn`, while `CompletedAt` is recorded slightly later, after the backup is uploaded. The catalog does not store the time that corresponds to `stop_lsn`, and the member can recognize the completion time from the backup list. Backups completed after the chosen one do not enter the set.

A manual verification of a WAL range answers the question "will the database restore to the end of this WAL". The start names the last segment of the range that the member saw in the list, and the server fixes the recovery moment (target time) at once. The count starts from the anchor backup: the newest completed backup of the chain whose `stop_lsn` on the timeline line is no further than the start of the segment. The range between INCREMENTAL 1 and INCREMENTAL 2 is therefore counted from INCREMENTAL 1, not from the newer INCREMENTAL 2, which already contains this WAL. The moment is the restorable moment by WAL from the anchor backup to the end of the segment, under the same rule as the choice of moment in the user restore: the time of the last transaction in this WAL minus one microsecond, or, without transactions, the completion time of the anchor backup. The moment is no earlier than the completion of the anchor backup, so `ResolveRestoreSet` for this moment includes the same backup. The moment is stored in the verification details. When the stream starts, the server calls `ResolveRestoreSet(databaseID, &moment)`, that is, the same set the user gets when restoring to this moment, and the agent passes the moment to the script through `--target-time`. Recovery stops at the moment and promotes. Segments archived later and new backups do not change the moment: the set for a past moment takes only backups completed by then. If the WAL up to the end of the segment has no transactions but later WAL does, the set still carries that WAL, as for the user, and recovery stops at the completion time of the anchor backup before the first later transaction. The set has no WAL only if there is not a single transaction after the anchor backup.

In all three cases the set is built when the stream starts, not at creation or claim.

If there is no set, the verification fails without a retry. For an automatic verification this is `ErrNoChainForRestore`, and the message says that the database has no restorable backup. For a manual backup verification this is a deleted chosen backup or a deleted backup it builds on, and the message says that the chosen backup is no longer available. For a manual WAL range verification the fixed moment has stopped being restorable, for example because the FULL under it or the WAL copies before it were deleted, and the message says that the chosen WAL no longer restores. This is checked in two places: claim does not assign a candidate without a set estimate and fails it at once (decision 12), and opening the stream catches a set that disappeared between claim and stream. A retry would achieve nothing: a deleted backup will not come back, and a set will appear only with a new FULL, which is a different verification.

Rejected alternatives:

- **An automatic verification after a backup restores exactly that backup without WAL.** Then WAL would not be checked at all, while what matters more to the user is that the latest state restores.
- **Verifying a WAL range up to the end of its last segment by LSN.** PostgreSQL may not reach a `recovery_target_lsn` target at the end of the last segment: the segment's last record often ends before the segment's end, and recovery fails with "recovery ended before configured recovery target was reached". The restorable moment by the time of the last transaction is already proven by the user restore.
- **The server finds the end of the range from its ID itself.** The range grows, and its end at start time may differ from what the member saw. Besides, the server would have to repeat the list grouping that splits WAL by backups.
- **A manual start per database for the latest moment.** The member chooses a backup in the list, as with logical backups, and wants to know whether that particular backup restores. Automatic verifications already check the latest moment.
- **Fixing the set at creation or claim.** A backup may complete between claim and the start of the stream, and retention may delete an old one. The set at stream time is fresher and matches what the agent actually receives.
- **Cancelling a verification without a set.** Cancellation in this module means a user action or turning off the schedule; a failure says more honestly that there was nothing to verify, and it goes into the failure notification.

### 2. Schema: a method on the verification row and a table of physical verification details

Migration:

- `verification_runs.method TEXT NOT NULL DEFAULT 'LOGICAL'` and `UNIQUE (id, method)`;
- `verification_runs.backup_id` becomes nullable, with the constraint `CHECK ((method = 'LOGICAL') = (backup_id IS NOT NULL))`. This ties required fields together rather than restricting enum values, so the "Migrations" rule allows it;
- the table `verification_runs_physical`:
  - `run_id UUID NOT NULL` — the primary key;
  - `method TEXT NOT NULL DEFAULT 'PHYSICAL'`;
  - `FOREIGN KEY (run_id, method) REFERENCES verification_runs (id, method) ON DELETE CASCADE` — the composite key prevents attaching details to a logical row;
  - `backup_id UUID NULL` — the chosen backup of a manual backup verification;
  - `target_time TIMESTAMPTZ NULL` — the fixed recovery moment of a manual WAL verification;
  - `CHECK (backup_id IS NULL OR target_time IS NULL)` — a tie between required fields; for an automatic verification both are empty. The segment from the start request is not stored: it is needed only to compute the moment, and `target_time` identifies a manual WAL verification;
  - `expected_end_lsn TEXT NULL`, `reached_lsn TEXT NULL`, `restored_to_at TIMESTAMPTZ NULL`, `database_count INTEGER NULL`, `checksums_status TEXT NULL` (`VERIFIED` or `DISABLED_ON_SOURCE`).
- `verification_configs.after_backup_kinds TEXT[] NOT NULL DEFAULT '{}'`.

`verification_runs_physical.backup_id` has no foreign key to `backups_physical`: the verification must outlive the deletion of the backup, while a `RESTRICT` foreign key would block deletion and retention, `CASCADE` would delete the verification history together with the backups, and `SET NULL` would erase which backup was verified. The "References between modules" rule in `docs/architecture.md`, "Data", requires `RESTRICT` for a reference to another module's table, so this change adds an exception there for a historical record (decision 15). The code of the `verification` module never relies on a backup with this ID existing: the stream and claim ask the `backups` module for the set, and a missing set means a deleted backup. `Verification.backupId` in the API takes its value from `verification_runs.backup_id` for a logical verification and from `verification_runs_physical.backup_id` for a physical one. `physical.restoredToAt` of a pending WAL verification is taken from `target_time`.

Verifications of a database being deleted are deleted by the `OnDatabaseDeleting` handler of the `verification` module. A logical row is removed by the cascade from its logical backup, while a physical row references no backup. Without the handler, the `RESTRICT` foreign key from `verification_runs` to `databases` would prevent deleting a database with physical verifications.

Rejected alternatives:

- **A separate table of physical verifications.** The queue, claim, retries, cancellation, deletion together with the database and the list work on `verification_runs`. A second table would double that code.
- **Physical verification columns directly in `verification_runs`.** Five nullable columns that are always empty on a logical row. Just as backup configs are split into `backups_configs_logical` and `backups_configs_physical` (`docs/architecture.md`, "Data"), the method's details live in their own table.

### 3. Registry of verification methods

The `verifications` package gets a verification method interface with implementations for `POSTGRES_LOGICAL` and `POSTGRES_PHYSICAL` and one registry that maps the database type to an implementation. The interface covers everything that differs:

- the default and validation of the config;
- choosing candidates for the scheduler and for the start after a backup;
- validating the target of a manual start;
- the disk plan for a batch of claim candidates and building the assignment;
- opening the stream for the agent;
- validating the report and writing the details.

A database type without an implementation is not verified: the config is saved, but the scheduler and claim skip it, as they skip physical databases now. The existing branches on an empty logical version (`claim_service.go:84`, `scheduler_service.go:60`, `assigned_database.go:22-41`) move into the registry.

Rejected alternative: **conditions on the method in every service.** The "Engines and providers" rule forbids branching on the type outside the registry, and there would be seven such places.

### 4. Config: a backup kinds field instead of `oneOf`

`VerificationConfigInput` and `VerificationConfig` get `afterBackupKinds: PhysicalBackupKind[]` with the enum `[FULL, INCREMENTAL]`. The method implementation validates the field: for a logical database it is empty, for a physical one with the after-backup mode enabled it is non-empty. INCREMENTAL is accepted even for a database whose backup type currently has no INCREMENTAL: the backup type may change later, and the verification config does not depend on it. The interface simply does not offer this checkbox to such a database.

Rejected alternative: **`oneOf` by the database's method.** The method is a property of the database, not of the config, and all other fields are shared. `oneOf` would repeat the whole schema for one field and complicate the form on the frontend.

### 5. Manual start by a `backupId` of any method or by `walSegmentId`

`StartVerificationInput` gets an optional `walSegmentId` field, and `backupId` becomes optional. A request sets exactly one of them, otherwise the answer is `400` with `code` `invalid_request` and both fields in `errors`. An old client still sends only `backupId`, so the change is compatible.

By `backupId` the service looks up the backup through the method registry: first a logical one through `GetLogicalBackups`, then a physical one through the new batch `GetPhysicalBackups(ctx, backupIDs)` of the `backups` module, which returns the backup's database, kind and status. An unknown backup answers `404`, as now. The physical method requires the status `COMPLETED`, otherwise `409 backup_not_completed`. There is no separate set check at start: a completed backup always has a set, since a foreign key prevents deleting a FULL while it has an INCREMENTAL, and a catalog constraint requires both positions on a completed backup. A backup deleted after the start is caught by claim and the stream (decision 1). The one-manual-verification-per-database rule (`409 already_running`) is shared by both methods and by the WAL verification.

By `walSegmentId` the service calls the new `backups` module method `GetPhysicalWalSegmentTargetTime(ctx, walSegmentID)`, which returns the segment's database and the recovery moment from decision 1. Any segment of the database is accepted, and the moment is computed up to its end; the list passes the last segment of the range. An unknown segment gives "not found", and the start answers `404`, like an unknown backup. Access to the segment's database is checked before the answer, and a segment of a database the member cannot manage also gets `404`, like a backup of such a database. Inside, `chains` takes the newest chain on whose timeline line the segment lies and whose FULL finished no later than the segment's start, picks the anchor backup from decision 1 and walks the WAL after it with the same `walkTimelineLine` walk, starting from the `stop_lsn` and the completion time of the anchor backup, but only up to the end of the segment. If the walk did not reach the end of the segment because of a gap or a segment without a stored copy, there is no moment, and the start answers `409 no_restorable_backup`. Otherwise the moment is the walk's `ReachableTime`. Then `chains` checks that `ResolveRestoreSet(databaseID, &moment)` builds a set, as issuing a user token for a point in time does. The verification is created with `target_time`.

Rejected alternatives:

- **A separate `databaseId` field or a separate operation for a physical backup.** A backup ID already names both the database and the method unambiguously, and the frontend calls one operation from both backup lists.
- **Starting a WAL verification by a `targetTime` moment.** Then the frontend would have to know the restorable moment rule, while the list shows when segments were received, not the time of transactions. A segment names the end unambiguously, and the server computes the moment by the same rule as the user restore.
- **A separate operation for WAL.** The permissions, the one-manual-verification rule and the answer are the same as for a start by backup.

### 6. The physical backup-completed event is published in the transaction

The `backups` module gets `SubscribeToPhysicalBackupCompleted` with the event `{BackupID, DatabaseID, Kind}`. The event is published inside the transaction of the transition to `COMPLETED` (`catalog/backup_lifecycle_service.go`, `Complete`) regardless of the notifier flag, as the "How modules talk" rule requires. The handler of the `verification` module checks the mode and the selected kinds, replaces pending automatic verifications and creates a new one in the same transaction. If the handler returns an error, the transition rolls back, and the backup does not become completed without its verification. `internal/app/wiring.go` subscribes the module.

Rejected alternatives:

- **Publishing after commit, like the logical event.** A handler error then loses the verification with one log line, and the architecture rule does not allow that.
- **Polling the catalog from the verification scheduler.** The `verification` module would read the backup tables on a schedule and store a "last seen backup".

### 7. Set stream for the agent without a user token

The `backups` module exports `OpenPhysicalRestoreSetForVerification(ctx, PhysicalRestoreSetSubject{DatabaseID, BackupID *uuid.UUID, TargetTime *time.Time})`. The "latest moment" target sets neither a backup nor a moment, the "chosen backup" target sets a backup, and the "WAL range moment" target sets a moment; setting both is not allowed. In the same transaction as the user stream, it takes the config lock, builds the set, registers the stream in the per-database counter and returns the set writer together with a summary: the expected WAL end and the restored moment. Without a backup or a moment, `ResolveRestoreSet(databaseID, nil)` builds the set, and the restored moment is the set's latest restorable moment. With a backup ID, `ResolveRestoreSetForBackup` builds the set, and the restored moment is the completion time of the chosen backup (decision 1). With a moment, `ResolveRestoreSet(databaseID, &moment)` builds the set, and the restored moment is the fixed moment itself. The user lock `already_running` is not taken: the agent has no user. Registration in the counter means that storage deletion during the stream answers `409 in_use` (spec `physical-backup-verification`). The `streamVerificationBackup` operation in `agent.yaml` serves this tar for a physical verification, and the server writes the summary into the verification details before the first byte.

The expected WAL end is the start of the set's last segment or, without WAL, `LastIncludedStopLSN`. The last segment is full, but its last record may continue into the next, not yet archived segment. So it is enough for recovery to reach the start of the last segment, not its end.

For a target with a moment, the set carries WAL after the moment too: `ResolveRestoreSet` serves all continuous WAL after the last backup, as for the user. Recovery stops at the first transaction later than the moment, so the expected end is the start of the first segment of the set whose `LastTransactionAt` is later than the moment, or `LastIncludedStopLSN` if the set has no WAL. If a corrupted WAL record occurs before the moment, PostgreSQL 13 and newer stops the server with the error "recovery ended before configured recovery target was reached", and the verification fails like a server process exit during recovery.

The agent needs the moment before the stream to pass it to the script. It arrives in the assignment (decision 8).

Rejected alternatives:

- **Issuing the agent a user restore token.** The token is bound to a user, to the user's stream lock and to a 15-minute lifetime, while the agent has no user.
- **A separate operation for the physical set.** It has the same lifecycle, "the verification is running and the agent owns it", as `streamVerificationBackup`; a new operation would repeat the ownership checks.

### 8. Contracts

`agent.yaml`:

- `ClaimRequest.canVerifyPhysicalBackups` — an optional boolean. Claim skips physical verifications for an agent without the flag. An agent of the previous version does not send this flag, so it will not get an assignment with a database type that its `getPgMajor` would reject.
- `VerificationAssignment.backupId` becomes nullable: for an automatic physical verification and for a WAL range verification it is empty, and for a manual backup verification it names the chosen backup.
- `VerificationAssignment.targetTime` — an optional recovery moment. Only a WAL range verification has it, and the agent passes it to the script in `--target-time`.
- `AssignedDatabase` gets the variant `postgresqlPhysical: {version, username}`. `username` is the role Databasus connects to the source as; the field has the same name in `PostgresqlPhysicalSettings` of the `openapi.yaml` contract. The agent needs the name of an existing role for the first connection to the restored cluster, and the name is not a secret.
- `VerificationReport` gets an optional block `physical: {reachedLsn, databaseCount, checksumsStatus}`. The total size and the numbers of schemas and tables go into the existing `dbSizeBytesAfterRestore`, `schemaCount`, `tableCount`.

`openapi.yaml`:

- `VerificationConfigInput` and `VerificationConfig` get `afterBackupKinds`, enum `PhysicalBackupKind`.
- `Verification` and `VerificationDetails`: `backupId` becomes nullable, because an automatic physical verification and a WAL range verification are not tied to one backup; `method` appears, along with an optional block `physical: {restoredToAt, databaseCount, checksumsStatus}`. For a WAL range verification, `restoredToAt` is known from creation.
- `StartVerificationInput`: `backupId` becomes optional and may name a physical backup, an optional `walSegmentId` appears; exactly one field is set (decision 5).
- `PhysicalBackupListRow.lastWalSegmentId` — the ID of the last segment of a WAL range, empty for backups. The list query already groups segments into ranges and takes the ID of the first; the second ID is taken in the same place.

Rejected alternative: **comparing the agent version instead of a flag in claim.** The server does not store agent versions as a condition for handing out work, and the flag states directly what the agent can do.

### 9. The recovery script moves into the PostgreSQL engine and gets a verification flag

The script moves to `internal/engines/postgresql/physical/recoveryscript` with `go:embed`. The `backups` module serves it to the user from there byte for byte with the same text plus a new flag, and the agent copies it into the container. Before `pg_combinebackup`, the `--verify-backups` flag runs `pg_verifybackup --no-parse-wal` for each unpacked backup. The flag is useful to the user too, but it is not added to the restore commands on screen.

Rejected alternatives:

- **Rewriting the configuration preparation in Go in the agent.** Two implementations of one complex piece of logic will diverge. The script is already covered by tests on Patroni and CloudNativePG.
- **The agent downloads the script from the server.** An extra request and a dependency on the server version, while the agent is built from the same commit and can embed the script.

### 10. Starting the cluster in the container under the agent's rules

The container is created from `databasus/verification-postgres:<pinned version>` of the same major version as the source, without initdb and without waiting for readiness: the main process `sleep infinity` idles, and the agent starts the server later through exec. `pg_ctl start` detaches the server process from the exec session, so the server outlives its command. A finished server process stays a zombie, because `sleep` does not reap finished processes. So `pg_ctl status` does not work here: after `SIGKILL` the `postmaster.pid` file remains, and `kill(pid, 0)` succeeds for a zombie. The agent learns whether the server is alive from the state of the process in the first line of `postmaster.pid`: the process is alive if `/proc/<pid>/stat` exists and its state is not `Z`. Otherwise the zombie does no harm: `pg_ctl stop` waits for `postmaster.pid` to be removed, and the container is deleted after the verification.

`Init` is not enabled for the container. It would reap zombies, but Docker mounts a host binary for it, and Podman requires `catatonit` on the host, so physical verification would depend on what is installed on the agent's host. The state check through `/proc` works without that dependency.

Physical verification has no fallback to the standard `postgres` image: it has no `zstd`. An unavailable verification image, a configured official PostgreSQL repository and an image without `zstd` produce an agent-side fault (spec `backup-verification`). The agent may hold a local copy of an image of the same version built before `zstd` was added: `EnsureImage` does not pull an image that is already present locally. So the agent checks for `zstd` in the container and, if it is missing, pulls the image again once and recreates the container. If the new image has no `zstd` either, for example an image from the owner's repository, the attempt ends with an agent-side fault naming the image.

Steps in the container:

1. The agent writes the set through `dd`, like the dump of a logical verification, and copies the script. Everything lies under `/var/lib/postgresql`, which the disk watcher already counts.
2. The script with `--verify-backups` unpacks, verifies, assembles the chain and prepares the configuration.
3. The agent writes its own `pg_hba.conf` with `trust` only for the unix socket and `127.0.0.1`, and an empty `pg_ident.conf`. The container has no network, so `trust` lets no one in from outside.
4. `pg_ctl start` without waiting, with `-c` parameters that override `postgresql.conf` and `postgresql.auto.conf`:
   - `hba_file`, `ident_file` pointing to the agent's files;
   - `listen_addresses=127.0.0.1`, `port=5432` — the address and port the `psql` package connects to;
   - `unix_socket_directories=/var/run/postgresql` — the directory exists in the image, while the source's directory may be missing, and then the server will not start;
   - `ssl=off`, `shared_preload_libraries=''`, `archive_mode=off`, `primary_conninfo=''`, `hot_standby=off`, `huge_pages=off`, `jit=off`;
   - `shared_buffers` — a quarter of the container's memory limit;
   - `fsync=off`, `synchronous_commit=off`;
   - `logging_collector=off`, the log goes to a file through `pg_ctl -l`.
5. The agent waits for an answer to the readiness query while the server process is alive according to `/proc/<pid>/stat`. There is no readiness timeout here: WAL replay lasts as long as the WAL in the set requires. The wait ends with the server's answer, the death of the server process or cancellation of the verification: the heartbeat delivers the cancellation, the job context is cancelled, and the agent deletes the container, as with any cancelled verification (spec `verification-container-resources`). With `hot_standby=off` the server accepts no connections until promotion, and without `recovery.signal` until the end of crash recovery, so the first answer means recovery has ended. If the server process exited, the tail of the log becomes the diagnostic.
6. The first connection goes as `username` from the assignment to `template1` and runs one query: `SELECT rolname FROM pg_roles WHERE oid = 10`, the name of the bootstrap superuser. That role is usually replication-only and not a superuser, as spec `postgresql-physical-backup-failover` requires for Patroni and CloudNativePG. So the first connection passes only parameters any user can set: `PGOPTIONS='-c local_preload_libraries= -c search_path=pg_catalog'`. All other connections go as the bootstrap superuser with `PGOPTIONS='-c session_preload_libraries= -c local_preload_libraries= -c event_triggers=off -c search_path=pg_catalog'`; only a superuser can set `session_preload_libraries` and `event_triggers`. Connection parameters override the settings that the backup assigns to roles and databases through `ALTER ROLE ... SET` and `ALTER DATABASE ... SET`. `search_path` prevents functions from the backup's schemas from replacing catalog functions in the agent's queries. `event_triggers` exists from PostgreSQL 17 on, as do physical backups.

Code from the backup can still run: through a C function in the catalog, an index expression or a trigger. The rules above reduce the attack surface, and the boundary remains the container without network or privileges (spec `verification-container-resources`).

Rejected alternatives:

- **Keeping the source's access rules and passing the agent a password.** The restored `pg_hba.conf` may admit no one from `127.0.0.1`, and passing a password into the container widens the set of secrets that reach the restored cluster.
- **Substituting source libraries that exist in the image.** The post-restore checks do not need the libraries, and every loaded library is extra code in the process.
- **`pg_ctl start -w`.** The wait of `pg_ctl` is limited by its timeout, while WAL replay may last any amount of time. The agent's own wait is limited by the job context and knows whether the process is alive.

### 11. Post-restore checks

1. `pg_is_in_recovery()` returns `false`.
2. The reached position is `pg_current_wal_insert_lsn()` right after recovery ends. It is no less than the end of the replayed WAL and is ahead of it only by the end-of-recovery checkpoint record. The agent reports it in `physical.reachedLsn`, and the physical method implementation on the server compares it with the expected end from decision 7 and sets a failure with both positions if the reached one is smaller.
3. Summary: the list of databases from `pg_database` without templates and with `datallowconn`, for each one a connection and the numbers of schemas and tables by the same queries as in the logical verification, and the total size through `pg_database_size`.
4. `pg_ctl stop -m fast`, then `pg_controldata`. If the page checksum version is not zero, `pg_checksums --check`.

Rejected alternatives:

- **The reached position from the history file of the new timeline or from the server log.** Without WAL in the set there may be no new timeline, and the log text depends on the version. One query is the same for all cases.
- **A minimum size rule, as in the logical verification.** After the FULL, databases may have legitimately shrunk in the WAL, and comparing the WAL position checks the completeness of recovery more precisely.

### 12. Disk budget and batch estimate of the restore set

The `backups` module exports the batch method `GetPhysicalRestoreSetEstimates(ctx, subjects []PhysicalRestoreSetSubject) ([]*PhysicalRestoreSetEstimate, error)`, whose answer follows the order of the targets, with `nil` for a target without a set. A target without a backup or moment is estimated by the latest-moment set, a target with a backup ID by the set from the chosen backup, which has no WAL segments, and a target with a moment by the set for that moment. A set estimate contains the compressed size of the backups (the sum of `BackupSizeMb`), the compressed size of the segments (the sum of `CompressedSizeMb`), the `BackupSizeMb` and `RawSizeMb` of the root FULL or their absence, and the number of WAL segments. Claim takes the source's WAL segment size from the batch read `GetPostgresqlPhysicalVerificationSettings` of the `databases` module, which returns the version, `username` and WAL segment size of physical databases. Claim calls it once for the physical candidates of a batch. Claim does not assign a verification whose target has no set to an agent; instead, in the same transaction, it fails it without a retry with the message from decision 1 and considers the next candidate. Assigning such a verification with a budget of the whole disk, only for the stream to reject it, would occupy the agent for nothing.

The script keeps all intermediate files on disk until the end, so the budget adds up all copies:

- `2 × (compressed backups + compressed segments)` — the set file the agent writes into the container, and its unpacked copy;
- `compressed backups × RawSizeMb / BackupSizeMb of the root FULL` — the unpacked backups. The unpacked size of an INCREMENTAL is recorded nowhere, so it is estimated with the compression ratio of the FULL of the same database; for the FULL itself the estimate equals `RawSizeMb`;
- `RawSizeMb` — the assembled data directory;
- `2 × number of segments × segment size` — the unpacked WAL segments and the growth of the data directory while they are replayed, which is no greater than the WAL volume;
- 1536 MB of reserve.

If the `RawSizeMb` or `BackupSizeMb` of the root FULL is unknown, or the WAL segment size is not yet determined (`wal_segment_size_bytes` is empty until the first connection to the source), the budget is the agent's whole free disk. If the budget exceeds the free disk, claim skips the candidate, as the logical plan does. Physical verification has no parallel jobs. The formula and scenarios are in spec `physical-backup-verification`.

Rejected alternatives:

- **The exact size from the manifests.** The manifests lie in storage, and claim would have to read them. A generous estimate plus the disk watcher give the same result: a verification that does not fit ends with a clear fault.
- **Deleting intermediate files as the script goes.** The budget would shrink by roughly the compressed set and the unpacked backups. But the script is shared with the user, and its disk behavior would have to be changed and re-verified on the host, in Patroni and in CloudNativePG.

### 13. Failure classification

The agent reports a backup failure, that is, a report with an exit code, for script errors (manifest verification, assembly), a server process exit during recovery, a refused connection to a database and checksum mismatches. The server itself sets a failure for an early WAL end and for a missing set. Agent-side faults, that is, a report without an exit code, remain: an unavailable image or an image without `zstd`, a broken stream, a vanished container and a reached disk budget. A broken stream is retried with a fresh set.

A script that runs out of space exits with a non-zero code, just as with a damaged backup. So the agent first checks the disk watcher signal and a sign of running out of space in the script output, like `restore.IsDiskExhausted` for `pg_restore`, and only then counts a script error as a backup failure. The disk budget message names the budget in megabytes and `--max-disk-gb`, but not `--max-cpu`: the budget of a physical verification does not depend on CPU.

### 14. Frontend

- The "Verifications" tab and the verification section are shown for `POSTGRES_PHYSICAL`.
- The section form offers "after each backup" and "on schedule" with the existing schedule editor. For "after each backup" the kinds are chosen in a Mantine `MultiSelect` with the options FULL and INCREMENTAL. The default for a physical database comes from the server with the kind FULL, so only FULL is selected by default. INCREMENTAL is offered if the database's backup type includes it or it is already saved in the config: otherwise the member could not remove a saved kind.
- In the row of a completed FULL or INCREMENTAL in the physical backup list, a restore verification action appears for a member who can manage the database. It repeats the logical one: the same icon and confirmation dialog, then `startVerification(backupId)`, a notification and a switch to the "Verifications" tab. A WAL range row gets the same action: the confirmation dialog says that the cluster will be restored to the latest restorable moment of this range, since the last transaction of the range is not included in it, and the start passes `walSegmentId: lastWalSegmentId`. Rows of running and failed backups get no action. The interface does not check for a gap before the range itself: the gap may have been closed by a backup, and the server's answer `409 no_restorable_backup` decides, shown as a notification. The tab itself has no manual start button, as for a logical database.
- The row and details of a physical verification show `restoredToAt`, the number of databases, the total size and the checksum status; the table statistics block is not shown for it. A manual physical verification without `backupId` is a WAL verification: it is labeled as a WAL verification and shows `restoredToAt` already while pending.
- New texts are added to all interface dictionaries following the `frontend-localization` skill.

### 15. Documentation

- `docs/architecture.md`, "Verification agent": a physical verification restores the latest moment, a chosen backup or the end of a chosen WAL range with the same restore set and script as the user, starts the cluster under the agent's rules and checks the reached WAL position.
- `docs/glossary.md`:
  - a new term "Physical verification": a verification of a physical database; an automatic one restores its set to the latest moment and is not tied to one backup, a manual one restores a chosen backup with its chain or the database to the end of a chosen WAL range;
  - "Verification" says that a verification restores a backup of a logical database or a restore set of a physical one;
  - the `method` field of a verification is the database's backup method from the term "Backup method", and the verification method registry maps it to an implementation; there is no separate term, and "Backup method" mentions that a verification carries the method of its database;
  - "Restore peak" applies to logical verification, and "Disk budget" says that the budget of a physical verification is counted from the copies of the restore set on disk, without parallel jobs.
- `docs/architecture.md`, "Data", the "References between modules" rule: an exception for a historical record that must outlive a row of another module. It stores the ID of that row without a foreign key, because `RESTRICT` would block deletion, while `CASCADE` and `SET NULL` would erase history; the code does not rely on the row existing. The example is the chosen backup of a manual physical verification.

## Risks / Trade-offs

- [A verification handler error rolls back the completion of a physical backup] → the handler only writes rows of the `verification` module in the same transaction; this is the cost of the architecture rule, and a test pins that an ordinary completion creates a verification.
- [PostgreSQL refuses to recover if values like `max_connections` are lower than on the source] → PostgreSQL checks them only with `hot_standby=on`, and the agent does not change them. An e2e scenario with a source whose `max_connections` and `max_worker_processes` are above the usual pins this; if the server refuses anyway, the agent passes these parameters from the set's `pg_controldata`.
- [The PostgreSQL 17 documentation does not say directly whether `pg_verifybackup` verifies an INCREMENTAL backup] → the INCREMENTAL manifest lists its files with checksums, and the test of task 1.2 runs verification on a real chain. If `pg_verifybackup` rejects an INCREMENTAL, the script checks its files against the manifest itself, and decision 9 is updated.
- [The server in the container is killed due to the memory limit, and the verification reports a recovery failure although the backup is intact] → `shared_buffers` is limited to a quarter of the limit, and the tail of the server log in the diagnostic shows the cause.
- [Retention deletes an artifact while it is being read] → the stream breaks, the attempt is retried with a fresh set; protecting the set from retention is outside this change.
- [Transaction commit times in WAL may slightly violate LSN order, and the recovery of a WAL verification stops at a transaction in an earlier segment than expected] → this is possible only for transactions microseconds apart at a segment boundary. The reached position will then be before the expected end, and the verification will falsely report an early WAL end with both positions. The user restore already uses the same moment rule.
- [The set of a WAL verification from an old chain carries all WAL after its last backup, not only up to the moment] → this is the user's restore set for the moment, and the budget counts all its segments. Trimming the set by the moment would change the shared restore code.
- [Corruption inside the last WAL segment is not detected] → the expected end is the start of the last segment; the rest of the segment is checked only by recovery replaying it.
- [The image's glibc version differs from the source's, and text indexes are ordered differently] → the checks of this change do not read indexes, so there is no failure.
- [A backup from a different CPU architecture] → the server does not start, and the verification fails as a recovery failure with the server log in the diagnostic.
- [The test image catalog pins published verification images by digest, and they do not have `zstd` yet] → the e2e scenarios of physical verification build the image from the recipe, as now for PostgreSQL 19; the catalog is updated after the release that publishes the new images.
- [A daily verification of a large database loads the agent] → the "after each FULL" mode for such databases; the choice is the user's.

## Migration Plan

The migration adds columns with default values and a table; existing rows become logical. Rollout order: the server with the migration, then the agents update themselves and start sending the flag in claim. Until the agents update, physical verifications wait in the queue. Rolling back the server requires rolling back the migration, which deletes physical verifications.

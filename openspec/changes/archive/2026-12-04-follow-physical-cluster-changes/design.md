# Design

## Context

See proposal.md - Why. The current state that shapes the approach:

- The saved identity of a physical database is one row of `databases_postgresql_physical`: system identifier, version and WAL segment size. `Detect` refreshes the version on every save and sets the identifier and the segment size only while they are empty (`backend/internal/modules/databases/internal/providers/postgresqlphysical/connected_database.go:59-80`). A save after an upgrade therefore records version 18 next to the 17 identifier, and its connection test refuses the new cluster (`backend/internal/engines/postgresql/physical/replication_readiness.go:125-137`).
- Three places compare the live identifier with the saved one:
  - the WAL session, on the `IDENTIFY_SYSTEM` answer of the connection that supplies WAL (`backend/internal/engines/postgresql/physical/wal_session.go:32-56`);
  - the verified inspection the streamer opens for slot work (`source_identity.go:42-64` in the same package);
  - the backup preflight and the recheck after a failed stream, through `decideTimelineCompatibility` (`backend/internal/modules/backups/internal/physical/timelines/timeline.go:93-110`), which ends the attempt as `CHAIN_BROKEN` with `SYSTEM_IDENTIFIER_MISMATCH` (`backuping/executor.go:288-298`).
- A refusal on the WAL side is persisted by `MarkIdentityMismatch` (`walstreaming/manager.go:403-412`) and reported as the broken-stream reason. A refusal on the backup side pauses scheduling until a later FULL completes (`catalog/catalog_repository.go:215-254`).
- Physical history has no cluster on any row. WAL segments are unique on `(database_id, timeline_id, start_lsn)` and history files on `(database_id, timeline_id)` (`backend/migrations/20260523120000_add_physical_pg_17_backups.sql:291,321`). A `pg_upgrade` cluster starts on timeline 1 and continues the old WAL position, so its segments do not collide with the old ones by key, but nothing tells them apart. A cluster loaded from a dump starts the WAL position again, so its segments collide.
- The history generation (`docs/architecture.md`, "Reset the history only when no chain remains") fences work against a reset of the whole physical history. A reset stops running work and deletes the local WAL queue (`walstreaming/manager.go:227-240`).
- A slot rebuild already requests an immediate FULL through the pending request and sends a notification (`walstreaming/manager.go:474-505`).
- The WAL queue of a database lives in `<walQueueDir>/<databaseID>` (`walstreaming/manager.go:320`). The uploader runs inside the streamer (`walstreaming/streamer.go:276-285`). A starting streamer removes partial segments and uploads every queued segment before its receiver starts (`streamer.go:273-274`). A `SourceIdentityError` ends supervision as fatal (`streamer.go:366`), and the manager then records the mismatch, sends the "WAL streaming stopped" notification and marks the streamer failed (`manager.go:403-430`).
- A pending FULL request (`ForceFullRequestedAt`) runs before the mismatch pause is consulted (`backuping/scheduler_decision.go:23-35`).
- The restore token stores the database, target time and backup, and its download resolves the set again (`restorestream/store.go:28-38`, `restore_stream_service.go:101`).
- Physical verification takes the major and the WAL segment size from the database's settings when it plans a claim (`backend/internal/modules/verification/internal/verifications/physical_method.go:173-210`). The agent receives the restore set later, resolved again at that moment (`physical_method.go:243-262`).
- The recovery form takes the major from the database's settings, with 17 as the fallback (`frontend/src/pages/databases/physical-backups/ui/PhysicalRestoreComponent.tsx:43-45`).
- `pgshared.GetPhysicalBackupVersionRange` and `Version.CanBackUpPhysically` (`backend/internal/engines/postgresql/shared/version.go:45,73`) are the single source of the majors physical backups support.

The approach answers to `AGENTS.md`, `backend/AGENTS.md` (module boundaries, one `UPDATE` per column, the audit event in the same transaction, migrations through `goose -dir migrations create`, the api-design skill) and `frontend/AGENTS.md`.

## Goals / Non-Goals

**Goals:**

- One rule decides whether a different cluster is adopted, and every identity check calls it.
- Each archived artifact names the cluster it came from, so restore sets, ranges, retention and verification filter by it in the catalog instead of guessing from positions.
- Adoption reuses the existing slot, FULL request and notification paths.

**Non-Goals:**

- No new identity check. The three existing checks keep their place and their timing.
- No change to the history generation and its fence.
- No change to the restore set's format or the recovery script.
- No change to the WAL statistics contract or the monitoring texts.

## Decisions

### 1. A source cluster table, referenced by every physical artifact

A new table `backups_physical_source_clusters` holds `id`, `database_id`, `system_identifier` (nullable, for databases that never recorded one), `postgresql_version`, `wal_segment_size_bytes` (nullable for the same reason), `adopted_at` and `closed_at` (null for the current one). `database_id` references `databases (id)` `ON DELETE RESTRICT`, as the other physical tables do. A partial unique index allows one open source cluster per database. `backups_physical`, `backups_physical_wal_segments` and `backups_physical_wal_history_files` gain `source_cluster_id UUID NOT NULL` with a `RESTRICT` reference. The segment key becomes `(source_cluster_id, timeline_id, start_lsn)` and the history key `(source_cluster_id, timeline_id)`.

The table lives in the `backups` module, because the module owns physical history. The saved identity in `databases_postgresql_physical` stays the connection setting the `databases` module checks on a save. The current source cluster copies it at adoption. The major an identity check compares is the current source cluster's, not the database's recorded version, because `Detect` already overwrites that version on every save.

`DeleteDatabaseRows` (`catalog/database_deletion_repository.go:15`) deletes the source cluster rows after the artifact tables, because the artifacts reference them with `RESTRICT`.

Alternatives:

- **Reuse the history generation.** A reset deletes the local queue and treats the old history as gone, while adoption must keep the old queue and the old archive restorable. The generation also does not enter the WAL keys, so a dump-and-reload cluster would still collide on `(database_id, timeline_id, start_lsn)`.
- **A `system_identifier` column on each artifact, no table.** The major and the segment size per cluster would then live nowhere, and verification and the recovery form need them. A cluster that comes back with an old identifier after a downgrade would also merge with its earlier history across a gap.
- **A new Databasus database per cluster.** This is what users do today by hand. It splits the history, the notifiers and the retention policy in two, which is the problem the change solves.

### 2. Adoption is one service in the `backups` module, with a trusted identity write in `databases`

`sourceClusterAdopter.AdoptIfMajorChanged(ctx, database, liveCluster)` decides and acts. It adopts only when the live system identifier and the live major both differ from the current source cluster's and `CanBackUpPhysically` holds for the live major. In one transaction it:

1. closes the current source cluster and inserts the new one, guarded by the partial unique index, so two callers that race adopt once;
2. calls a new trusted write of the `databases` contract, `AdoptPhysicalClusterIdentity(ctx, PhysicalClusterIdentityChange)`, with the expected old identifier, read from the saved identity in `databases` rather than from the source cluster, and the new identifier, version and segment size. The new source cluster's row takes the new identifier, so a first source cluster created without one is never compared again. The repository changes each column with one `UPDATE ... WHERE system_identifier = <old>`, and the service writes the workspace audit event `Database "<name>" moved to a new PostgreSQL <new> cluster from PostgreSQL <old>` without an author;
3. records a pending FULL request, as the slot rebuild does;
4. clears a mismatch recorded on the WAL streamer row, so monitoring follows the normal startup rules until the new session streams.

After the commit it sends the notification through the slot rebuild's gated path with its own heading. The pending FULL is the same `ForceFullRequestedAt` a manual start writes, so it runs even while an earlier mismatch paused scheduling.

The result is three outcomes: adopted, unsupported major (with the live version), or a plain mismatch. Callers map them:

- The WAL manager, on a `SourceIdentityError` (`walstreaming/manager.go:403`):
  - adopted: it skips `MarkIdentityMismatch`, the "WAL streaming stopped" notification and `MarkFailed`, and starts a streamer against the new identity in the same pass instead of waiting for the next reconcile;
  - unsupported major: `MarkIdentityMismatch` and the failure path as today, with the error text naming the live version and `GetPhysicalBackupVersionRange`, so the chain-failure notification carries both;
  - plain mismatch: unchanged.
- The backup preflight and the recheck, on `TimelineDifferentCluster`:
  - adopted: the attempt ends as `CHAIN_BROKEN` with a new internal reason `SOURCE_CLUSTER_CHANGED`. That reason does not pause scheduling, because only `SYSTEM_IDENTIFIER_MISMATCH` does. The recheck replaces the stream's own result, as `classifyStreamFailureAfterIdentity` already does for an identity change;
  - unsupported major: `CHAIN_BROKEN` with `SYSTEM_IDENTIFIER_MISMATCH`, as today, with the version found and the supported range in the backup's error message. The existing pause applies and ends when a later FULL completes;
  - plain mismatch: unchanged.

The adopter reads the live identity, segment size included, with an inspection of its own. A caller passes the system identifier its failed check reached, and the adopter does not adopt when its inspection reaches another cluster, as when SQL and replication connections are routed apart or the address moved again. When another identity check adopted the same cluster first, the adopter answers adopted without acting again, so the caller records no mismatch. A backup expects the identity of the source cluster its row belongs to rather than the saved identity, so an adoption that commits between the row's creation and its preflight ends the attempt as `SOURCE_CLUSTER_CHANGED` instead of recording the new cluster's backup under the closed one.

To know the live major, `SourceIdentityError` gains `ActualVersion`, read from the replication connection's `server_version` parameter. The preflight reuses the `version()` value that `ReadLiveTimeline` already reads and discards (`engines/postgresql/physical/cluster_identity.go:57-70`), and answers an unsupported major from it without a second inspection.

The WAL statistics contract does not change. An unsupported major shows in monitoring as `SYSTEM_IDENTIFIER_MISMATCH` with today's guidance, which stays true: routing back to the original cluster resumes reception. The version details reach the user through the backup's error message and the chain-failure notification, which already carry free text.

Alternatives:

- **Adopt in the `databases` module on a save.** A save is a user action. The user chose automatic adoption, and the stream reconnects at once after an upgrade, long before anyone saves.
- **Adopt only on the WAL side.** A database with WAL streaming turned off still takes FULL backups through preflight, and the recheck sees the new cluster first when the upgrade lands during a backup.
- **Write the identity directly from the `backups` module.** The module would write another module's table; the trusted write keeps the table behind its contract, as `RecordDetectedVersion` does in the logical change.

### 3. The local queue names its source cluster and is drained before a new receiver starts

The queue directory stays `<walQueueDir>/<databaseID>`. A marker file in it names the source cluster its segments belong to, and the streamer writes it when it starts its receiver. On start, the streamer's existing recovery step (`streamer.go:273-274`) uploads the queued completed segments into the cluster the marker names, or into the database's first source cluster when there is no marker, which is the case for a queue left by the previous release. Only when the queue is empty does it write the marker of the current source cluster and start the receiver. A failed upload ends the attempt, and supervision retries it later. The receiver therefore never starts on a directory with another cluster's segments, so `pg_receivewal` never resumes from a position of the previous cluster. Queued timeline history files of the previous cluster are dropped instead of uploaded: a history upload reads the file from the live source, which is now another cluster. A timeline of the previous cluster that then lacks its history ends that cluster's line at the fork point, as a history the source no longer knows does.

Alternatives:

- **A directory per source cluster.** The uploader lives inside the streamer, so a closed cluster's directory would need its own drain job. Queues left by the previous release would also need a rename.
- **A history generation bump.** It deletes the queue (`walstreaming/manager.go:227-240`), and the spec requires the queued 17 WAL to stay restorable.

### 4. Restore sets, ranges, retention and the INCREMENTAL decision read one source cluster

- `ResolveRestoreSet` and `ResolveRestoreSetForBackup` (`chains/restore_set_service.go:57,311`) first choose the source cluster by the rule of the `physical-backups/source-clusters` spec, then build the chain, the timeline line and the WAL reach from rows of that cluster only. A target between clusters then falls into the existing "WAL gap" answer with no new code path.
- The restore token response and the verification estimate carry the chosen cluster's version and WAL segment size.
- The restore token stores the chosen source cluster in `restorestream.Token`, and its download resolves the set inside it. A latest token issued before the new cluster's first FULL therefore still downloads the set of the major its answer named. When that set can no longer be built, the download is refused as today.
- The WAL range builder splits on `source_cluster_id` and computes "follows a gap" within one cluster.
- Retention runs its chain and WAL ownership rules per source cluster. A closed cluster has no extendable chain.
- The INCREMENTAL decision takes the newest chain of the current source cluster only. Right after adoption there is none, so the scheduler takes a FULL.

Alternative: **choose by WAL position across clusters.** A `pg_upgrade` cluster continues the position, but a dump-and-reload one does not, so positions cannot order clusters.

### 5. Physical verification pins the source cluster at claim

`verification_runs_physical` gains `source_cluster_id UUID NULL`, written at claim from the estimate. `PhysicalRestoreSetSubject` gains `SourceClusterID`, and `OpenPhysicalRestoreSetForVerification` resolves the set inside it. The assignment's version and segment size come from the estimate instead of the database's settings. The column has no foreign key, like `backup_id` next to it, because the verification is history that outlives the cluster's rows.

Alternative: **resolve the cluster again when the agent receives.** The agent would already run a container of the claimed major, and a FULL of a newer cluster completing in between would hand it a set it cannot restore.

### 6. The restore token names the major

`PhysicalRestoreToken` in `backend/api/openapi.yaml:7875` gains the required `postgresqlVersion` as `$ref: "#/components/schemas/PostgresqlVersion"` (`openapi.yaml:6353`). That schema's description changes from "the major version the server reported at the last save" to one that fits both uses: a PostgreSQL major version. `PhysicalRestoreComponent` reads it from the token answer and drops its use of `database.settings.version`. Adding a response field breaks no client.

Alternative: **a version field on each backup row in the list.** The form restores a set, not a row; the token already resolves the set.

### 7. Documentation

`docs/glossary.md` gains "Source cluster" next to "History generation". It defines adopting a source cluster and a current versus a closed source cluster, and says how a source cluster differs from a history generation. `docs/architecture.md` "Physical backups" gains a bullet: the source cluster is the boundary of WAL continuity, and identity checks adopt a new one only on a major change.

## Risks / Trade-offs

- [An unrelated cluster of another major behind a wrong address is adopted] → The major must change and the cluster must answer with the saved credentials and replication rights. Adoption keeps the old archive, writes an audit event and notifies, so the team sees it. Same-major clusters are still refused.
- [The user returns to the old cluster after an upgrade, with its old identifier] → Its major differs from the current one, so it is adopted as a new source cluster with the old identifier. Its WAL does not join the earlier cluster's archive, which may have a gap in between. The cost is one extra FULL.
- [The old cluster still runs elsewhere and holds Databasus's slot] → `pg_upgrade` in copy mode can leave it running. Its slot retains WAL on that server. The notification says the database moved to a new cluster, and the old server is outside Databasus's reach.
- [A crash between closing the old cluster and starting the new streamer] → Adoption commits the cluster switch, the identity and the FULL request in one transaction. The next reconcile pass starts the streamer against the saved identity.
- [The migration rewrites the unique keys of large WAL tables] → The new keys are built with the rows already tagged. The migration test checks that rows, copies and keys survive.

## Migration Plan

1. Create the migration with `goose -dir migrations create`. It creates `backups_physical_source_clusters`, inserts one open source cluster for every row of `databases_postgresql_physical`, copying its system identifier, version and WAL segment size even when the identifier is null, adds `source_cluster_id` to the three artifact tables, fills it from that cluster, sets `NOT NULL`, swaps the unique keys and adds `source_cluster_id` to `verification_runs_physical`. Backups can exist without a recorded identifier, because the preflight skips the identity check when it is null (`timelines/timeline.go:103`), so the migration does not limit itself to databases with one.
2. A physical database created later gets its first source cluster when its first backup or WAL session needs one, guarded by the same partial unique index.
3. A queue left by the previous release has no marker, and its segments go to the first source cluster, as decision 3 says.
4. Rollback: the down migration drops the column and the table and restores the old keys. It fails when a database has two source clusters with colliding WAL keys, because the old keys cannot hold both. That is the intended stop: rolling back would merge two clusters' WAL.
5. The upgrade test restores a chain taken before the upgrade, as the spec requires.

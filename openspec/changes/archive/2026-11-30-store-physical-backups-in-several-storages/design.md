# Design

## Context

Why the change is needed is stated in the Why section of `proposal.md`. This document covers only what shapes the approach. Paths are relative to `backend/internal/modules/backups/internal/` unless given in full.

**The physical catalog names one storage per artifact.** A FULL or INCR row holds `storage_id`, `file_name` and `manifest_file_name` (`physical/catalog/backup.go:18-50`). A WAL segment row holds `storage_id` and `file_name`. The `file_name` stays `NULL` while the segment is claimed but not yet uploaded (`physical/catalog/wal_segment.go:11-30`). A history row holds `storage_id` and `file_name` (`physical/catalog/wal_history.go:11-28`). The unique keys `uq_backups_physical_wal_segments_database_timeline_start_lsn` and `uq_backups_physical_wal_history_files_database_timeline` allow one row per artifact, and the WAL claim relies on them (`physical/catalog/wal_segment_repository.go:201-232`). The catalog's references to a storage carry the foreign keys `fk_backups_physical_storage`, `fk_backups_physical_wal_segments_storage` and `fk_backups_physical_wal_history_files_storage`, with an index on each (`backend/migrations/20261028225903_*.sql:42`, `20261103172154_*.sql:3-14`). A backup attempt writes its object names into the row when it starts (`physical/catalog/backup_repository.go:107-111`), and cleanup after a failure builds file references from that row (`physical/catalog/backup_lifecycle_service.go:178-180`).

**The fence and the generation.** Change 2 already made `CheckStoragePublication` compare an artifact's storage with the primary storage and with the config's `storage_generation` (`config/storage_publication_service.go:9-30`). The generation grows when the primary storage changes, when the list is cleared, or when a storage is assigned again (`configsave/physical_save_service.go:105-124`). The fence is called by the backup start, the backup completion, the WAL commit, the history publication and the WAL stream manager (`physical/catalog/backup_lifecycle_service.go:42-47, 115-120`, `physical/walstreaming/wal_upload.go:440-468`, `physical/timelines/history_upload.go:127-140`, `physical/walstreaming/manager.go:182-190`). Logical backups no longer use the generation, but a logical save still increments it (`configsave/logical_save_service.go:69-71`).

**Today a change of the primary storage loses WAL.** A WAL commit that the fence rejects counts as "not committed". The uploader then discards the uploaded object and deletes the local segment file without releasing the claim (`physical/walstreaming/wal_upload.go:265-276`, `:465-468`). The manager cancels the old streamer and deletes the whole local queue directory whenever the generation or the primary storage differs (`physical/walstreaming/manager.go:170-174`, `:602-615`). It does not tell a change of the primary storage from a history reset.

**A storage change resets the physical history.** Saving a physical config with a different primary storage triggers `requestPhysicalStorageChangeCleanup`. Its comment says: "A physical config holds at most one storage, so a change of it is a switch" (`configsave/storage_change_cleanup_service.go:22-67`). It calls `RemoveBackupsForStorageChange` (`physical/config_reaction_service.go:26-66`). After commit, this path cancels the running backup and the streamer and collects the unfinished writes into the old storage (`:45-50`). It deletes every FULL outside the new storage, or the whole history (`physical/chains/storage_switch_service.go:20-80`). After a repeated assignment, the save resets the history indicators and writes a FULL request (`configsave/physical_save_service.go:116-124`). `ReactToSavedConfig` cancels running work only when the list is cleared or backups are disabled (`physical/config_reaction_service.go:10-24`). The one-storage limit lives in `config/physical_config.go:114-116` and in the contract text "A physical config takes at most one."

**The timeline line and the restore set are filtered by the FULL's storage.** The restore walk receives `StorageID = RootFull.StorageID` (`physical/chains/restore_set_service.go:126-128`). WAL after the first range is filtered by storage (`physical/chains/timeline_line_walk.go:61, 149-159`). History is looked up in the FULL's storage (`physical/chains/restore_set_service.go:166-211`). `removeUnneededRecoveryArtifacts` deletes the WAL of pending history, with the note "a line never crosses into another storage" (`physical/chains/storage_switch_service.go:82-85`).

**Restore and the manifest read a single file.** The restore writer reads each artifact from the storage of its row, with no fallback (`physical/restorestream/writer.go:45-101, 271-288`). An INCR reads its parent's manifest from the config's storage (`physical/backuping/run_backup.go:81`, `physical/backuping/parent_manifest.go:17-28`). On the logical side, the rule "open the first stored copy that opens, and do not switch in the middle of the stream" already exists twice, in the same form. One is in the restore pipeline (`pipeline/stored_file.go:12-41`, `openStoredFile`), the other in the logical copy worker (`logical/backup_copy_delivery_service.go:207`, `openCopySource`).

**A physical restore set has no database-level mark.** The restore set is selected when the stream starts, not when the token is issued (`physical/restore_stream_service.go:24-45`). The stream holds only the user stream slot (`physical/restorestream/service.go:18-107`). `IsRestoreRunningForDatabase` counts only logical restore records (`restore/restore_repository.go:34`).

**History is published from the source database, not from the queue.** `UploadHistoryFile` reads the history of any timeline above 1 from the source database through `TIMELINE_HISTORY` (`physical/timelines/history_upload.go:39-62`, `backend/internal/engines/postgresql/physical/timeline_history.go:24-40`). Three places call it. The streamer calls it when `pg_receivewal` puts a `.history` file into the queue (`physical/walstreaming/wal_watch_dir.go:73-105`). A FULL calls it for its own timeline (`physical/backuping/full_backup.go:25`), and an INCR calls it when it crosses a promotion (`physical/backuping/incremental_backup.go:80`). Today, history that has left the catalog is not requested again until one of them runs.

**What change 2 built for logical backups.**

- The copy table `backups_logical_copies` holds `file_name` for each copy, `config_storage_id NOT NULL`, and a partial index on `next_attempt_at WHERE status = 'PENDING'` (`backend/migrations/20261127120000_store_logical_backups_in_several_storages.sql`).
- Publication saves the primary copy and schedules `PENDING` copies for the other rows of the list in one transaction under the config lock (`logical/backup_run_service.go:125-205`).
- The copy worker `backups_logical_copy_delivery` runs every 30 seconds and on a wake-up signal. It allows one copy per target storage across all databases and four per process. It retries with a pause from 1 minute to 1 hour with jitter, and each attempt gets a new object name (`logical/backup_copy_delivery_service.go:27-35, 149, 191`).
  - The claim skips copies whose list row no longer exists (`logical/backup_copy_repository.go:225-233`).
  - When a copy's list row is gone because the list was cleared, publication returns the copy to `PENDING` without counting a failure (`logical/backup_copy_delivery_service.go:244-271`).
  - Running copies are cancelled by copy ID after commit (`logical/storage_list_change_service.go:71`).
- A list save rejects a removal with 409 `in_use` while a dump writes into the storage being removed or a restore of the database runs (`logical/storage_list_change_service.go:30-52`). A restore start holds a key-share lock on the row of its backup until commit, so the save sees the restore being inserted.
- An added storage always receives copies of every completed backup (`PlanCopiesInAddedStorages`, `:94-120`). First, the copies the storage already holds move to the new list row (`reassignSelection`). Then `PENDING` copies are inserted only for backups without a copy there. This way, copies kept by a cleared list are copied again after the next assignment.
- The sync summary, `completedBackupCount` and the removal impact estimate count only logical backups (`config/storage_sync_service.go:9, 49`, `config/config_storage_repository.go:158-222`, `config/storage_removal_impact_service.go`).
- The storage transfer check counts only list rows and logical copies (`config/config_repository.go:342-358`). Storage and workspace deletion get `in_use` from `RESTRICT` foreign keys (`backend/internal/modules/storages/internal/storage/deletion_service.go:46`).
- Instance recovery returns logical copies from `COPYING` to `PENDING` and deletes WAL claims with `file_name IS NULL` (`instancerecovery/state_repository.go:25-65`).
- In the frontend, `EditBackupConfigSection.tsx` requests the removal impact estimate only when `completedBackupCount` is above zero (`:147, 166-168`). It still sends physical configs through `confirmPhysicalStorageSwitchAndSave` (`:118-129`). The physical fields pass `canListSeveral={false}` (`PhysicalBackupConfigFields.tsx:87`). The copy marks live in `pages/databases/logical-backups` and are typed for `LogicalBackup`.

**Today a storage failure is noticed late.** A database's notifications go to its notifiers when the config enables the trigger (`config/backup_config.go:41-48`). `BACKUP_FAILED` and `BACKUP_SUCCESS` are enabled by default (`config/defaults.go:30-32`). A webhook filters notifications by category (`notifiers/internal/httpapi/webhook_settings.go:14`). A failed logical dump and a failed FULL or INCR notify about themselves (`logical/backup_notification_service.go:17-40`, `physical/backuping/backuper.go:380-407`). When WAL does not reach the storage, only an indirect alert arrives: the restorable moment has stopped moving (`chainAlertArchiveStale`, `physical/walstreaming/manager.go:472-510`). It goes under the `CHAIN_BROKEN` trigger, and its throttle lives in memory. Nothing notifies about a failed copy into a secondary storage; that was out of scope for change 2.

**Constraints.**

- Root `AGENTS.md`: one concept per file, and names that state intent.
- `backend/AGENTS.md`:
  - files are written and deleted only through the file store of the storages module;
  - publication spends the write receipt in the publishing transaction;
  - periodic work runs through `background.Runner`, goroutines start through the `lib` helpers, and time comes from the clock in `Deps`;
  - migrations follow the "Data" and "Migrations" sections.
- `docs/architecture.md`:
  - "Stored files": a new object name for every write attempt, and copies through a receipt with a selection check;
  - "Data": `RESTRICT` between modules;
  - "Backup data flow": backup data never touches disk.
- `frontend/AGENTS.md`: generated types, placement per feature-sliced-design, and dictionaries for every locale.

## Goals / Non-Goals

**Goals:**

- Losing any one storage of the list does not prevent restoring a point in time from the others once sync has finished.
- A failing secondary storage does not affect WAL reception, the local queue or backups in the primary storage.
- Adding, removing and reordering storages require no new FULL while the chain stays available, and reordering cancels nothing.
- Physical copies repeat the shapes change 2 built: statuses, marks, the sync summary, the removal impact estimate and the confirmation.

**Non-Goals:**

- A guarantee that copies do not fall behind. The delay is visible but not bounded.
- Moving or copying the local WAL queue between nodes.
- Automatically switching writes to another storage when the primary one is unavailable (decision 21).
- Saving traffic. A copy always reads an existing stored copy, even when the cloud can copy on the server side.

## Decisions

### 1. A mirror with one retention per database

Every storage of the list holds the same set of artifacts, and retention decides once per database what to keep. This matches change 2 and keeps the meaning of a mark simple.

Rejected: retention per storage. Physical chains are tied together by WAL and history. A separate retention would need its own timeline line, its own coverage and its own WAL ownership (`physical/chains/wal_ownership.go:43-104`) for every storage, and that doubles the most complex logic.

### 2. Three copy tables; catalog rows lose their location

New tables `backups_physical_copies`, `backups_physical_wal_segment_copies` and `backups_physical_wal_history_file_copies`. Their columns repeat `backups_logical_copies`, except for the artifact reference and the object names:

| Table | Artifact reference | Object names | Uniqueness |
|---|---|---|---|
| `backups_physical_copies` | `backup_id` → `backups_physical` | `file_name`, `manifest_file_name` | `(backup_id, storage_id)` |
| `backups_physical_wal_segment_copies` | `wal_segment_id` → `backups_physical_wal_segments` | `file_name` | `(wal_segment_id, storage_id)` |
| `backups_physical_wal_history_file_copies` | `wal_history_file_id` → `backups_physical_wal_history_files` | `file_name` | `(wal_history_file_id, storage_id)` |

The other columns:

- `id`, `storage_id` and `config_storage_id`. The last one is `NOT NULL` and has no foreign key, because the list row can disappear before the copy;
- `status` (`PENDING`, `COPYING`, `STORED`), `attempt_count`, `next_attempt_at`, `last_failed_at` and `last_error` without credentials;
- `stored_at` and `created_at`.

Indexes:

- on the artifact reference;
- on `storage_id`;
- a partial index on `(storage_id, next_attempt_at) WHERE status = 'PENDING'` for the worker.

The foreign keys to the artifact and to `storages` are `ON DELETE RESTRICT`, for the same reason as in change 2: a cascade would delete a copy row without a deletion request for its file.

Each copy has its own object names, unique for every attempt, as "Stored files" requires. A failed attempt leaves a deletion obligation on the name of its object (`backend/internal/modules/storages/internal/files/pending_deletion_repository.go:65-88`). Reusing the primary copy's name in another storage, or the same name on a retry, would collide with that obligation and fail with `ErrFileNameAlreadyRegistered`.

Catalog rows lose `storage_id`, `file_name` and `manifest_file_name`. The size, the encryption, the salt and IV, and the manifest's salt and IV stay in the row, because every copy holds the same bytes. The row ID is part of the encryption key (`physical/restorestream/artifact.go:150-173`), so a copy is decrypted with the row's key material. The unique keys on WAL and history stay: one artifact lies in several places.

Once `file_name` leaves the WAL row, the row needs a mark for "claimed, upload in progress". It gets `committed_at TIMESTAMPTZ NULL`, set in the committing transaction. The claim, gap and chain queries check `committed_at IS NOT NULL` where they check `file_name IS NOT NULL` today. They therefore stay on the segment table and do not join the copies.

Rejected:

- A catalog row per location. The unique keys would have to go, and the WAL claim, the gap check and the chain queries rely on them. A new row would get a new ID, and with it a new key, so every copy would have to be re-encrypted.
- An array of storages in the catalog row. It has no status, error or attempts per location, and no foreign key for `in_use`.
- One table with a polymorphic artifact reference. It cannot have a foreign key to the artifact, and `docs/architecture.md` requires constraints in the schema.
- Keeping the primary copy's location in the catalog row and storing only secondary copies in the tables. Reading, deletion and usage accounting would then have two sources of truth, and removing the primary storage would become a special case. Change 2 rejected this for the same reason.

### 3. A catalog invariant replaces storage filters

After every committed transaction, two rules hold:

- every committed artifact has at least one `STORED` copy;
- while the list is not empty, every committed artifact has a copy row, in any status, in every storage of the list.

Publication creates the primary copy and the scheduled copies together (decision 4). Adding a storage schedules copies of every stored artifact in the same save (decision 10). Removing a storage, in the same transaction, deletes its copies, every artifact left without a `STORED` copy, and the INCRs built on a deleted backup (decision 10). So "available" means the same as "committed": a completed FULL or INCR, a WAL row with `committed_at`, or a history row.

The chain, the restore set, gap detection, coverage and retention therefore need no storage filter. The filters by the FULL's storage are removed (`physical/chains/restore_set_service.go:126-128, 166-211`, `physical/chains/timeline_line_walk.go:61, 149-159`). The history publication check "a row in another storage is stale" becomes "the row already exists" (`physical/timelines/history_upload.go:272-293`). `removeUnneededRecoveryArtifacts` no longer deletes the WAL of a timeline whose history waits for publication (`physical/chains/storage_switch_service.go:82-85`). Such WAL is kept as waiting for history, because its history can now be published into any storage of the list (decision 13).

A copy outside the list exists in only two cases. The first is a cleared list, which keeps its copies until the next assignment. The second is data moved by the migration, where the artifact was stored outside the config's storage (decision 17). Reading tries such copies after the copies in the list (decision 12). They go away together with their artifact, or when a later assignment after clearing does not include their storage.

Rejected: an `EXISTS` filter on stored copies in the list's storages in each of a dozen queries. That is the same rule, only spread out, and one missed query would give a restore set with an unavailable artifact. The cost of the invariant is that removal must atomically delete orphaned rows, and today's storage switch already does so (`physical/chains/storage_switch_service.go:20-80`).

### 4. Publication creates copies

Copies appear in transactions that already exist:

- **FULL and INCR.** The attempt start creates, in one transaction, the backup row and a `PENDING` primary copy with the storage, its `config_storage_id` and the attempt's object names. This replaces `UpdateAttemptFileName` on the row, as logical decision 8 did. Completion moves the primary copy to `STORED` and creates a `PENDING` copy for every other list row, in the transaction that spends the receipts. A failed or cancelled backup deletes its primary copy row and requests deletion of its files in the same transaction. The worker never claims a copy of a backup that is not `COMPLETED`.
- **WAL segment.** The claim still creates a row without a location. The commit sets `committed_at`, inserts a `STORED` primary copy with the attempt's object name and creates `PENDING` copies for the other list rows. The name of an object still being uploaded still lives in memory. After a crash, the write obligation picks it up.
- **History.** The publishing insert creates the row, its `STORED` primary copy and the `PENDING` copies.

Each of these transactions already passes the fence, which takes the database and config locks (`config/storage_publication_service.go:15-20`). The list save takes the same locks, so saves and publications do not interleave, and the scheduled copies always match the list. After commit, publication wakes the copy worker.

Rejected: scheduling secondary copies in a background pass after commit, with publication sending only a wake-up signal. A crash after commit would lose the plan until a full scan, and a concurrent save could miss the new artifact. Logical publication avoids both in the same way (`logical/backup_run_service.go:125-205`).

### 5. Copying after commit, WAL included

Every artifact is copied after commit. The copy's source is the first stored copy in list order, usually in the primary storage. If that storage is unavailable, a third storage C can catch up B.

Rejected: WAL fan-out from the local queue, like `archive-push` in pgBackRest.

- A segment would leave the queue only after the slowest storage.
- An unavailable secondary storage would fill the queue until the receiver pauses, by default at `max(512 MiB, 8 segments)` (`physical/walstreaming/wal_backpressure.go:15, 38-40`).
- The source database would then keep WAL in the slot until `extended` or `lost`, and then the slot would be rebuilt with a forced FULL (`physical/walstreaming/lag_monitor.go:95-114`, `slot_rebuild.go:19-100`).
- A copy failure would break the primary chain, and the queue would need per-storage state and a rule for when to give up on a copy.

The cost of copying after commit: copies fall behind, each copy is a read from the source storage (egress at cloud providers), and copying stalls while all sources are unavailable. The delay is visible on the Monitoring tab.

### 6. The physical copy worker

A new package `backups/internal/physical/copying` holds the job `backups_physical_copy_delivery`. It registers in `background.Runner` with a 30-second interval and a wake-up signal, like the logical worker. Its mechanics repeat change 2:

- A pass claims the due `PENDING` copies whose list row exists and whose artifact is committed. It moves them to `COPYING` and increments `attempt_count` in one `UPDATE ... WHERE status = 'PENDING'`.
- An attempt is fenced by its `attempt_count`. Publication and the error record compare it, so a late attempt changes nothing.
- At startup, every `COPYING` copy of all three tables returns to `PENDING`.
- The sources are the artifact's `STORED` copies in list order, then the other `STORED` copies. The attempt opens them through the shared opener from decision 12, so a source that fails to open moves the attempt to the next one. An error in the middle of the stream fails the attempt. The source reader feeds data into the target storage's `WriteFile` through a bounded stream, without disk. The limits for a stalled stream follow `backup-streaming`.
- Each attempt writes new object names: an archive and a manifest for a FULL or INCR, one object for WAL and history.
- Running attempts are registered by copy ID, so deleting the artifact, removing the storage or clearing the list cancels them after commit.

Publication is one transaction with the lock order of the physical save (`configsave/physical_save_service.go:65-76`), except for the history lock, which publication never takes:

1. `LockDatabaseForBackup`, then the lock on the config row.
2. `SELECT ... FOR UPDATE` on the copy row, checking `status = 'COPYING'` and the attempt's `attempt_count`.
3. A check that the artifact still exists and that the `config_storage_id` list row exists.
4. `ConfirmFileWrites` for each receipt of the attempt, then `STORED` with the object names and `stored_at`. A successful save clears `last_failed_at`.

If the copy is gone or the attempt is stale, nothing is published. If the copy exists but its list row is gone because the list was cleared, the copy returns to `PENDING` without counting a failure. In both cases the receipts stay unspent, and the deletion queue removes the files.

**Order.** Within one target storage, the worker takes history first, then FULL and INCR, then WAL by `received_at`. Within a database and timeline, `received_at` follows the WAL position, so the moment a secondary storage can restore to advances smoothly. Up to three WAL copies run at once, so segments can finish out of order. The order is the claim order, and the per-storage moment from decision 15 advances only over contiguous stored segments.

**Limits.** Each target storage receives at most one FULL or INCR copy and three WAL or history copies at a time, across all databases. The process runs at most four FULL or INCR copies and twelve WAL or history copies.

- The limit counts per target storage, not per database, because change 2 limits copies per target so that a sync batch does not overwhelm a single NAS or SFTP server (`docs/architecture.md`, "Backup copies").
- A WAL segment weighs at most 16 MiB, and its copy time goes mostly to provider latency, so several parallel copies matter. Three plus one large copy keep a storage below five streams from this worker.
- Separate slots for large and small copies keep an hours-long FULL copy from blocking WAL, and keep the WAL of many databases from starving FULL copies.
- The logical worker keeps its limits. So one target storage can receive one logical copy and up to four physical copies at the same time.

**Backoff.** Each copy is retried through `lib/backoff` with a pause from 1 minute to 1 hour and jitter from 50 to 100 percent, with no attempt limit, as in change 2. Two rules adapt this to WAL volume:

- While the last finished attempt into a storage failed, the worker runs at most one attempt into that storage at a time. A dead storage then costs one probe attempt, not seven slots and thousands of log entries.
- When an attempt into a storage succeeds, every pending copy into that storage becomes ready to run at once. After an outage, the backlog drains in WAL order instead of waiting up to an hour per segment.

Rejected:

- A time-based lease, like the file deletion worker's (`backend/internal/modules/storages/internal/files/pending_deletion_repository.go:186-224`). A FULL copy can run for hours, and `single-instance-runtime` guarantees one process. Change 2 rejected it for the same reasons.
- One worker for logical and physical over a polymorphic queue. Five kinds of artifacts with different order and publication rules would turn it into a switch on the kind, and `docs/architecture.md` forbids that outside a registry.
- Limits per pair of database and target storage. Many databases could then direct dozens of streams into one storage, which is exactly what the logical limit protects against.

### 7. The fence checks the list row and the history generation

`StoragePublication` names the list row the attempt writes under (`config_storage_id`) instead of the storage and the generation. `CheckStoragePublication` passes when that row still exists and the config's history generation equals the attempt's generation. The backup row, the WAL streamer and the history upload remember both values at start. An attempt writes into the storage that was primary at its start and publishes the result under that list row. A new attempt writes into the current primary storage.

Under the same locks, an INCR completion also checks that its parent backup exists. A removal whose plan deletes the parent of a running INCR deletes that INCR's row with the parent's subtree, because the `RESTRICT` foreign keys keep an INCR row from outliving its parent, and stops its execution after commit. A late completion that passed the fence but did not find the parent is not published. Today `BackupLifecycle.transition` does not check the parent (`physical/catalog/backup_lifecycle_service.go:113-140`).

- Reordering keeps all list rows, so a FULL writing into the former primary storage completes and is published there. Its copy in the new primary storage is scheduled by decision 4.
- Removing a storage deletes its row, so work writing into it can no longer publish. A storage removed and added again gets a new row with a new `id`, so the old attempt stays stale.
- Clearing the list deletes all rows.
- A history reset increments the generation (decision 8), so work from the old history cannot publish into the new one, and a history upload still in progress cannot reuse an existing record either.

`storage_generation` is renamed to `history_generation` in `backups_configs` and `backups_physical`. A logical save stops touching it, because logical publication does not use the fence.

A WAL commit rejected by the fence keeps the local segment file and releases its claim in a context that ignores cancellation. The streamer of the current primary storage then uploads it. The local file is deleted only when the commit succeeds or when the database or the claim no longer exists. The manager restarts the streamer when the primary storage changes. It deletes the queue directory only when the history generation changes (decision 8).

Rejected:

- Keeping the generation increment on every change of the primary storage. That is exactly what loses WAL today: up to four in-flight segments fail the fence, and their local files are deleted.
- A fence that compares only the primary storage. Reordering would cancel a FULL that might have been running for hours, and would still lose in-flight WAL.

### 8. History generation and reset

The history generation grows in two cases. The first is a list change after which no available chain remains. The second is assigning a non-empty list after the list was cleared while artifacts are stored. In both cases it grows whether backups are enabled or not. If backups are enabled, the save also writes a FULL request. If they are disabled, the incremented generation is enough: there is no chain started under the current generation, so the first backup after enabling is a FULL.

- The second case keeps today's rule: after clearing, the stored history cannot be continued. While the list is empty, no WAL is transferred, so the archive has a gap, and the source database may have moved on.
- An assignment after clearing treats every storage that holds copies but is absent from the new list as removed, as change 2 does for logical backups. Copies in the storages of the new list move to the new list rows (decision 10). They stay restorable by backup ID and within their ranges, and their pending copies are copied again. Today such an assignment deletes the whole history.

When the generation grows:

- running backups and the streamer stop after commit;
- the streamer's queue directory is deleted, because its segments belong to the old history;
- an INCR continues only a chain whose FULL started under the current generation, so a failed FULL cannot be followed by an INCR on the old chain;
- the database's history indicators are reset (`databases.ResetBackupHistory`).

Rejected:

- Deleting the whole history on an assignment after clearing, as today. A user who cleared the list and assigned the same storage again would lose all backups.
- Letting the chain continue after clearing. It would continue across an unarchived WAL gap.

### 9. A change of the primary storage keeps the chain

When a different storage becomes first in the list:

- New artifacts are committed in it. A backup already writing into the former primary storage completes there if that storage stays in the list (decision 7).
- The streamer restarts on the new primary storage and keeps the local queue. The claim key `(database_id, timeline_id, start_lsn)` prevents uploading a segment twice.
- An INCR reads its parent's manifest through the shared opener from decision 12: from the parent's first stored copy in list order, moving on to the next one (`physical/backuping/parent_manifest.go:17-28`). PostgreSQL needs only the manifest for `pg_basebackup --incremental`.
- No FULL is required while the chain stays available. If the new primary storage has not synced yet, the chain is still available through the copies in the other storages of the list.

Rejected: a FULL on every change of the primary storage. Swapping two synced storages would waste a full backup of a large database.

### 10. List changes

The physical save replaces `requestPhysicalStorageChangeCleanup` with a diff of the lists under its own locks. `RemoveBackupsForStorageChange` and its "delete everything" branch go away. Cancelling running work and collecting unfinished writes into the removed storage (`physical/config_reaction_service.go:26-66`) move to the removal path.

- **Added storage.** A new list row. First, the save moves the database's copies that the storage already holds, in all three tables, to the new list row, as logical `PlanCopiesInAddedStorages` does through `reassignSelection`. Such copies exist only after a cleared list or for data moved by the migration (decision 3). Then it inserts a `PENDING` copy for every committed artifact and every completed FULL or INCR without a copy in this storage. So the unique key `(artifact, storage_id)` holds, and the worker and the fence see the moved copies under an existing list row. This matches change 2: there is no option to skip existing artifacts.
- **Order.** Positions are rewritten, and the first storage becomes primary. If the primary storage changed, the streamer restarts.
- **Removed storage.** One removal plan, built from the loaded chain catalog and the copies, says which copies and artifacts go. Both the save and the removal impact estimate use it (decision 11), so the warning matches what the save deletes.
  - copies in the removed storages are deleted, and their files are queued through `RequestScopedFileDeletions` with the database and workspace scope;
  - a FULL without a remaining `STORED` copy goes together with all INCRs built on it;
  - an INCR without such a copy goes together with all INCRs built on it (`DeleteIncrementalCascade`), while the FULL and earlier INCRs stay. The cascade can also take an INCR that has a copy elsewhere;
  - a WAL segment without such a copy goes and leaves a WAL gap;
  - history without such a copy goes and is published again by decision 13;
  - WAL and history that keep a `STORED` copy stay, even if only the removed chain needed them. Retention deletes WAL and history that no stored backup needs, by its own rules, so the removal plan does not repeat the WAL ownership logic;
  - the cascade runs without retention's WAL byte budget (`physical/chains/service.go:217-226`), because a partial deletion would break the invariant.
- **Running work.** A removal that deletes copies gets 409 `in_use` and changes nothing while a restore set stream of this database runs. A backup or streamer writing into the removed storage stops after commit and does not block the save. A running INCR whose parent the plan deletes stops the same way (decision 7). Logical rejects a removal while its dump writes into the storage being removed, but physical cannot. The primary storage of a database with WAL streaming is written constantly, so a rejection would make removing the primary storage impossible.
- **Restore set streams.** A stream counts from its start, when it selects the restore set, until its end: success, error or client disconnect. An issued token without a stream does not count. Its stream selects the set from the catalog as of its own start. So after a removal saved before that start, the set contains no removed artifacts, or the stream gets the existing 409 for an unreachable target. `restorestream` keeps an in-memory registry of running streams by database ID. `single-instance-runtime` guarantees one process, so the registry needs no table and no crash recovery.
  - The stream start runs one transaction. It locks the config row `FOR KEY SHARE`, selects the restore set, registers the stream and commits. If the transaction fails, it unregisters the stream.
  - The stream end unregisters in a deferred call.
  - The save holds the config row `FOR UPDATE`, which waits for a stream start in progress, and then asks the registry. Either the stream registered first and the save gets 409, or the save committed first and the stream selects the set from the new catalog.
- **No available chain left.** If no chain that can be continued remains after the removal, the history generation grows, and with backups enabled a FULL request is written (decision 8).

The save does not contact the removed storages. A database error before commit answers 500 `internal` and changes nothing.

Rejected:

- Forbidding removal until sync finishes. A dead storage will never finish it, and that is exactly the storage the user needs to remove.
- A save with a consent flag and a 409 listing the losses. Change 2 rejected this: under the api-design rules, `detail` is not for people.

### 11. The removal impact estimate for a physical config

The operation `getBackupConfigStorageRemovalImpact` stays as it is. For a physical config, it runs the removal plan from decision 10 without writing and answers:

- `backupsToDeleteCount`: FULL and INCR together, including the cascade;
- `fullBackupsToDeleteCount` and `incrementalBackupsToDeleteCount`;
- `lostWalSegmentCount`;
- `lostWalTimeRanges`: up to 10 of the newest runs of lost segments contiguous on one timeline, each a `WalStreamTimeRange` from the receive times of its first and last segments.

The four new fields are required and are zero or empty for a logical config. The losses include artifacts that have no `STORED` copy in the remaining storages, whatever the status of their copies there, `COPYING` included. The interface follows the logical confirmation from `backup-copies`. It confirms every removal, and when something is lost it shows the number of FULLs and INCRs and the lost WAL ranges. The `completedBackupCount` condition in `EditBackupConfigSection` now works for physical configs too, because decision 14 fills that field. The physical switch warning `confirmPhysicalStorageSwitchAndSave` goes away.

Rejected:

- Counting artifacts without a remaining stored copy, as the logical query does (`config/config_storage_repository.go:200-222`). It misses the INCRs that a lost parent takes with it.
- One WAL interval from the first to the last lost segment. One failed segment from yesterday plus the last hour would read as a day of lost WAL.

### 12. Reading a copy

For each artifact, restore gets its `STORED` copies: first in list order, then outside the list. It opens the first one. On an open error or a missing file, it moves to the next one, as long as no byte of the artifact has been sent. An error after the artifact's transfer has started ends the stream, as now: the tar stream is already at the client.

The rule "open the first stored copy that opens" already exists twice (Context). It becomes one opener in the storages module. `OpenFirstStoredFile` takes an ordered `[]storages.StoredFileReference` and returns the first file that opened, or an error joining the open errors. It sits in the module's public contract next to `StoredFileReference`. Five places use it:

- the logical restore pipeline instead of `openStoredFile`;
- the logical copy worker instead of `openCopySource`;
- the physical restore writer for the archive, the manifest, the WAL segment and the history file;
- reading the INCR parent's manifest (decision 9);
- the physical copy worker (decision 6).

A physical backup artifact only builds its list of references in list order. The loop that moves to the next copy, and its tests, exist once.

Rejected:

- A separate physical copy reader in `physical/restorestream`. It would be a third copy of the same loop.
- Continuing mid-stream from another copy at an offset. Not every provider can read from an offset, and the encrypted stream is verified in blocks, so the seam between two sources would need its own check.

### 13. Lost history is published again from the source database

While the streamer runs, the WAL stream manager checks on every reconcile pass whether the catalog has WAL or backups on a timeline above 1 without a history row. For each such timeline in the source database's history, it calls `UploadHistoryFile`. That reads the history from the source database through `TIMELINE_HISTORY` and publishes it into the current primary storage. The manager reconciles every 15 seconds, so while the source database answers, history is published again within a minute. PostgreSQL keeps the `.history` files of all ancestors in `pg_wal`, so the source database can return the history of any timeline on its line. Publication is idempotent by `(database_id, timeline_id)`. When the source database is unavailable or no longer knows the timeline, the history stays missing. The WAL above it stays protected as waiting for history, and the chain stops at that fork point by the existing rules.

Rejected:

- Counting history in the removal impact estimate and leaving it lost. A chain on timeline 2 and above would silently lose PITR until the next FULL on that timeline, and the Monitoring verdict would not explain why.
- Copying history files into all storages before allowing a removal. That blocks removing a dead storage, as in decision 10.

### 14. Statuses, marks and the sync summary

The contract and the interface repeat the logical shapes:

- `PhysicalBackupListRow.copies` is an array of `PhysicalBackupCopy` with `storageId` and `status` from the new enum `PhysicalBackupCopyStatus` (`PENDING`, `STORED`, `FAILING`). It is ordered by the current list, then the rest. `COPYING` is returned as `PENDING`. A copy not in `STORED` with `last_failed_at` is returned as `FAILING`. `last_error` never reaches the API.
- A completed FULL or INCR row carries its copies. Rows of a running, failed or cancelled backup carry no copies, even though a running one has a `PENDING` copy in the primary storage in the table. A WAL range row carries one entry per storage of the current list, folded over its segments: `FAILING` if the copy of any segment fails, otherwise `PENDING` if any waits, otherwise `STORED`. Decision 3 guarantees a copy row for every segment in every storage of the list, so the fold never meets a missing copy. The fold runs in the grouping query `physical/catalog/catalog_repository.go:21-118` and only for the rows of the page.
- The interface shows marks only when the list has more than one storage, and only on completed FULL and INCR rows and on WAL range rows. It follows the logical rules for colors, tooltips, reduced motion and live updates.
- The sync summary and `completedBackupCount` for a physical config count completed FULLs and INCRs by the same status rule. WAL is not part of the summary: a range can hold thousands of segments, and the Monitoring tab answers the WAL question with a point in time (decision 15). The Storage section shows the primary storage label and the summary for physical configs the same way as for logical ones.

Rejected: a "copy not scheduled" state. Every storage of the list gets a copy of every artifact, so such a state never occurs.

### 15. Restorability per storage

`WalStreamStatistics` gets `storageRestorability`, an array of `WalStreamStorageRestorability` with `storageId`, `latestRestorableAt` and `secondsBehindLatestRestorable`. The last two are `null` when this storage alone cannot restore the database. The value comes from the same reachability definition as the overall moment (`physical/chains/restore_set_service.go:88-128`, `restore_coverage_service.go:45-68`). It gets one more parameter, the copy scope: "any stored copy" or "a stored copy in storage S". The scope limits the candidate backups, history and WAL that the reachability definition loads. In the scope "a stored copy in storage S", a WAL segment without a `STORED` copy in S ends the range, like a gap. `secondsBehindLatestRestorable` is the difference from the overall `latestRestorableAt`, not from the primary storage, which can itself fall behind after a change of the primary storage. Only the statistics compute it. The Monitoring tab requests the statistics every 30 seconds, and the once-per-second live values do not request them.

The Monitoring tab shows these values next to the overall moment. Its default text follows the plain-language rule, for example "B: up to 11:40, 20 minutes behind", without the word "lag". The field names avoid "lag" too, because in this contract it means WAL held by the replication slot, in bytes (`walLagThresholdBytes`, `slotLagBytes`).

Rejected:

- Only the number of segments not yet copied. The user needs to know "up to what moment I can restore if the primary storage disappears", and a number does not answer that.
- The time of the oldest artifact not yet stored. It ignores chains and history, so it can promise a moment that a restore from this storage will not reach.

### 16. Usage, transfer and `in_use`

- **Usage.** The totals add up every `STORED` copy of a completed FULL or INCR and of a committed WAL segment. The size counts toward the copy's storage and toward the database (`usage/usage_repository.go:25-52`); this is the logical rule of change 2. `PhysicalBackupPage.totalUsageMb` uses the same query.
- **Storage transfer.** `listDatabaseIDsUsingStorage` (`config/config_repository.go:342-358`) also counts the three physical copy tables in any status. A storage that holds a copy of a database outside the target workspace gets 409 `in_use`, both on its own and when transferred together with the database. This also closes the case of a cleared physical list, which slips past the check today.
- **Storage and workspace deletion.** They get `in_use` from the new `RESTRICT` foreign keys without new code.
- **Database transfer with a storage change.** It replaces the list with one storage of the target workspace. That storage cannot hold copies of the database, so the rules of decision 10 delete every artifact, and decision 8 requests a FULL. The transfer gets 409 `in_use` and transfers nothing while a restore set stream of this database runs, by the same check as the save. For a logical config, the existing rejection while a restore runs applies.
- **Database copy.** Only the logical config is copied together with the database (`config/event_handler_service.go:53`), so physical copies are not involved.

### 17. Startup, instance recovery and migration of existing rows

**Recovery at startup** returns the `COPYING` copies of all three tables to `PENDING`.

**Instance recovery from a snapshot** (`instancerecovery/state_repository.go:25-65`):

- returns physical copies from `COPYING` to `PENDING`;
- deletes the primary copy rows of physical backups that it marks as failed;
- deletes WAL claims with `committed_at IS NULL` instead of `file_name IS NULL`;
- the restore set stream registry lives in memory and starts empty, so it needs no recovery;
- deletes all rows of `backups_storage_write_incidents` without notifications (decision 20). The first failure time from the snapshot belongs to the past, and a new incident opens by the general rules;
- still discards the deletion obligations from the snapshot, as for logical copies.

**One migration**, in one transaction, per the "Migrations" section of `docs/architecture.md`:

1. Create the three copy tables with constraints, one statement per table and constraint, without indexes. Add `committed_at` to the WAL table.
2. Insert copies of existing rows. `config_storage_id` is the storage list row of that row's storage if it exists, otherwise `gen_random_uuid()`:
   - a `COMPLETED` backup gets a `STORED` copy with its file names;
   - an `IN_PROGRESS` backup gets a `PENDING` primary copy with its file names; recovery at startup then marks it as failed and queues its files;
   - backups in other statuses have already handed their files to the deletion queue and get no copy;
   - a WAL row with `file_name` gets a `STORED` copy and `committed_at = received_at`, while a claim without it gets no copy;
   - every history row gets a `STORED` copy.
3. For every committed artifact without a copy in the config's storage, insert a `PENDING` copy there. Today's storage switch rule keeps the WAL a FULL in the new storage needs "wherever it is stored", so such artifacts exist. After this step the invariant of decision 3 holds, and the worker syncs them.
4. Create the regular and partial indexes from decision 2 after the inserts.
5. Drop `storage_id`, `file_name` and `manifest_file_name` from the catalog tables together with their foreign keys and indexes. Rename `storage_generation` to `history_generation` in `backups_configs` and `backups_physical`.
6. Create the empty table `backups_storage_write_incidents` from decision 20.

Before this change, a physical config has at most one storage, so step 3 is one `INSERT ... SELECT` per table. The down migration refuses, like its neighbors, and points to restoring a backup of the internal database.

Rejected: moving rows in background batches after startup. While the move runs, part of the catalog would have no copies, and the invariant of decision 3 would not hold.

### 18. Interface

- **List selection.** `PhysicalBackupConfigFields` passes `canListSeveral`, like logical. The selection component from change 2 is used as is.
- **Removal confirmation.** Physical configs use the logical flow in `EditBackupConfigSection` with the extra counts and WAL ranges from decision 11.
- **Marks.** `logical-backups` and `physical-backups` are local areas of one slice, `pages/databases`. `docs/architecture.md`, "Database page layout", says areas import each other directly, and what areas share lives at the page root. So the marks move to the page root. The model `getLogicalBackupCopyMarks` together with `LogicalBackupCopyStatus` moves to `pages/databases/model` as `getBackupCopyMarks` and `BackupCopyStatus`. The component `LogicalBackupCopyMarks` moves to `pages/databases/ui` as `BackupCopyMarks`. They take a list of `{storageId, status}` instead of `LogicalBackup`, and their dictionary keys are renamed from `backups.logical.list.copies.*` to the method-neutral prefix `backups.list.copies.*` in every locale dictionary. `pages/databases/physical-backups` shows them in the table and in the mobile cards.
- **Sync summary.** The Storage section of the physical settings shows the primary storage label and the summary with the logical component.
- **Monitoring.** `pages/databases/wal-monitoring` shows the moment of each storage and how far behind it is.

### 19. Documentation

`docs/architecture.md`:

- "Stored files" and its subsection "Backup copies" extend copies to physical backup artifacts. They describe the fence by list row and history generation and explain why WAL is copied after commit instead of fanned out from the local queue.
- "Data" says that a copy row describes a file in a storage for physical backup artifacts as well.
- "Storage switches" replaces "for a physical config its whole history" with the removal rules from decision 10. The item "WAL stays consistent after cleanup" says that removing a storage deletes only artifacts without a `STORED` copy, and that retention removes WAL and history no stored backup needs.
- "Physical backups" replaces "history published in the FULL's storage" with the availability rule from decision 3.
- "Reject publication into replaced storage" says that physical work checks the remembered list row and history generation, not the storage generation.
- "Timeline history" says that history follows the write receipt and fence rules from decision 7, not "storage-generation rules".
- "Backup copies" describes the storage write incident from decision 20: what counts as a failure, the 15-minute threshold, the daily repeat and the recovery notification. It also says that writes do not switch to another storage on their own (decision 21).

`docs/glossary.md`:

- a new term "Physical backup artifact": a FULL or INCR together with its `.manifest`, a WAL segment or a timeline history file;
- a new term "History generation": a counter of a physical config that grows only when the physical history resets. Work started before a reset cannot publish, and no INCR continues a chain started before it. It differs from the backup type, which says how one backup was taken, and from a timeline, which PostgreSQL creates on promotion. A promotion does not change the history generation;
- "Primary storage" now covers physical backup artifacts too;
- "Backup copy" now covers physical backup artifacts too;
- "Pending backup request" names as its sources a manual start, a WAL slot rebuild and the physical history reset from decision 8, not a storage change;
- a new term "Storage write incident": the state of a storage list row, that is, a pair of database and storage, in which 15 minutes have passed since the database's first failed write into that storage without a successful write since, even if no new attempts followed. It opens with a notification and closes with the first successful write. A failed backup is not an incident; the backup notification reports it.

### 20. Storage write incident

The rule "every storage of the list must work, and if it does not, someone knows" is the same for logical and physical. The shared package `backups/internal/storagewriteincidents` holds it.

**What counts as a failure.** A write into the target storage failed: a copy of a logical backup or a physical backup artifact, or an upload of a WAL segment or timeline history into the storage it writes to. These do not count as a failure: an attempt cancelled by a stop, by removing the storage from the list, by deleting the artifact or by the fence, and a stale attempt rejected by `attempt_count`. The copy worker tells apart which side the error is on. An error opening or reading the source, including a read that breaks off mid-transfer, does not count as a failure of the target storage: the copy stays `FAILING`, and no incident opens or extends for the target. An unavailable source gets an incident of its own from its own writes if they fail. A failed logical dump, FULL or INCR does not count either: each of them already sends a failed-backup notification. Its message names the storage together with the error. There are never two notifications about one event.

**State.** The table `backups_storage_write_incidents` has the primary key `config_storage_id` and the columns `first_failed_at`, `last_failed_at`, `last_notified_at NULL` and `failed_writes TEXT[]`. `failed_writes` accumulates the kinds of writes that failed during the incident (`BACKUP_COPY`, `WAL_SEGMENT`, `TIMELINE_HISTORY`), so that the notification names what exactly is not being written. The foreign key `config_storage_id` references `backups_config_storages(id)` with `ON DELETE CASCADE`. Both tables belong to the backups module, and an incident row does not describe a file, so the cascade is allowed by the "Data" section of `docs/architecture.md`. The database and the storage are reachable through the list row; there are no direct keys to `databases` and `storages`.

- Removing a storage from the list, clearing the list and deleting the database delete list rows, and the cascade closes their incidents in the same transaction, without a notification. No incident row prevents deleting a storage.
- Reordering the list and saving the same list again keep the list rows, so the incident and its `first_failed_at` survive them.
- The window counts from the first failure without a successful write since, not from the number of attempts. If no attempts follow a single failure, the job still opens the incident after 15 minutes.
- `RecordWriteFailure` runs `INSERT ... ON CONFLICT (config_storage_id) DO UPDATE SET last_failed_at` in its own short transaction after a failed attempt, without touching `first_failed_at`. If the list row was already deleted, the insert fails on the foreign key, and the call does nothing.
- `RecordWriteSuccess` deletes the row with `RETURNING last_notified_at` after the commit of a successful publication. If a notification was already sent, it sends a recovery notification. A deletion error goes to the log, and the next successful write repeats the deletion. Deleting by primary key when the row is absent is cheap, even on every WAL segment.

**Notification.** The job `backups_storage_write_incidents` runs through `background.Runner` once a minute and selects rows where `last_notified_at IS NULL AND first_failed_at <= now - 15 minutes` or `last_notified_at <= now - 24 hours`. It writes `last_notified_at`, commits and sends the notifications after commit. Sending does not block the job, per the `notifiers` rule. The threshold and the repeat interval are fields of the package configuration, with values of 15 minutes and 24 hours. Tests with live physical cycles, where `App.Clock` is nil, shorten them through an `apptest` option.

- The trigger is checked at send time. If it is enabled in the middle of an incident, the notification goes out on the job's next check. If it is disabled, `last_notified_at` stays empty, so a recovery without a sent incident notification sends nothing either.

- The incident and the recovery go under the existing `BACKUP_FAILED` trigger. The incident gets the `BACKUP_FAILED` category and the recovery gets `BACKUP_SUCCESS`, so that the webhook category filter reads them naturally.
- The text names the database, the workspace, the storage by name, the time of the first failure and the kind of writes: backup copies, WAL or history. The provider's error text does not go into the notification; it stays in the log, without secrets.
- The failed-backup notification names the storage and passes the provider's error through `logging.RedactError`, like a copy's `last_error`. Credentials, signed URLs and request headers do not appear in it.
- The `chainAlertArchiveStale` alert stays. It answers a different question: whether the restorable moment has stopped.

Rejected:

- A new trigger such as `STORAGE_WRITE_FAILED`. Existing configs would not get it without a migration, and it would need a new API enum value, an interface field and dictionary strings. `BACKUP_FAILED` is already enabled by default, and whoever wants to know about failed backups wants to know about this too.
- A notification on the very first failure. Networks and clouds have short outages, and the user would get noise. In 15 minutes the worker makes several attempts with a pause starting at 1 minute, and the local WAL queue holds at least 512 MiB by default.
- An in-memory throttle, like the chain alerts have. A restart would repeat the notification or lose the time of the first failure.
- Deriving the incident from the copy rows. WAL and history uploads into the primary storage leave no failed copies behind: the claim is released, and the file waits in the queue.

### 21. A storage failure does not switch writes on its own

When the primary storage is unavailable, writes do not move to another storage. WAL reception and backups behave as with an unavailable single storage, and the incident from decision 20 notifies. Recovering from the outage stays with the user: put another storage first or remove the unavailable one. Both operations are already defined by decisions 7, 9 and 10.

- After reordering, the manager cancels the streamer of the old primary storage. Uploads stuck on it end through cancellation or the stalled stream limits from `backup-streaming`, their local files stay, and their claims are released (decision 7). The streamer of the new primary storage uploads the queue without waiting for the old uploads.
- An INCR whose parent is stored only in the unavailable storage cannot read the parent's `.manifest` and fails with a failed-backup notification. Only a storage where the parent is stored continues the chain. If the user removes the unavailable storage and no chains remain, decision 8 requests a FULL.
- When the storage comes back, the queue drains, and the worker stores all pending copies. The first successful write closes the incident.

Tests pin these paths for both methods. For a storage failure, tests use `StorageNamespace.MakeUnavailable` and `MakeAvailable` from `internal/app/apptest`, as in the logical copy tests. For a source that breaks off mid-transfer, they use a new S3 proxy with a read cutoff in the same place.

Rejected: automatically switching to the next storage of the list. The storages would end up with different sets of WAL and backups. It would need a rule for which storage is currently primary and a sync in both directions after the return, that is, the second source of truth that decisions 2 and 5 rejected.

## Risks / Trade-offs

- [WAL copy load on a busy database] → Limits per target storage and per process. When copying cannot keep up, the delay grows and is visible on the Monitoring tab, and the primary chain is not affected.
- [One dead storage shared by a hundred databases gives a hundred notifications] → The incident is tracked per pair of database and storage, because databases have different notifiers. The repeat goes once a day, not on every attempt.
- [Copies fall behind, so a window with a single copy always exists] → This is the cost of copying after commit. The tab shows the moment each storage can restore to.
- [Egress when reading from a cloud source] → The source is the first stored copy in list order, so the user controls it through the order of the storages. The documentation warns about egress, not the code.
- [Migration of millions of WAL rows] → A set-based `INSERT ... SELECT` with indexes created afterwards. The upgrade test runs the migration on data from the previous release. Migration time grows linearly with the number of segments, and while it runs the server accepts no requests.
- [The WAL copy table grows N times faster than the catalog] → The partial index on unstored copies keeps the worker's selection small. Retention deletes copy rows together with their segments in one transaction.
- [Removing a large secondary storage deletes millions of copy rows inside the save] → Set-based deletions with `RETURNING` into deletion requests. Saving such a list can take seconds, and tests check its correctness, not its speed.
- [Copy publication races with storage removal] → Publication checks the list row in the transaction that spends the receipt, and the loser's files go to the deletion queue. A storage removed and added again gets a new list row.
- [A copy races with retention] → Deleting an artifact deletes its copy rows and cancels running attempts. Publication then does not find the artifact and does not spend the receipt.
- [A restore set stream blocks removal for hours] → The save answers 409 `in_use` at once, and the user retries after the download. The removal impact estimate answers during the stream.
- [History cannot be published again because the source database no longer knows the timeline] → The WAL above it stays protected as waiting for history, and the chain stops at that fork point. The next FULL on the live timeline publishes its history.
- [A WAL gap from a removed storage] → The removal impact estimate names it before the save. The next FULL or INCR covers it, like any WAL gap.

## Migration Plan

1. Roll out the release. The migration runs before the server starts serving requests (decision 17).
2. Every physical config still names one storage, so behavior does not change until the user adds a second storage. The worker copies the artifacts that step 3 of the migration scheduled.
3. Rollback: migrations are one-way (`docs/architecture.md`, "Migrations"). Rolling back means restoring a backup of the internal database taken with the previous image.

## Open Questions

- Whether users need a per-storage copy bandwidth limit. The answer changes no spec or task here. It can be added later as a worker setting.

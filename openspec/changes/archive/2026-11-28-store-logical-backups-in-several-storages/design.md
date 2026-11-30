# Design

## Context

Why this change is needed is stated in `proposal.md`, section Why. This document covers only what shapes the approach.

**One storage per config and per backup.** Logical and physical share the `BackupConfig` structure with its `StorageID` field (`backend/internal/modules/backups/internal/config/backup_config.go:51-60`) and one `backups_configs` row with the columns `storage_id`, `last_selected_storage_id` and `storage_generation` (`config/config_repository.go:49-57`, `:432-449`). A logical backup also has a single `StorageID` field (`logical/logical_backup.go:39`), and the whole chain reads it:

- starting a backup copies the config's storage into the backup row (`logical/service.go:364`), and the pipeline writes the dump to it (`pipeline/backup.go:137-144`);
- restore, download and restore verification open the file through `GetStoredBackup` (`logical/logical_backup.go:63-82`) and `OpenBackupFile` (`pipeline/backup_file.go:12-13`, `logical/backup_file_service.go:38-45`, `logical/verification_service.go:11-22`);
- deletion builds the file reference through `getStoredFile` (`logical/logical_backup.go:84-86`, `logical/service.go:492-503`);
- usage sums the size by `backups_logical.storage_id` (`usage/usage_repository.go:25-52`).

Paths here and below are relative to `backend/internal/modules/backups/internal/` unless given in full.

**Changing the storage deletes the history today.** Saving a logical config with a different storage deletes all logical backups of the database and queues their files for deletion (`configsave/logical_save_service.go:44-63`, `configsave/storage_change_cleanup_service.go:23-70`, `logical/database_backups_removal_service.go:29-49`). Transferring a database does the same through `SwitchStorage` (`configsave/storage_switch_service.go:17-38`, `transfer/service.go:96-158`).

**Storage protection relies on foreign keys.** Deleting a storage fails on a violation of an `ON DELETE RESTRICT` foreign key (`backend/internal/modules/storages/internal/storage/deletion_service.go:22-77`), and the `backups_logical` and `backups_configs` tables reference storages exactly that way (`backend/migrations/20261026090000_restrict_storage_references.sql:18-29`, `20261027120000_move_backup_configs_into_module.sql:174-177`). Transferring a storage fails if a database outside the target workspace uses it (`config/event_handler_service.go:16-38`).

**Physical depends on a single storage more deeply.** Its publication fence compares the config's storage and generation (`config/storage_publication_service.go:9-30`), and backup start and completion, WAL and history call it (`physical/catalog/backup_lifecycle_service.go:42-47`, `physical/walstreaming/wal_upload.go:440`, `physical/timelines/history_upload.go:272-293`). This change leaves the physical logic alone: physical only reads its storage from the new list.

**There are two models of background delivery.** Databasus backups keep a row per copy with a status, an attempt count, a next attempt time and a selection generation, and they deliver copies in separate goroutines with a backoff from 1 to 15 minutes (`backend/internal/modules/instancebackups/internal/catalog/copy.go:9-57`, `delivery_service.go:22-193`). The file deletion worker claims work with `FOR UPDATE SKIP LOCKED` and fences attempts with a generation (`backend/internal/modules/storages/internal/files/deletion_job.go:56-259`, `pending_deletion_repository.go:186-308`).

**Dependency.** The change `remove-backup-metadata-files` removes the `.metadata` sidecar. After it, a logical backup has one file, and the salt and IV live only in the `backups_logical` row. A copy is one file.

**Constraints.** The root `AGENTS.md`: code units of one concept per file, names that state intent, no backward-compatibility shims. `backend/AGENTS.md`: files are written and deleted only through the file store of the storages module, publication consumes the receipt in the publishing transaction, periodic work runs only through `background.Runner`, goroutines only through the `lib` helpers, time comes from the clock in `Deps`, and migrations follow the "Data" and "Migrations" rules. `frontend/AGENTS.md`: types come only from the generated contract, Mantine for controls, dictionaries for every language. `docs/architecture.md`: "Data" (references between modules are `RESTRICT`), "Backup data flow" (backup data never touches the disk), "Stored files" (receipt and deletion queue), "HTTP API" (contract first, and the compatibility policy allows breaking the user API together with the frontend).

## Goals / Non-Goals

**Goals:**

- One storage list model for both methods, on which change 3 will place copies of physical backups without a new config migration.
- Copying of a logical backup that survives an unavailable storage, a Databasus restart and deletion of the backup mid-copy, and leaves no orphaned files.
- Exact numbers for the interface: the status of each copy, a summary per storage, and the number of backups that removing storages will delete.

**Non-Goals:**

- A copy table and a copy worker shared by logical and physical. Change 3 will add its own.
- A time-based copy lease for several processes: Databasus runs as a single instance (spec `single-instance-runtime`).
- Faster copying through parallel writes of parts of one file.

## Decisions

### 1. Mirror: one retention per database

All storages in the list hold the same set of backups. The database's retention decides which backups live, not which copies. So a blue circle always means "not copied yet", and a backup disappears from the list everywhere at once.

Rejected: a separate retention for each storage, like a backup copy job in Veeam. Then a storage gets its own set of retention and GFS settings, the circle gets a third value, "deleted by this storage's retention", and a backup row lives as long as any storage holds it. That doubles the behavior and the interface. The copy table from decision 3 does not prevent adding this later.

### 2. The config's storage list is a separate table

A new table `backups_config_storages` holds a row for each storage of a config: `id`, `database_id`, `storage_id`, `position`. Constraints: uniqueness of `(database_id, storage_id)` and `(database_id, position)`, a foreign key to `backups_configs` with `CASCADE` inside the module, and one to `storages` with `ON DELETE RESTRICT`. The `backups_configs.storage_id` column is dropped. `storage_generation` and `last_selected_storage_id` stay: only physical reads them (`physical/config_reaction_service.go:35-50`), and they refer to the primary storage. The primary storage is the row with `position = 0`. Today `upsertBackupConfig` takes `last_selected_storage_id` from `storage_id` (`config/config_repository.go:432-449`), and the logical save increments `storage_generation` when the storage changes (`configsave/logical_save_service.go:61-63`). After the change both values follow the primary storage: saving a non-empty list writes its primary storage to `last_selected_storage_id`, and `storage_generation` grows for logical and physical only when the primary storage changes or the list is cleared.

The row's `id` is the identity of the selection. Removing a storage deletes the row, and adding it again creates a new row with a new `id`. A copy remembers the `id` of the selection it is being copied under, and it is published only if a row with that `id` still exists. This gives the "selection generation" from the task without a separate counter.

Rejected:

- A `storage_ids UUID[]` array in `backups_configs`. PostgreSQL cannot put a foreign key on an array element, and storage deletion would lose the schema protection that `in_use` relies on (`docs/architecture.md`, "Data").
- Separate columns for the primary and secondary storages. Ordering and removing the primary storage turn into special cases.
- A generation counter on the selection row, like `selection_generation` for Databasus backups. When the row is deleted the counter is lost, so it would have to live on the config. A new `id` gives the same thing for free.

The physical config uses the same table with at most one row. Saving a physical config with a list longer than one gets 400 `invalid_request` in `config/physical_config.go`, next to the rest of the validation. The physical publication fence compares the primary storage from the table (`config/storage_publication_service.go:9-30`). This is the foundation: the list model, the API shape, the `in_use` and transfer rules over the list, and selection as a list in the frontend.

### 3. A copy table for logical only

A new table `backups_logical_copies`: `id`, `backup_id`, `storage_id`, `config_storage_id` (the selection identity, without a foreign key: the selection row may disappear before the copy), `file_name`, `status` (`PENDING`, `COPYING`, `STORED`), `attempt_count`, `next_attempt_at`, `last_failed_at`, `last_error`, `stored_at`, `created_at`. Uniqueness of `(backup_id, storage_id)`. The foreign key to `backups_logical` is `ON DELETE RESTRICT`, and the one to `storages` is `ON DELETE RESTRICT`.

`RESTRICT` on the backup is chosen deliberately, even though `CASCADE` is allowed inside a module. A copy row describes a file in a storage, and a cascade would delete it without a file deletion request. With `RESTRICT` a forgotten cleanup fails loudly, as "Data" in `docs/architecture.md` requires.

`storage_id` and `file_name` leave `backups_logical`. Size, encryption, salt and IV stay on the backup: all copies hold the same bytes. Each copy has its own `file_name`, unique per attempt, as "Stored files" requires: a copy retry cannot touch an object that deletion already owns.

The `FAILING` status is not stored but exposed in the API: a copy that is not `STORED` and has a non-empty `last_failed_at` is returned as `FAILING`, and the other non-`STORED` copies, `COPYING` included, are returned as `PENDING`. A failed attempt records `last_failed_at`, and a successful publication clears it. So a copy retried after a failure stays `FAILING` until it is stored, and the red circle does not flicker on each retry.

Rejected:

- One copy table for logical and physical. A physical copy is a FULL, an INCR, a WAL segment or a history file, with different catalog keys (`physical/catalog/wal_segment.go`, `wal_history.go`) and chain rules. A shared table today would be guessing the requirements of change 3. The mechanism (statuses, backoff, publication through a receipt) is reused, the table is not.
- `storage_ids` and `statuses` array columns in `backups_logical`. They have no foreign key to the storage, and no status, error or attempts per copy.

### 4. Copying after the write

The dump is written only to the primary storage. After the backup is published, a background worker copies the file to the other storages.

Rejected:

- Writing the dump to all storages at once (fan-out). The slowest storage slows the dump down, and the snapshot of the production database is held longer; the limits on a stalled stream (`backup-streaming`) fire because of one bad storage; when one of three fails, the backup's status is unclear; and a retry is possible only with a new dump.
- First writing the file to disk, then delivering it to each storage, as Databasus backups do (`docs/architecture.md`, "Producing and delivering a Databasus backup"). The `backup-streaming` spec forbids database backup data from touching the disk, and a user's database can be larger than the free space.

The cost of this decision: the primary storage serves each file one more time, which is egress at cloud providers. Until copying finishes, the backup exists in a single instance.

### 5. Copy source and stream

The worker reads the file from the first `STORED` copy in the order of the current list, then from the other `STORED` copies, through the storage reader of the storages module, and writes it to the target storage through the file store's `WriteFile`. Reading and writing are joined by a stream with a bounded buffer, so memory does not depend on the backup size. If a source does not open, the next `STORED` copy is taken; an error mid-stream fails the whole attempt.

Rejected: always reading from the primary storage. If the primary storage is unavailable, copying stops even though the file exists in another storage.

### 6. Worker, concurrency and backoff

The job `backups_logical_copy_delivery` is registered in the backups module's `background.Runner` (`module/module.go:102-108`) with a 30-second interval and a wake-up signal. Backup publication, a config save that creates new copies and a finished copy wake it up.

A pass selects `PENDING` copies whose `next_attempt_at` has arrived and moves each to `COPYING`, incrementing `attempt_count`, with a single `UPDATE ... WHERE status = 'PENDING'`. Each copy runs in its own goroutine through the `lib/background` helper, like delivery for Databasus backups (`instancebackups/internal/catalog/delivery_service.go:32-56`). The work is registered by copy ID, so that backup deletion or storage removal can cancel it after commit.

Limits: one copy per target storage at a time and at most four copies per instance. One copy per storage keeps a sync batch from saturating a single NAS or SFTP server. Four is the same order as the parallel WAL uploads of one database (`physical-backups/wal-archiving`), and these copies share the network with live backups.

Backoff is exponential through `lib/backoff`: from 1 minute to 1 hour, with jitter from 50 to 100 percent, like the deletion worker (`storages/internal/files/deletion_job.go:239-247`). The first minute gets past a short outage quickly. The one-hour ceiling limits the delay after a long outage to an hour and avoids hammering a dead storage whose files weigh gigabytes. There is no attempt limit: the copy is needed as long as the storage is in the list.

Rejected:

- A time-based lease, like the deletion worker's (`pending_deletion_repository.go:186-224`). Copying a gigabyte file takes hours, the lease would have to be renewed, and the `single-instance-runtime` spec guarantees one process. Fencing by attempt number is enough: publication and error recording compare `attempt_count`, and a late attempt changes nothing. At startup all `COPYING` copies go back to `PENDING`, as in `instancebackups/internal/catalog/startup_service.go:17-60`.
- An attempt limit with a final `FAILED`. Then a copy to a storage that came back would need a manual action, and the interface would need one more state.

### 7. Copy publication

An attempt opens a write to the target storage and receives a receipt. Publication is a single transaction:

1. A shared lock on the config row, as at backup start (`config/service.go:122-141`).
2. `SELECT ... FOR UPDATE` on the copy row, checking `status = 'COPYING'` and the attempt's `attempt_count`.
3. A check that the `config_storage_id` selection row exists.
4. `ConfirmFileWrites` for the receipt and moving the copy to `STORED` with `file_name` and `stored_at`.

If the copy no longer exists (the backup was deleted or the storage removed) or the attempt is stale, the transaction publishes nothing. If the copy exists but the selection row does not (the list was cleared), the copy goes back to `PENDING` without recording a failure. In both cases the receipt is not consumed, and the regular deletion queue deletes the file. This is the same "Stored files" rule by which the backup itself is published.

Rejected: checking the selection before copying starts and not at publication. Removing a storage in the middle of a copy that takes hours would leave a `STORED` copy in a storage outside the list, which nothing would delete.

### 8. The primary copy is created together with the backup

Backup start (`logical/service.go:341-397`) creates the backup row and the `PENDING` primary copy row with the attempt's `file_name` in one transaction. The pipeline takes the storage and the file name from the primary copy. Backup publication (`logical/backup_run_service.go:96-148`) moves the primary copy to `STORED` in the same transaction and creates `PENDING` copies for the other rows of the list with their `config_storage_id`. A failed or canceled backup deletes the primary copy row together with a file deletion request (`logical/backup_run_service.go:152-217`), so a failed backup has no copies.

Rejected: keeping the primary storage and file name in `backups_logical` as before, and holding only secondary copies in the copy table. Then reads, deletion and usage have two sources of truth, and removing the primary storage from the list becomes a special case.

### 9. Changing the list is a diff of the old and new lists

Saving a logical config (`configsave/logical_save_service.go:11-71`) compares the new list with the current one under the database and config locks. An empty current list is compared with the set of storages where the database has copies: this generalizes today's rule "clearing keeps the history until the next assignment" (`configsave/storage_change_cleanup_service.go:29`).

- **Added storage.** A new selection row, and a `PENDING` copy is created for each `COMPLETED` backup without a copy in this storage. Backup completion takes the config lock (`logical/backup_run_service.go`, `LockAndGetLogicalBackupConfig`), so a list save and a backup completion do not overlap, and every completed backup has a copy in every storage of the list.
- **Clearing the list.** The selection rows are deleted, and copies and backups stay. Running copies are canceled after commit, their copies go back to `PENDING` by the rule of decision 7, and while the list is empty the worker does not pick them up.
- **A storage that returns after the list was cleared.** Its existing copies get the `config_storage_id` of the new row, and `PENDING` copies are copied again.
- **Removed storage.** First the running work is checked: if the dump of a running backup is being written to this storage, or a restore of any backup of the database is running (`restore/restore_repository.go:117-129`, as in `logical/database_backups_removal_service.go:79-84`), the response is 409 `in_use` with no changes. Otherwise, in one transaction: the copy rows in this storage are deleted, and their files are queued for deletion through `RequestScopedFileDeletions` scoped to the database and workspace; `COMPLETED` backups with no `STORED` copy left are deleted with all their remaining copies and the same requests; a running backup is left alone, because its primary copy is not `STORED` yet. After commit, copies to the removed storage are canceled. The save does not access the removed storage; a database error before commit returns 500 `internal` and leaves the config, the copies and the deletion obligations unchanged.
- **Order.** Positions are rewritten. The first storage of the new list becomes the primary one.

Rejected:

- Forbidding storage removal until sync finishes. A dead storage never finishes it, and the user could not get rid of it.
- Asking, when a storage is added, whether to copy existing backups to it. The choice would add a flag to the API, a dialog to the interface, a fourth circle state "copy not scheduled" and tests for each branch, and it is rarely needed: someone who does not need old backups in a second storage does not add the storage.

The cleanup counters in the response (`config/cleanup_service.go:13-63`) do not change: files of a removed storage fall into the same cleanup scope as with today's storage change.

### 10. The removal impact is a separate read

`GET /backup-configs/{databaseId}/storage-removal-impacts?storageId=...` (operation `getBackupConfigStorageRemovalImpact`) with a repeatable parameter responds with `{ backupsToDeleteCount }`: the number of `COMPLETED` backups whose `STORED` copies all lie in the named storages. The interface calls it when the user is about to save the list without some storage. The path is plural by the api-design rule. The read requires the right to view the database, like reading the config. The change `store-physical-backups-in-several-storages` extends the same response for physical.

Rejected:

- A field "the only copy is here" in each storage's summary. A backup stored only in B and C would drop out of the total when both are removed, and the field has no other consumers.
- A save with an "I agree to delete" flag and a 409 refusal without it. The number of backups to delete would have to be passed in `Problem`, and by the api-design rules `detail` is not for people.

### 11. API shape

Following the api-design skill rules (the breaking change is marked in the proposal):

- `BackupConfigInput.storages`: an array of `BackupConfigStorageInput` with `storageId`. An empty array means the list is empty.
- `BackupConfig.storages`: an array of `BackupConfigStorage` with `storageId` and a read-only `sync` (`storedBackupCount`, `pendingBackupCount`, `failingBackupCount`: the number of completed backups whose copy in this storage has the status `STORED`, `PENDING` or `FAILING` by the rule of decision 3), plus a read-only `completedBackupCount` on the config. For physical, `sync` is zero.
- `LogicalBackup.copies`: an array of `LogicalBackupCopy` with `storageId` and `status` from the new enum `LogicalBackupCopyStatus` (`PENDING`, `STORED`, `FAILING`), in the order of the current list, then the rest.
- `listBackupConfigs?storageId` finds configs whose list contains the storage.
- The new operation from decision 10, tagged `backups`, with no new error codes.
- `DatabaseTransfer` keeps its shape: `MOVE_WITH_DATABASE` transfers the whole list, and `SWITCH_TO_STORAGE` replaces it with one storage.

`storageId` in the config and the backup is removed without a shim: the compatibility policy in `docs/architecture.md`, "HTTP API", allows breaking the user API together with the frontend.

Rejected: keeping `storageId` as the primary storage next to the list. Two fields about the same thing diverge at the first reordering.

### 12. Reading a copy

`GetStoredBackup` returns a list of candidates: `STORED` copies in the order of the current list, then `STORED` copies outside the list. `OpenBackupFile` tries them in order and moves to the next one only if the storage does not open. An error mid-stream ends the restore or download with an error, as now: retrying from another copy would duplicate bytes in the target.

Rejected: choosing a copy by storage time or by the "nearest" storage. Databasus has no measure of proximity, and the user sets the list order themselves.

### 13. Deleting a backup and a database

`requestFileDeletions` (`logical/service.go:492-503`) collects the files of all copies of a backup. Retention (`logical/backup_retention_service.go:26-106`), manual deletion (`logical/service.go:176-213`) and database deletion (`logical/database_backups_removal_service.go:15-24`) delete the copy rows before the backup row in the same transaction. A running copy does not hold the backup back: after commit it is canceled through the registry, and the unconsumed receipt leaves the file to the deletion queue.

### 14. Transfer, database copy, `in_use`

- `MOVE_WITH_DATABASE` transfers each storage of the list through `storages.TransferStorage` (`transfer/service.go:124-138`). The `OnStorageTransferring` check (`config/event_handler_service.go:16-38`) looks for databases both in the selection table (`config/config_repository.go:332-343`) and in the logical backup copies in this storage in any status. A storage holding a copy of a database outside the target workspace gets 409 `in_use` both when the storage is transferred and when a database is transferred together with it: otherwise copies of another database would end up in another workspace.
- `SWITCH_TO_STORAGE` for logical is a change of the list to one storage by decision 9, without checking a copy flag: the old storages are not accessible in the new workspace.
- A database copy copies the selection rows (`config/logical_config.go:164-170`).
- Storage deletion gets `in_use` from the foreign keys of `backups_config_storages` and `backups_logical_copies` without new code: a foreign key error is already translated to `ErrStorageInUse` (`storages/internal/storage/deletion_service.go:22-77`).

### 15. Usage

A storage total sums `backup_size_mb` of the backups over the `STORED` copies in it. A database total sums over all `STORED` copies of its backups, that is, over the space actually used (`usage/usage_repository.go:25-52`). The read is a JOIN of tables within one module, without calling storages.

Rejected: counting each backup once in the database total. A user who pays for three buckets would see a third of the real volume.

### 16. Databasus restart and recovery

At startup, `startup_recovery_service` (`logical/startup_recovery_service.go:15-44`), besides failing running backups, returns all `COPYING` copies to `PENDING`: their receipt is unconsumed, and the partly written file already belongs to the deletion queue. Databasus recovery from a snapshot (`instancerecovery/state_repository.go:25-65`) moves `COPYING` to `PENDING` with the same SQL and deletes the primary copies of the backups it marks as failed. It already discards the deletion obligations from the snapshot (`storages/internal/instancerecovery/state_repository.go:25`), so partly written copies stay in the storage as the files the Databasus backups section talks about.

### 17. Interface

- **List selection.** `BackupStorageSelection` (`frontend/src/pages/databases/backup-config/ui/BackupStorageSelection.tsx:12-151`) becomes an ordered list with adding, removing and reordering, modeled on `InstanceBackupDestinationList` (`frontend/src/pages/instance-settings/ui/instance-backups/InstanceBackupDestinationList.tsx`). For physical, the list is limited to one storage and looks like today's selection.
- **No sync question.** Saving a list with an added storage asks nothing: the backend always plans `PENDING` copies of the existing `COMPLETED` backups in that storage.
- **Removal confirmation.** Before submitting, `EditBackupConfigSection` calls the removal impact and shows a confirmation with the number of backups to delete, or without it if the number is zero. Today's storage change warning (`:190-202`) stays for physical.
- **Sync summary.** `ShowLogicalBackupConfigComponent` (`:100-122`) shows the list of storages with the summary. `useBackupCleanup` (`useBackupCleanup.ts:13-32`) already rereads the config every 2 seconds while cleanup runs; the condition extends to `pendingBackupCount > 0`.
- **Circles.** A new component next to `LogicalBackupStatusLabel` (`logical-backups/ui/LogicalBackupStatusLabel.tsx:22-90`) in the table and in the cards. It takes the config's current storage list and the backup's `copies`. The tooltip names the storage and the state in words.
- **Refresh.** The list of logical backups is already reread every second through `usePolledPagedList` (`LogicalBackupsComponent.tsx:68-85`, `:25`), and `copies` arrive with it. Long polling would require holding the request open and waking it through pubsub to gain less than a second.
- **Everything else.** The database creation wizard requires at least one storage in the list (`CreateLogicalBackupConfigStep.tsx:26`); a new database has no backups to copy. The transfer dialog (`DatabaseTransferDialogComponent.tsx:38-47`, `:95-100`) checks each storage of the list. The database card (`DatabaseCardComponent.tsx:54-63`) shows the primary storage and the number of the others.

### 18. Documentation

`docs/architecture.md` gets a "Backup copies" subsection in "Stored files": copying after the write, copy publication through a receipt with a selection check, and why there is no fan-out and no disk. Two places in the same file that describe a single storage are corrected: in "Data", a file in a storage is described by a copy row rather than a backup row, and "Storage switches" says that removing a storage from the list deletes only its copies and the backups without another stored copy. The change affects the architecture: a second path for publishing a backup file appears.

`docs/glossary.md` gets two terms. "Backup copy": a backup file in one storage of its list, with its own status. "Primary storage": the first storage of the backup config's list, where the dump is written; the entry states plainly that it is not the PostgreSQL Primary node from the same table. The sync summary and the removal impact are fields and reads of the config API, not domain concepts, so they do not go into the glossary.

## Risks / Trade-offs

- [Until copying finishes, the backup exists in one storage] → The circles and the summary show the lag; the worker is woken right after the backup is published.
- [Egress from the primary storage for every copy] → Stated explicitly in the proposal; the source is the first stored copy in list order, and the user can put a storage that is cheap to read first.
- [A copy failure is visible only in the interface] → The red circle and the summary; a notification is out of scope and named in the proposal.
- [Replacing A with B in one save deletes backups stored only in A] → A confirmation with the exact number from the removal impact; Migration in the spec describes the safe order.
- [There are N times more copy rows than backups] → An index on `(backup_id)` and a partial index on `next_attempt_at WHERE status = 'PENDING'`; the number of storages per database is small.
- [Syncing thousands of old backups occupies a storage for a long time] → One copy per target storage; live backups take their own path and do not wait for copies.
- [Physical is limited to one storage, but the API shape is already a list] → An explicit 400 check and a test; change 3 will lift the limit.

## Migration Plan

One goose migration, in one transaction, following the "Migrations" rules in `docs/architecture.md`:

1. Create `backups_config_storages` and `backups_logical_copies` with constraints and indexes, one statement per table, constraint and index.
2. For each config with a non-empty `storage_id`, insert a selection row with `position = 0`.
3. For each `COMPLETED` logical backup, insert a `STORED` copy with its `storage_id`, `file_name` and the selection row's `config_storage_id` if the backup's storage matches the config's storage, otherwise with a random selection `id`. For an `IN_PROGRESS` backup, insert a `PENDING` primary copy: startup recovery will fail the backup and queue the file for deletion. `FAILED` and `CANCELED` backups have already handed their files to the queue, so no copies are created.
4. Drop `backups_logical.storage_id` and `backups_logical.file_name` with their constraints and index, and `backups_configs.storage_id`.

The down migration, like its neighbors (`backend/migrations/20261104120000_simplify_storage_cleanup.sql`), refuses and advises restoring the internal database backup with a matching binary. Rolling back a release means restoring a backup of Databasus itself made before the upgrade.

The upgrade test (`mise run backend:test-upgrade`) runs the migration on data from the previous release; the migration test in `backend/migrations` checks the transfer of configs and of backups in all three statuses.

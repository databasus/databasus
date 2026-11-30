# Proposal

## Why

After `store-logical-backups-in-several-storages`, a logical backup of a database can be kept in several storages. A PostgreSQL physical backup is still kept in one. If that storage is lost, every FULL, every INCR and the whole WAL archive are lost with it, and nothing remains to restore the database to a point in time. Physical backups protect the largest databases, yet they cannot follow the 3-2-1 rule today.

## What Changes

- A physical config accepts the same ordered storage list as a logical config. The first storage is the primary storage. As today, `pg_basebackup`, WAL segment uploads and history publication write into it. The other storages receive copies.
- Every physical backup artifact is copied to every other storage of the list after it is committed in the storage its attempt started writing to. When the attempt starts, that is the primary storage. The artifacts are a FULL or INCR together with its `.manifest`, a WAL segment and a timeline history file. The same encrypted bytes are copied, so a copy is decrypted with the key, salt and IV of its own catalog row.
- The transaction that publishes an artifact saves its primary copy and schedules a pending copy in every other storage of the list. An added storage always receives a plan of copies of all stored artifacts, as with logical backups. Existing artifacts cannot be skipped.
- The local WAL queue does not change. A segment leaves it right after it is committed, and an unavailable secondary storage delays neither the queue nor WAL reception.
- An artifact is available while it has at least one stored copy. The timeline line, the restore set, PITR coverage, retention and the Monitoring verdict follow this rule. The rule that history and WAL after the fork point must be in the storage of the FULL is removed.
- A restore reads each artifact from the first stored copy in list order and moves to the next stored copy if the storage does not open. An INCR reads its parent's `.manifest` the same way. One opener in the storages module serves this rule for logical and physical reading and copying.
- Adding, removing and reordering storages neither resets the history nor requires a new FULL while an available chain remains. Reordering does not cancel a running backup either. Only work whose storage leaves the list stops, along with an INCR whose parent a storage removal deletes. The WAL streamer restarts on the new primary storage and keeps the local queue. The exception is a physical history reset. When no available chain remains after the change, or when the list is assigned after it was cleared, every running backup and the streamer stop, and the local queue is deleted, because its WAL belongs to the old history.
- Removing a storage from the list deletes its copies. An artifact whose last stored copy was there leaves the catalog under the cascade rules. Before saving, the interface reads the removal impact estimate. It now counts FULL and INCR separately, includes the INCR that go with a lost parent, and names the WAL that will be lost. While a restore set of the database is downloading, the removal is rejected with 409 `in_use`. A timeline history lost this way is published again from the source database while the WAL stream runs.
- Rows of completed FULL and INCR backups and WAL range rows show one copy status dot per storage, as logical backups do. The Storage section shows the sync summary for physical configs too. The Monitoring tab shows, for each storage, the latest moment the database can be restored to from that storage alone.
- Retention, manual deletion and database deletion remove an artifact from the catalog together with all its copies.
- Every storage of the list must work, and if it does not, someone must know. This rule is the same for logical and physical backups. When 15 minutes have passed since the first failed write of a database into a storage without a successful write, the database's notifiers receive a notification under the existing `BACKUP_FAILED` trigger, repeated once a day. Writes are backup copies and, for physical, also WAL and timeline history uploads. The first successful write closes the incident and, if a notification about it was already sent, sends a recovery notification. A failure of the copy source does not count as a failure of the target storage. A failed dump, FULL or INCR still reports itself with a failed-backup notification, and its text now names the storage.
- Writing does not switch to another storage on its own when the primary storage is unavailable. The user puts another storage first or removes the unavailable one, and then the WAL queue goes to the new primary storage. Tests pin the failure behavior for both methods: the primary storage failed and was reordered or removed, a storage came back after a long failure, both storages failed, and the copy source failed in the middle of a transfer.
- **BREAKING (internal schema):** `backups_physical`, `backups_physical_wal_segments` and `backups_physical_wal_history_files` lose `storage_id` and `file_name`, and the backups also lose `manifest_file_name`. The location and object names move to three copy tables. The migration turns each committed row into a stored copy in its storage. `backups_configs.storage_generation` and `backups_physical.storage_generation` are replaced by a history generation, which grows only on a physical history reset. No compatibility layers remain.
- **BREAKING (behavior):** the rule that a storage change of a physical config deletes all physical backups and requires a new FULL is removed. Only the copies in the removed storages are deleted. A FULL request is written only when no available chain remains or when the storage list is assigned again after it was cleared.
- **BREAKING (API responses):** `completedBackupCount` and `sync` for each storage of a physical config are no longer zero. The removal impact estimate answers with real numbers for a physical config. `PhysicalBackupListRow` gains `copies`, `WalStreamStatistics` gains `storageRestorability`, and the removal impact estimate gains `fullBackupsToDeleteCount`, `incrementalBackupsToDeleteCount`, `lostWalSegmentCount` and `lostWalTimeRanges`. Saving the config and moving a physical database can now answer 409 `in_use` while a restore set is downloading. The request shape does not change. The 400 `invalid_request` response to a physical list longer than one storage is removed.

The change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.

## Dependencies

Both changes this one builds on are implemented and archived:

- `remove-backup-metadata-files`. A FULL or INCR consists of an archive and its `.manifest`, and a WAL segment or a history is one file. Nothing else needs copying.
- `store-logical-backups-in-several-storages`. It provides:
  - the ordered list `backups_config_storages`, the `storages` field in the config API and the shared list validation, including 400 for a repeated storage;
  - the selection identity `config_storage_id`: a copy is published only while a list row with this `id` exists;
  - the publication fence, which already compares the artifact's storage with the primary storage;
  - the logical copy worker, which this change repeats for physical backup artifacts;
  - the removal impact estimate `GET /backup-configs/{databaseId}/storage-removal-impacts`, the sync summary, the list picker component, the copy dots and the removal confirmation, all of them currently logical only;
  - the glossary terms "Primary storage" and "Backup copy".

## Out of scope

- A separate retention for each storage. All storages of the list keep the same set of artifacts.
- Writing to several storages at once (fan-out), including WAL from the local queue.
- Verifying a copy's checksum after it is written.
- S3 Object Lock and other immutable copies.
- Choosing a storage for a restore by hand.
- Automatically switching writes to another storage when the primary storage is unavailable.
- A new notification trigger for storage failures. Failures go under `BACKUP_FAILED`.
- The copy error text in the API. The API shows only the status, and the error goes to the log without credentials, as with logical copies.
- Copying the local WAL queue and restoring from it.
- Changes to file formats, encryption or object naming, except a new object name for each copy attempt.
- A per-storage copy speed limit.

## Capabilities

### New Capabilities

- `physical-backup-copies`: copies of physical backup artifacts in the storages of the list. It describes what is copied and when, the availability rule, the read order, the order and limits of the copy worker, the primary storage change, storage removal and the impact estimate, republishing a lost history, the dots, the sync summary and per-storage restorability, and also access and secrets. Copy statuses and the removal and publication rules shared with logical copies are not repeated but referenced from `backup-copies`.

- `storage-write-incidents`: the storage write incident of a database for logical and physical backups: what counts as a failure, the threshold, the incident and recovery notifications, the incident lifecycle and secrets.

### Modified Capabilities

- `backup-copies`: a logical config keeps working when a storage fails, and scenarios pin this: reordering and removing an unavailable primary storage, a storage coming back, both storages failing and the copy source failing in the middle of a transfer.
- `backup-storage-assignment`: a change of a physical config's list no longer deletes all physical backups. It deletes the copies in the removed storages and the artifacts left without a stored copy. A physical config accepts more than one storage. A physical restore reads copies under the `physical-backup-copies` rule. The removal confirmation for a physical config follows `backup-copies`. A completed backup is not published if its storage left the list or the history was reset.
- `postgresql-physical-backup-failover`: the timeline line no longer requires history and WAL after the fork point to be in the storage of the FULL. Patroni and CloudNativePG history is published to the primary storage of the list, and `physical-backup-copies` copies it to the others.
- `physical-backups/wal-retention`: the conditions that stop a line and the retention scenarios no longer refer to the storage of the FULL.
- `physical-backups/wal-archiving`: history publication answers to the list row of its storage and to the history generation, rather than to a single selected storage and its generation.
- `physical-backups/wal-stream-monitoring`: archived WAL above timeline 1 extends recovery as soon as its history has a stored copy. The statistics and the Monitoring tab gain per-storage restorability.
- `physical-backups/operations`: list rows carry copy statuses. The total counts every stored copy. The restore set is built from stored copies. A FULL request due to a storage change is written only when no available chain remains. Cleanup after Patroni no longer refers to the storage of the FULL.
- `physical-backup-wal-ranges`: a WAL range row shows the copy status of the range in each storage.
- `backup-usage`: every stored copy of a FULL, INCR and WAL segment counts in its own storage and in its own database.
- `backup-configs`: moving a database and the `in_use` check also count physical copies. A move that changes the storage is rejected while a restore set is downloading.
- `storages`: deleting and moving a storage count copies of physical backup artifacts in any status.
- `workspace-deletion`: deleting a workspace counts copies of physical backup artifacts in any status.
- `frontend-database-screens`: the Storage section marks the primary storage and shows the sync summary for physical configs too.

## Impact

- **Backend:**
  - `backups/internal/physical`: catalog, backuping, walstreaming, timelines, chains, retention, restorestream and streamhealth, plus a new `copying` package for the copy worker;
  - `backups/internal/configsave` and `backups/internal/config`: the fence, the history generation, the storage list change, the removal impact estimate, the sync summary and the move check;
  - `backups/internal/instancerecovery`;
  - `backups/internal/usage`;
  - `backups/internal/httpapi`;
  - a new package `backups/internal/storagewriteincidents` and the job `backups_storage_write_incidents`, called by the copy workers of both methods and by WAL and history uploads;
  - the texts of failed logical and physical backup notifications name the storage;
  - the storages module: a shared opener `OpenFirstStoredFile`, which also replaces two loops that move to the next copy in logical restore and copying.
- **Test helpers:** the physical fixtures of `internal/app/apptest` and the helpers of `apptest/physicaltest` that read `storage_id`.
- **Migrations:** the table `backups_storage_write_incidents`, three copy tables, moving the location and object names into them, the history generation, and dropping the old columns, foreign keys and indexes.
- **API:** `backend/api/openapi.yaml`:
  - `PhysicalBackupListRow.copies`, `PhysicalBackupCopy` and `PhysicalBackupCopyStatus`;
  - `WalStreamStatistics.storageRestorability` and `WalStreamStorageRestorability`;
  - new fields of the removal impact estimate;
  - the descriptions of `BackupConfigStorageInput`, `BackupStorageSync`, `completedBackupCount`, the config save and the `BACKUP_FAILED` trigger.
- **Frontend:**
  - `pages/databases/backup-config`: the list picker and the removal confirmation for physical configs;
  - `pages/databases/settings`: the sync summary;
  - `pages/databases/physical-backups`: the copy dots;
  - `pages/databases/wal-monitoring`: per-storage restorability;
  - the copy dot code moves from `pages/databases/logical-backups` to the page root, `pages/databases/model` and `pages/databases/ui`;
  - the hint next to the `BACKUP_FAILED` trigger in the notification fields of the logical and physical config says that it also covers storage write failures;
  - the dictionaries of all locales.
- **Documentation:**
  - `docs/architecture.md`: "Stored files" with the subsection "Backup copies", "Data", "Storage switches", "Physical backups", "Reject publication into replaced storage" and "Timeline history"; "Backup copies" describes the storage write incident and the absence of automatic switching;
  - `docs/glossary.md`: the new terms "Physical backup artifact" and "History generation", "Primary storage" and "Backup copy" extended to physical backup artifacts, "Pending backup request" rewritten in terms of the physical history reset, and the new term "Storage write incident".

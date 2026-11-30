# Proposal

## Why

Today a database's logical backup is kept in exactly one storage. If that storage is lost (the NAS dies, the bucket is deleted, the provider account is blocked), every backup of the database is lost too, and the 3-2-1 rule cannot be followed. Users need to keep each backup in several storages and to see which of them already hold a copy.

The change builds on `remove-backup-metadata-files`. After it, a logical backup is a single file, and its salt and IV are kept only in the internal database. So a backup copy is exactly one file that can be moved byte for byte.

## What Changes

- The backup config holds an ordered list of storages instead of one. The first storage of the list is the primary storage: the dump is streamed to it, as today. The others receive copies.
- A backup counts as successful once the dump is written to the primary storage. After that, a copy is queued for every other storage of the list.
- A background process copies the finished file from an already stored copy to the target storage, as a stream and without the Databasus disk. The same bytes are copied, so the encryption does not change. A failed attempt is retried with a growing pause, without limit.
- Each copy has its own status: stored, waiting or copying, or failing to copy. When the list holds more than one storage, a backup row shows a dot for each storage of the list: green, pulsing blue or red.
- The Storage section of the database settings shows, for each storage, how many backups are already copied, how many are waiting and how many have failed.
- A storage added to the list always receives copies of every completed backup. There is no "do not copy old backups" option.
- A storage removed from the list loses its copies: their files are queued for deletion. A backup for which that was the only stored copy is deleted entirely. Before saving, the interface warns how many backups exist only in that storage. If the primary storage is removed, the next storage becomes primary.
- Retention and manual deletion remove a backup from all storages at once.
- Restore, download and restore verification read the first stored copy in list order. If its storage cannot be opened, the next copy is used.
- A storage cannot be deleted while it is in the list of any database or holds any copy. Storage transfer and workspace deletion account for the whole list and for copies in any status.
- Transferring a database to another workspace either moves every storage of the list or replaces the list with one storage of the target workspace. A copy of the database gets the same list.
- A storage's usage counts the copies stored in it. A database's usage counts every stored copy, which is the space actually taken.
- The physical config uses the same list model but accepts at most one storage. This is the groundwork for the change `store-physical-backups-in-several-storages`.
- **BREAKING** In the API, `BackupConfig.storageId` and `BackupConfigInput.storageId` are replaced with the list `storages`. An input item carries `storageId`; a response item carries `storageId` and the sync summary. The `storageId` field is removed without a shim.
- **BREAKING** `LogicalBackup.storageId` is replaced with the array `copies`, holding the `storageId` and status of each copy. The old field is removed.
- **BREAKING** Schema: the columns `storage_id` and `file_name` move from `backups_logical` to a new copies table, and `storage_id` moves from `backups_configs` to a table of config storages. The migration moves the data: each existing backup becomes one copy in its storage, and each config becomes a list of one storage.

The change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.

## Capabilities

### New Capabilities

- `backup-copies`: copies of a logical backup in several storages, their statuses, copying after the write, sync when a storage is added, deletion of copies when a storage is removed from the list, the choice of the copy to read and the sync summary.

### Modified Capabilities

- `backup-storage-assignment`: a backup is read from a copy rather than from the one storage it was written to; changing the storage of a logical config becomes a change of the list; the cleanup warning and notification describe the deletion of copies; the rule that a config does not change storages extends to the list; physical accepts at most one storage.
- `backup-configs`: listing configs by storage finds the configs whose list contains it; a database copy copies the list; a database transfer works with the list, and a storage holding a backup copy of another database is not transferred with the database.
- `logical-backups`: starting a backup requires a non-empty list; a backup list item carries its copies; retention, manual deletion and database deletion delete all copies.
- `storages`: a storage in the list of any database or holding any copy cannot be deleted or transferred to another workspace.
- `backup-usage`: totals are counted over stored copies.
- `workspace-deletion`: copies in the workspace's storages block its deletion, just as backups do.
- `frontend-database-screens`: the Storage section shows the list of storages with the sync summary; the database creation wizard and the config editor select a list.

## Out of scope

- Physical backups. Their copies are a separate change, `store-physical-backups-in-several-storages`. Here physical only accepts a list of one storage.
- Separate retention for each storage. All storages hold one set of backups.
- A notification about a copy failure. Without it, only the red dot and the summary in the settings report the problem.
- Checking a copy's checksum after the write.
- Switching the dump write to another storage when the primary storage is unavailable.
- Choosing a copy by hand for a restore or download.
- Immutable copies through S3 Object Lock.
- Limiting the number of storages in the list beyond what the model sets.

## Impact

- Backend, module `backups`: the config and its save (`internal/config`, `internal/configsave`), logical backups (`internal/logical`), the read and write pipeline, restore, download and verification through the module facade, database transfer (`internal/transfer`), usage, normalization after Databasus recovery (`internal/instancerecovery`), and a new background copy job.
- Backend, module `storages`: the checks for deleting and transferring a storage go through the new references, with `ON DELETE RESTRICT` foreign keys.
- Goose migrations: new tables for config storages and logical backup copies, data migration, removal of the old columns.
- The `backend/api/openapi.yaml` contract, the generated server, the test client and `frontend/src/shared/api/schema.gen.ts`.
- Frontend: choosing the storage list in the config editor and the database creation wizard, the warning when a storage is removed from the list, the sync summary in the Storage section, the dots in the logical backup list, the database transfer dialog, the database cards and the dictionaries of all languages.
- Documentation: `docs/architecture.md` (backup copies and their publication, edits to "Data" and "Storage switches"), `docs/glossary.md` (the terms "Backup copy" and "Primary storage").

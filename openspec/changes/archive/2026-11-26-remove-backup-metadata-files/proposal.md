# Proposal

## Why

Next to every backup file, Databasus puts a plain JSON `<file>.metadata` into storage. This applies to a logical backup, a physical FULL and INCR, a WAL segment and a timeline history file. The sidecar was added so a backup could be decrypted without Databasus. Databasus now backs up its own internal database and recovers from that backup, so a separate metadata file is no longer needed. Everything it holds is already in the internal database. The salt and nonce are also in the 64-byte header of every encrypted file.

Meanwhile the sidecar costs money and complicates the code. Every backup and every 16 MB WAL segment adds an extra storage write, an extra row in the deletion queue and an extra step at which a backup can fail. The next change, `store-logical-backups-in-several-storages`, copies backups between storages, and without the sidecar a copy is one file instead of a pair.

## What Changes

- Databasus stops writing `.metadata` for logical backups, physical FULL and INCR, WAL segments and timeline history files. A failed sidecar write can no longer fail a backup, a WAL upload or a history publication.
- Backup deletion, retention, database deletion, storage change and cleanup of a failed attempt no longer request the deletion of `<file>.metadata`. The remaining-file counts in the cleanup notification count only real backup files.
- **BREAKING** The restore of timeline history files no longer reads the sidecar. It detects encryption from the first bytes of the file and takes the salt and nonce from the file's own header. The encryption key is still derived from the ID of the history row. Files published before the upgrade restore the same way.
- The creation time of a history row comes from the module's clock rather than from a sidecar field.
- The WAL upload loses its "write metadata" step. The periodic archiving log line no longer reports its timing.
- Code, tests and test helpers that exist only for sidecars are deleted. Tests and specs describe the set of files a backup stores and do not mention the removed sidecar. The name `.metadata` remains in one test only, which pins that deleting a backup leaves a sidecar written by an earlier release in place.

The `.manifest` of physical FULL and INCR stays: it is real data for `pg_combinebackup`. The `.parts` of files split into parts in S3 stays too: it is an internal detail of the S3 provider.

## Capabilities

### New Capabilities

- `backup-file-layout`: which files a backup leaves in storage and where a restore finds the decryption parameters the catalog does not hold.

### Modified Capabilities

- `logical-backups`: retention, backup deletion and database deletion request the deletion of the backup file only.
- `storage-file-cleanup`: a failed backup attempt and a cascading catalog removal no longer list sidecars. The requirement about cleaning up failed attempts is replaced by the same requirement under a new name, "Every failed backup attempt discards its files", where the manifest failure scenario is named "Manifest creation fails".
- `backup-usage`: metadata files, which no longer exist, leave the list of what usage excludes.
- `physical-backups/wal-archiving`: the overlapping storage write check no longer relies on metadata files, and WAL upload steps and history publication do without them. The connection reuse requirement is replaced by the same requirement under a new name, so its scenario is not named after metadata files.
- `postgresql-rls-backup-access`: after a backup fails because of RLS, only the absence of the backup file is checked.

## Out of scope

- The `.manifest` of physical backups and the `.parts` of the S3 provider.
- The salt and IV columns in the catalog of logical backups, physical backups and WAL segments. They duplicate the file header, but restore reads them, and dropping them is a separate simplification.
- Restoring physical backups manually without Databasus. The encryption key of a WAL segment is the ID of its catalog row, which its file name does not contain. Physical backups are restored through Databasus, including after Databasus itself is restored from its backup.
- Deleting sidecars written before the upgrade. They stay in users' storages for good.
- Moving `systemIdentifier` and the PostgreSQL version from the FULL/INCR sidecar into the catalog: no code reads them.
- The website page "How to recover without Databasus" and its translations. The page is already marked as outdated and points to how Databasus backs itself up. Its script still looks for `.metadata`, so it does not fit backups made after the upgrade.

## Impact

- Backend: the packages `backend/internal/modules/backups/internal/logical`, `.../physical/backuping`, `.../physical/walstreaming`, `.../physical/timelines`, `.../physical/restorestream`, `.../physical/catalog` and `.../physical/chains`. The test helpers `backend/internal/app/apptest` and `.../physicaltest`, the tests of `backend/internal/modules/backups`, `.../physicalapitests` and `.../e2e/postgresql`, the database deletion test in `backend/internal/modules/databases`, the delivery tests of Databasus's own backup in `backend/internal/modules/instancebackups` through the `HoldNextUpload` helper, and the tests of `backend/internal/modules/storages` that use `.metadata` as an example file name.
- API: in `backend/api/openapi.yaml`, the descriptions of `deleteLogicalBackup` and of usage no longer mention a metadata file. The generated clients are regenerated; fields and response codes do not change.
- Users: sidecars written before the upgrade stay in their storages. When such a backup is deleted manually, by retention or with its database, Databasus deletes only the backup file, and its `.metadata` stays in storage for good. This is intended.
- The change answers to the root `AGENTS.md` and `backend/AGENTS.md`. It changes no frontend code apart from the regenerated `frontend/src/shared/api/schema.gen.ts`.

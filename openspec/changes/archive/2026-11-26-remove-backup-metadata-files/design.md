# Design

## Context

The Why section of proposal.md says why the sidecars go. This document covers only what shapes the way.

Before the change, four places write `.metadata`. Below, `B/` stands for `backend/internal/modules/backups/internal/`.

| Backup file | Where the sidecar is written | What a failed write breaks |
|---|---|---|
| logical backup | `B/logical/backup_run_service.go:171-195`, called in `publishBackup` at lines 132-138 | the backup fails |
| physical FULL / INCR | `B/physical/backuping/metadata.go:24-80`, called in `B/physical/backuping/execute_backup.go:95-101` | the backup fails with `BackupErrorStorageUploadFailed` |
| WAL segment | `B/physical/walstreaming/wal_upload.go:407-437`, the step at lines 253-263 | the attempt is discarded and the segment waits for the next one |
| timeline history | `B/physical/timelines/history_upload.go:93-140` | the history is not published |

Only the restore of a history file reads the sidecar: `B/physical/restorestream/writer.go:249-292` calls `readHistoryMetadata` from `B/physical/restorestream/artifact.go:177-199`. The reason is that the history row in the catalog has no encryption fields (`B/physical/catalog/wal_history.go:11-29`), so restore takes the mode, salt and IV from the sidecar. For FULL, INCR, manifest and WAL everything needed is in the catalog row (`B/physical/catalog/backup.go:42-50`, `B/physical/catalog/wal_segment.go:30-32`).

Every encrypted file starts with a 64-byte header: the signature `PGRSUS01`, the salt, the nonce and reserved bytes (`backend/internal/lib/crypto/stream_format.go:15-31`). `crypto.ReadStreamHeader` already reads this header from a self-contained file (`backend/internal/lib/crypto/stream_header_reader.go:12-27`). Before the change, only the reading of Databasus's own backup archive uses it.

Every file deletion path names the sidecar explicitly:
- logical: `getStoredFiles` in `B/logical/logical_backup.go:87-94`;
- physical: `artifactReferences` in `B/physical/catalog/database_deletion_repository.go:63-79`, the cascade in `B/physical/chains/service.go:426-430, 521-524, 576-579, 591-596`, and the removal of unneeded history on a storage change in `B/physical/chains/storage_switch_service.go:114-119`;
- discarded WAL and history attempts: `wal_upload.go:453-470` and `history_upload.go:96-111`.

Each sidecar is a separate row in `storages_pending_file_deletions`, so it counts in the cleanup notification.

## Goals / Non-Goals

**Goals:**
- No backup path writes, reads or deletes `.metadata` by name.
- History files of any age restore without a sidecar.

**Non-Goals:**
- Dropping the salt and IV columns from the catalog. They duplicate the header, but the restore of FULL, INCR, manifest and WAL reads exactly them, and checking them against the header protects against a substituted file (`backend/internal/lib/crypto/decrypting_reader.go:82-104`).
- Changing the encrypted stream format or the file names.
- Deleting sidecars written before the upgrade from storage (decision 2).

## Decisions

### 1. Restore detects history encryption from the signature at the start of the file

Restore reads the first 8 bytes of a history file through a buffered reader without consuming them. If they match the signature `PGRSUS01`, restore reads the header with `crypto.ReadStreamHeader` and decrypts the file with the key from the master key and the ID of the history row. The row ID is already the history encryption key (`B/physical/timelines/history_upload.go:80-86`), and it is also part of the file name. Without the signature, the file is read as a plain zstd stream. A plain history file can be shorter than 64 bytes, so the check looks only at the 8 signature bytes and does not need a full header. The `crypto` package provides the check as the predicate `IsEncryptedStreamStart(prefix []byte) bool`. Restore passes it the bytes from `bufio.Reader.Peek` and takes how many bytes to peek from the constant `crypto.EncryptedStreamStartLen`. The function and the constant live in `crypto`, because the stream format is described there and must not be repeated anywhere else.

Files published before and after the upgrade go through this one path.

Rejected alternatives:
- **Encryption columns on the history row, and a startup job that fills them from the sidecars of old files.** The upgrade would depend on the availability of every storage. While a storage is unavailable, its history would not restore. The job's code would live as long as old rows stay in the catalog.
- **Columns for new rows and the signature check for old ones.** Two read paths for one artifact, and the old path has no end of life: history rows are deleted only with their chain.
- **Keeping the sidecar for history only.** The feature would stay half removed: writing, deletion, tests and the cleanup queue for one file type.

Substituting a file does not get easier than before. An attacker with write access to the storage could already replace both the history file and its sidecar with its `encryption` field. Now replacing the file alone is enough. In both cases they can delete or corrupt any backup in that storage anyway. An encrypted file with another salt or another key still fails AES-GCM authentication, and the restore fails. A separate requirement in the `backup-file-layout` spec pins this.

### 2. Sidecars written before the upgrade stay in storage

Databasus does not delete `.metadata` files written before the upgrade: there is neither a migration nor a cleanup job. When a backup made before the upgrade is deleted manually, by retention or with its database, Databasus requests the deletion of its data file only. Its sidecar stays in storage for good.

Rejected alternatives:
- **A migration that queues the old sidecars for file deletion.** For long-running databases this means hundreds of thousands of rows from WAL segments alone. Until the queue drains, deleting a storage would require giving up its cleanup, and deleting a workspace would answer `cleanup_pending`. All of that for small JSON files.
- **Keep requesting the deletion of `<file>.metadata` on every backup deletion.** This is code for the old shape that lives as long as the catalog has rows from before the upgrade. The root `AGENTS.md` forbids such fallbacks, and WAL segments would keep it alive for a long time.

### 3. Every deletion and discard path names only data files

The logical backup's `getStoredFiles` becomes `getStoredFile` and returns one reference. `artifactReferences` of the physical catalog returns the archive and the manifest. The chains cascade, the removal of unneeded history on a storage change (`removeUnneededRecoveryArtifacts`), the discard of a WAL attempt and the discard of a history attempt stop adding `.metadata`.

The constants `metadataSuffix` in `B/logical/logical_backup.go:36-37` and `B/physical/chains/service.go:14-16` and `MetadataSuffix` in `B/physical/catalog/sidecar.go:4` are deleted together with the types `BackupMetadata`, `WalSegmentMetadata` and `WalHistoryMetadata`. Only `ManifestSuffix` remains. `sidecar.go` then holds one manifest suffix and is renamed to `manifest_suffix.go`, as the file naming rule of the root `AGENTS.md` requires.

Files that hold only the sidecar are deleted whole: `B/physical/catalog/backup_metadata.go`, `B/physical/catalog/wal_segment_metadata.go`, `B/physical/catalog/wal_history_metadata.go` and `B/physical/backuping/metadata.go`. `pgVersionFromTag` and `errBackupFileNameMissing` go with the last one. Code that computed values only for the sidecar gets simpler too. `buildHistoryArtifactReader` in `B/physical/timelines/history_upload.go:245-276` returned the salt and IV only for the history sidecar, so after the change it returns just a reader. Comments that describe writing the sidecar, such as the one on `publishBackup` in `B/logical/backup_run_service.go:109`, are rewritten for the new behavior.

### 4. The "write metadata" step leaves the WAL upload statistics

`SidecarWrite` is deleted from `B/physical/walstreaming/wal_upload_stats.go:29,39,58`, and the `sidecar_write_timing` field leaves the log in `B/physical/walstreaming/lag_monitor.go:311`. The requirement "The periodic archiving log reports upload timing" lists three steps instead of four.

Rejected alternative: keep a zero step in the log for a stable format. People read the log, and a zero line would only confuse someone looking for the slow step.

### 5. The creation time of a history row comes from the module's clock

Before the change, `CreatedAt` of a history row is copied from `sidecar.CreatedAt` (`B/physical/timelines/history_upload.go:153`), and the sidecar filled it from `spec.Clock.Now()` (line 129). The row takes the same value directly from `spec.Clock.Now()`. The behavior does not change.

### 6. Tests that exist only for the sidecar are deleted, the others stop mentioning it

- `FailMetadataUploads` (`backend/internal/app/apptest/storage_metadata_failure.go`) and the "metadata" variant of `TestPhysicalTimelineHistory` are deleted. A "catalog" variant replaces it: a trigger refuses the history row insert after the file is written, and the test checks that cleanup removes the files of the failed attempts and that the published file has a new name.
- The checks of the history sidecar's content in `backend/internal/app/apptest/physicaltest/published_history.go:59-72` are deleted. The helper checks the catalog row and the content of the published file. It does not require exactly one history file in storage, because in failover scenarios the files of losing attempts may still await cleanup. The tests in `physicalapitests/walstreaming` check the exact set of history files.
- The `.metadata` filter in `HoldNextUpload` (`backend/internal/app/apptest/storage_upload_hold.go:45-46`) is deleted.
- `holdBackupMetadata` in `physicalapitests/backuping/metadata_write_barrier_test.go` is deleted. The shared barrier `holdBackupSidecar` with its suffix parameter then holds only the manifest, so it and its file are named after the manifest.
- The tests built on `holdBackupMetadata` move to `.manifest` barriers. Unlike the sidecar write, the `.manifest` write runs on the run's context and is cancelled by shutdown. So the shutdown failure test holds the `.manifest` write, and shutdown interrupts it by itself, without cancelling the query separately. The test "keeps the backup when shutdown reaches it before publication" holds the confirmation of the `.manifest` write in the publishing transaction: by then all files of the backup are written. The stale publication test holds the `.manifest` write.
- The restore fixtures stop publishing fake history sidecars. The restore history test checks an encrypted and a plain file without a sidecar.
- The expected numbers of files in the deletion queue in the cleanup and storage change tests drop: one logical backup now gives one file instead of two. This also covers the database deletion test in `backend/internal/modules/databases/deletion_test.go`, which built its file list as `fileName + ".metadata"`.
- The helper `assertArtifacts` in `physicalapitests/backuping/backup_artifacts_test.go` checks that a completed FULL or INCR leaves exactly the archive and its `.manifest` in storage.
- The tests read the exact set of files in local storage with the `apptest` helper `ListLocalStorageFiles`, and the helper `EncryptStoredFile` writes encrypted history files for the restore tests with the master key of the test application.
- The overlapping provider write test (`backend/internal/modules/storages/internal/providers/provider_concurrency_test.go`) stops writing a second 1 KiB file.
- The tests of the `storages` module that use `backup-1.metadata` as an example second file (`backend/internal/modules/storages/internal/files/store_test.go` and `backend/internal/modules/storages/internal/providers/s3/provider_test.go`) use `backup-1.manifest` instead. The checked behavior does not change: a file sharing a name prefix stays a separate file.

The tests do not check that `.metadata` is absent. They compare the exact set of files a backup left in storage and in the deletion queue, and an extra file of any name breaks that check. This way the removed sidecar does not linger in the tests forever. The name `.metadata` remains in one subtest of `TestDeleteLogicalBackup` only: it puts `<file>.metadata` next to the backup file in a local storage, deletes the backup, runs the file deletion and checks that the backup file is gone while `.metadata` remains. This pins decision 2.

The new tests pin three things: a backup leaves exactly its data files in storage, deleting a backup leaves the sidecar of an earlier release in place, and restore reads history of any age.

### 7. The storage connection reuse requirement gets a new name

The scenario of the requirement "Consecutive writes reuse storage connections" in `physical-backups/wal-archiving` is named "Metadata files follow a successful write". A MODIFIED block must keep every scenario name, so the delta spec removes that requirement and adds the same rule as "Storage connections are reused across consecutive writes" with the scenario "Small files follow a successful write". The behavior and the test do not change; the test only stops calling the small files metadata files.

`storage-file-cleanup` does the same: the requirement "Every failed backup path discards its files" with the scenario "Sidecar creation fails" is replaced by "Every failed backup attempt discards its files" with the scenario "Manifest creation fails". The exception for lost-server recovery is not repeated there but referenced through `databasus-recovery`, which describes it.

## Constraints of the module rules

- `backend/AGENTS.md`: files are written and deleted only through `storages`, and a file is kept only when a transaction confirmed its write. The change adds no new write or deletion paths.
- Root `AGENTS.md`: no code for the old shape (decision 2), files named after their content (decision 3), no "how it was" comments.

## Risks / Trade-offs

- [Sidecars written before the upgrade stay in users' storages for good, including after their backups are deleted.] → They are small JSON files, one per backup, WAL segment and history file. Usage does not count them. The user decided to keep them.
- [Manual WAL restore without Databasus becomes impossible: the key of a WAL segment is the ID of its row, which its file name does not contain.] → The website never offered a manual restore of physical backups. Physical backups restore through Databasus, including after Databasus itself is restored.
- [Rollback to the previous release: the change adds no migration, so the previous release starts on the upgraded database without refusing. It restores history only through the sidecar, and history files published by the new release have none.] → The previous release works until a restore reaches such a history, and then the restore fails. Nothing guards against this at startup. Do not roll back after the upgrade. If a rollback is needed, restore the internal database from Databasus's own backup made before the upgrade: it has no history rows without a sidecar.

## Migration Plan

1. There is no migration. After the upgrade the server works without sidecars right away, and sidecars written earlier stay in storage untouched.
2. History restore does not read the sidecar, so files published before and after the upgrade go through one path.
3. The upgrade test checks that a logical backup made by the previous release restores after the upgrade. A history file of the previous release has the same format as a new one, so the history restore test without a sidecar covers reading old files.

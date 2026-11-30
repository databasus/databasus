# Tasks

Commands run from `backend/` unless they start with `mise run` or `pnpm --dir`.

## 1. Schema and data migration

- [x] 1.1 Add a goose migration per design decision 17:
  - three copy tables with the columns, constraints and indexes of decision 2;
  - `committed_at` in `backups_physical_wal_segments`;
  - copies of the existing rows and `PENDING` copies in the config's storage;
  - dropping `storage_id`, `file_name` and `manifest_file_name` from the three catalog tables, together with `fk_backups_physical_storage`, `fk_backups_physical_wal_segments_storage`, `fk_backups_physical_wal_history_files_storage` and the indexes `idx_backups_physical*_storage_id`;
  - renaming `storage_generation` to `history_generation` in `backups_configs` and `backups_physical`;
  - an empty table `backups_storage_write_incidents` from decision 20, with the primary key `config_storage_id` and a foreign key to `backups_config_storages(id) ON DELETE CASCADE`;
  - a down migration that refuses.

  Add `TestPhysicalBackupCopiesMigration` to `backend/migrations`. It covers backups in `COMPLETED`, `IN_PROGRESS`, `ERROR` and `CANCELED`, a committed WAL segment, a WAL claim without a file, a history file, a WAL segment stored outside the config's storage, and a config without a storage. Limit the older migration tests that write or check the dropped columns to the schema before this migration: `foreign_key_indexes_migration_test.go`, `merge_physical_backups_migration_test.go`, `storage_references_migration_test.go`, `wal_source_identity_migration_test.go` and `databases_migration_test.go`. Check: `go test -count=1 ./migrations`.

  The migration is `20261130090000_store_physical_backups_in_several_storages.sql`. There is no separate index on the artifact reference: the uniqueness of `(artifact, storage_id)` covers it.
- [x] 1.2 Extend the upgrade test with a physical database of the previous release that has a FULL, WAL and a history file. After the upgrade, every artifact has one `STORED` copy, and the restore set downloads. Check: `mise run backend:test-upgrade`.

  The upgrade test's source cluster does not switch over, so the previous release publishes no history by itself. The test writes a history row without a fork point into the previous release's catalog through `psql` in the container, in the storage of its WAL (`e2e/upgrade/physical_backup_copies_test.go`). The timeline line does not cross it, and the restore set does not change.

## 2. API contract

- [x] 2.1 Change `backend/api/openapi.yaml`:
  - decision 14: `PhysicalBackupListRow.copies`, `PhysicalBackupCopy` and the enum `PhysicalBackupCopyStatus`;
  - decision 15: `WalStreamStatistics.storageRestorability` and `WalStreamStorageRestorability` with `storageId`, `latestRestorableAt` and `secondsBehindLatestRestorable`;
  - decision 11: the required fields `fullBackupsToDeleteCount`, `incrementalBackupsToDeleteCount`, `lostWalSegmentCount` and `lostWalTimeRanges` of the removal impact estimate;
  - decision 10: 409 `in_use` for the config save and the database move while a restore set is downloading, in their descriptions;
  - new descriptions of `BackupConfigStorageInput` (remove "A physical config takes at most one."), `BackupStorageSync`, `completedBackupCount`, the removal impact estimate and the config save;
  - decision 20: the description of the `BACKUP_FAILED` value of `NotificationTrigger` and `LogicalNotificationTrigger` says that it also covers storage write failure and recovery notifications.

  Run `mise run generate-api`. Check: `mise run backend:check-generated`. Task 3.1 checks that the code compiles against the new contract.

  Until tasks 6.3, 8.1 and 8.2, the backend returns the new fields empty: `copies` and `storageRestorability` are empty arrays, the four removal impact fields are zeros and `lostWalTimeRanges` is empty. "in the selected storage" was removed from the description of `WalStreamStatistics.latestRestorableAt` per decision 3. Frontend fixtures and mocks gained the new required fields.

## 3. Catalog, publication and fence

- [x] 3.1 Move the catalog models and repositories in `physical/catalog` to copies per design decision 2:
  - rows without a location or object names;
  - a copy repository for each kind of artifact;
  - `committed_at` instead of `file_name IS NOT NULL` in the claim, gap, line and orphan queries, including `FindOrphanCandidates`, `DeleteAbandonedClaims` and `FindLatestCommittedBefore`; `FindAllFullByDatabaseOutsideStorage` goes away, and until task 3.4 a storage change finds a FULL without a copy in the target storage through `FindAllFullByDatabaseWithoutCopyInStorage`;
  - file references are built from copies in `backupFileReferences` and in the deletion repositories.

  Move the test helpers that write or read `storage_id`: `internal/app/apptest/physical_full_backup.go`, `physical_incremental_backup.go`, `physical_wal_segment.go`, `physical_wal_history.go`, `apptest_test.go` and `apptest/physicaltest/published_history.go`. Check: `go build ./...`, `go test -count=1 ./internal/modules/backups/internal/physical/...` and `go test -count=1 ./internal/app/apptest -run 'TestNew|TestPhysicalBackupLoops|TestPhysicalStartupWork'`.
- [x] 3.2 Create copies on publication per design decision 4:
  - a FULL or INCR attempt creates its own `PENDING` copy in the primary storage with the object names, instead of `UpdateAttemptFileName`;
  - completion saves it and schedules `PENDING` copies for the other list rows;
  - a failure or cancellation deletes the primary copy and queues its files for deletion;
  - a WAL commit sets `committed_at` and creates copies;
  - a history insert creates copies;
  - every publication wakes the copy worker after commit.

  Add `TestPhysicalArtifactCopyPlanning` to `physicalapitests/catalog`. With the list A, B, a FULL, an INCR, a WAL segment and a history each have a `STORED` copy in A and a `PENDING` copy in B. A failed FULL has no copies, and its files are queued for deletion. Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run 'PhysicalArtifactCopyPlanning'` and `go test -count=1 ./internal/modules/backups/physicalapitests/backuping -run 'PhysicalBackupArtifacts|StaleStoragePublication|PhysicalBackupShutdown|CancelRunningPhysicalBackup|PhysicalBackupStorageFailure'`.

  Deviations. The object names of an attempt are written into its copy (`UpdateAttemptFileNames`), not at the start: the ZSTD → GZIP → NONE codec fallback picks a new name for each attempt. `PENDING` copies are scheduled by `PlanInListedStorages` of each copy repository with one `INSERT ... SELECT` over `backups_config_storages` under the fence locks: a copy is created in every storage of the list where the artifact has no copy yet. The wake signal is `catalog.CopyDeliveryWake` in `catalog.Copies.DeliveryWake`. Publication calls `Wake()` after commit, and task 5.1 passes `GetSignal()` to the `WakeSignal` of its job. The test needs a list of two storages, so the one-storage limit was lifted here rather than in task 6.1.
- [x] 3.3 Fence by list row and history generation per design decisions 7 and 8:
  - `StoragePublication` names `config_storage_id`, and `CheckStoragePublication` compares the list row and `history_generation`;
  - a logical save no longer increments the generation;
  - the backup row, the WAL streamer and the history upload remember both values, and an attempt is published under the list row it started with;
  - a WAL commit rejected by the fence keeps the local file and releases the claim (`walstreaming/wal_upload.go`);
  - on a primary storage change, the manager restarts the streamer without deleting the queue, and deletes the queue only when the history generation changes (`walstreaming/manager.go`);
  - an INCR continues only a chain whose FULL started under the current generation;
  - INCR completion checks that its parent still exists, and if it does not, ends with a cancellation without publication (`catalog/backup_lifecycle_service.go`).

  Add `TestPhysicalWalPrimaryStorageChange` to `physicalapitests/walstreaming`. Four segments in flight while A, B becomes B, A are each committed exactly once and without a gap. The local queue survives the change. Segments after the change are committed in B and copied to A.

  Add `TestPhysicalHistoryPublicationAcrossStorages` to `physicalapitests/walstreaming`:
  - a history upload into A while A, B becomes B, A is published in A, and the record has a `STORED` copy in A and a `PENDING` copy in B;
  - a FULL on timeline 2 with A as primary reuses a history stored only in B, and no second history record for timeline 2 appears;
  - a history upload in flight while a removal resets the history does not publish the record, its artifact is queued for cleanup, and an old attempt that found an existing record does not reuse it.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/walstreaming -run 'ArchivePhysicalWal|WalStoragePublication|HistoryStoragePublication|HistoryReuseStorageGeneration|TimelineHistoryConcurrency|PhysicalWalStorage|PrimaryStorageChange|HistoryPublicationAcrossStorages'` and `go test -count=1 ./internal/modules/backups/physicalapitests/backuping -run 'StaleStoragePublication|TransferPhysicalBackupStorage|PhysicalStorageSwitch'`.

  Deviations. Until the copy worker (5.1) is ready, the test checks that the segment's copy in A after the change is scheduled, not stored; task 5.2 may extend it. INCR completion without a parent ends with a cancellation with `CANCELED_BY_USER` and a message, `Complete` returns `catalog.ErrIncrementalParentDeleted`, and the backuper sends no notification. While the `RESTRICT` foreign key on `parent_backup_id` prevents deleting the parent of a running INCR, the check is defensive; task 6.2 provides its scenario. `GetStreamerCancellation` now also deletes the queue: only a history reset calls it. The seed helpers `InsertPhysicalFullBackup` and `InsertPhysicalIncrementalBackup` give the row the config's current generation, otherwise an INCR does not continue the seeded chain. Two tests already broken by task 3.2 were fixed along the way: the SQL with `@now::timestamptz` in `scheduler_race_test.go`, and reading the storage of the failed FULL in `TestPhysicalBackupRequestPass` (the copy of a failed FULL is deleted, so the trigger remembers the storage).
- [x] 3.4 Primary storage change per design decision 9. Reading the INCR parent's `.manifest` through the shared opener moves to task 4.2, where that opener appears. Add `TestPhysicalPrimaryStorageChange` to `physicalapitests/backuping`:
  - a FULL being written to A while A, B becomes B, A completes in A, and its copy in B is scheduled;
  - the next INCR continues the chain and is committed in B;
  - adding B to the end during an INCR cancels nothing and requires no FULL.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/backuping -run 'PrimaryStorageChange|ReassignPhysicalStorage|SwitchedPhysicalStorage|IncrementalRetry'`.

  A save that only reorders the same storages starts no cleanup and does not increment the generation (`physicalSave.IsReorder` in `configsave/physical_save_service.go`). Adding a storage to the start of the list still goes through the old storage change path until task 6.2, so case 4.2 "C is added to the start" requires 6.2 first.

## 4. Availability and reading

- [x] 4.1 Remove the filters by the storage of the FULL from the timeline line, its walk, the restore set and history publication. Files: `chains/timeline_line.go`, `chains/timeline_line_walk.go`, `chains/restore_set_service.go`, `chains/storage_switch_service.go` and `timelines/history_upload.go`. The filter code was already removed in task 3.1, because catalog rows no longer have `storage_id`; the restore set gained stored copies there too, and the stream reads the first of them. What remains are the task's tests and the change to `removeUnneededRecoveryArtifacts` per decision 3. Add `TestPhysicalHistoryInSecondaryStorage` to `physicalapitests/catalog` and `TestPhysicalRestoreAcrossStorages` to `physicalapitests/restoring`:
  - history and WAL after the fork point only in a secondary storage give a reachable target;
  - a FULL in A and WAL in B give a restore set from both;
  - a history lost together with its only storage, when the source database no longer serves it, gives `409` `target_time_unreachable`.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run 'TimelineLine|PromotedTimeline|HistoryFork|Chains|HistoryInSecondaryStorage'` and `go test -count=1 ./internal/modules/backups/physicalapitests/restoring -run 'RestoreAcrossPromotion|RestoreAcrossStorages|RestoreTimelineTime|RestoreHistory|SelectPhysicalRestoreArtifacts'`.

  The five named files have no storage filters anymore. `removeUnneededRecoveryArtifacts` deletes only WAL that `walOwnership.isUnreferenced` considers unowned, so WAL of a timeline with a pending history stays. The case "keeps a promoted timeline's wal while its history is pending when a full survives" in `TestChangePhysicalBackupStorage` pins this; it fails on the old code. The case "a history lost together with its only storage gives `409`" moved to task 6.2: removing a storage from the list does not yet delete its copies, so that state cannot be reached honestly. The `restoring` fixtures now publish WAL and history into their storage, and `openRestoreStream` also returns a connection drop before the response headers.
- [x] 4.2 Add the shared opener `OpenFirstStoredFile` to the storages module per design decision 12: a function next to `StoredFileReference` in `storages/internal/files` and its entry in the module's `module.go`. Replace `openStoredFile` in `backups/internal/pipeline` and `openCopySource` in `logical/backup_copy_delivery_service.go` with it, and use it in the physical restore writer (`physical/restorestream/writer.go`) and for the INCR parent's `.manifest` (`backuping/run_backup.go`, `backuping/parent_manifest.go`). Add `TestOpenFirstStoredFile` to `storages/internal/files`: the first reference that opens wins; a missing file or an unavailable storage leads to the next one; if none opens, the error names every reference. Add `TestPhysicalRestoreFromSecondaryCopy` to `physicalapitests/restoring`:
  - with the primary storage unavailable, the restore set is built from the secondary;
  - if no copy of a segment opens, the stream ends with an error, and the log names the segment;
  - with an empty list, a restore reads the copies of the stored history;
  - a copy outside the list is read after the copies in the list.

  Add to `TestPhysicalPrimaryStorageChange` from task 3.4:
  - after A, B changes to B, A, the next INCR reads its parent's `.manifest` from B;
  - when C is added to the start and its copies are still `PENDING`, the next INCR reads its parent's `.manifest` from A and is committed in C.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/backuping -run 'PrimaryStorageChange'`, `go test -count=1 ./internal/modules/storages/internal/files -run TestOpenFirstStoredFile`, `go test -count=1 ./internal/modules/backups/internal/pipeline`, `go test -count=1 ./internal/modules/backups -run 'TestLogicalBackupCopy'` and `go test -count=1 ./internal/modules/backups/physicalapitests/restoring -run 'Download|RestoreIntegrity|SecondaryCopy'`.

  The opener lives in `storages/internal/files/first_stored_file.go` and takes `StorageReaders`; `module.go` exports `OpenFirstStoredFile`, `StorageReaders` and `ErrNoStoredFileReference`. The restore writer opens each file, that is the archive, the manifest, a WAL segment and a history, with its own move to the next copy, and caches storages for the duration of the stream (`restorestream/cached_storage_readers.go`). `catalog.GetArchiveFiles`, `catalog.GetManifestFiles` and `catalog.GetStoredFilesOfCopies` build the references. `ParentManifestRef.Files` lists the manifests of the parent's copies in list order. As a result, a parent whose storage did not open in any copy now ends the INCR as `CHAIN_BROKEN` with `PARENT_MANIFEST_MISSING`, like a missing file, rather than as `ERROR`. The reordering case would also pass with the old reading of the first copy, so "reads the parent manifest from the second storage when the primary copy does not open" was added as well. Until the 5.1 worker exists, the tests save the copy in the second storage themselves: they copy the local storage's files and insert the copy row (`apptest.InsertPhysicalBackupCopy`, `InsertPhysicalWalSegmentCopy`, `InsertPhysicalWalHistoryFileCopy`). The case "C is added to the start and its copies are still `PENDING`" moved to task 6.2: adding a storage to the start still goes through the old storage change path and deletes the chain.
- [x] 4.3 Retention, manual deletion, database deletion and the cascade delete all copies and queue the files of each, and running copies of deleted artifacts are cancelled after commit (`chains/service.go`, `retention/cleaner.go`, `catalog/database_deletion_repository.go`). Add `TestPhysicalWalRetentionAcrossStorages` to `physicalapitests/catalog`:
  - retention deletes a chain stored in A and B and queues the files of both copies;
  - WAL of timeline 2 stays when its history is only in a secondary storage;
  - WAL of timeline 2 stays as waiting for history when the only copy of its history left with a removed storage.

  Extend `TestDeleteDatabaseWithPhysicalBackups` with artifacts in two storages. Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run 'Cascade|CleanPhysicalBackups|WalRetentionAcrossStorages|DeletePhysicalBackup'` and `go test -count=1 ./internal/modules/backups -run TestDeleteDatabaseWithPhysicalBackups`.

  Deleting an artifact with all its copies and queuing their files were already done in task 3.1. For cancellation, `catalog.CopyAttempts` was added in `Copies.Attempts`: a registry of running attempts by copy ID. After commit, `chains` cancels the attempts of deleted copies in the `COPYING` status, including on database deletion, for which `DeleteDatabaseRows` returns their IDs. Until the 5.1 worker exists, there is nothing to check the cancellation with; the task 5.2 case "an artifact deleted during copying leaves no files" will cover it. The case "WAL of timeline 2 stays as waiting for history when the only copy of its history left with a removed storage" moved to task 6.2 for the same reason as in 4.1.

## 5. Physical backup artifact copy worker

- [x] 5.1 Add the package `backups/internal/physical/copying` and the job `backups_physical_copy_delivery` per design decision 6:
  - the claim, the fence by `attempt_count` and a new object name for each attempt;
  - the source order through the shared opener from task 4.2, a bounded stream and the publication transaction with its lock order;
  - the order, limits, backoff, the probe of a failing storage and the wake after success;
  - cancellation by copy ID;
  - recovery from `COPYING` to `PENDING` at startup;
  - writing the error to `last_error` and to the log without credentials or signed URLs.

  Register it in `backups/internal/module`. Check: `go build ./...` and the tests from 5.2.

  Task 4.2 left ready parts for the worker. The source is opened by `storages.OpenFirstStoredFile` over `catalog.GetArchiveFiles`, `catalog.GetManifestFiles` or `catalog.GetStoredFilesOfCopies` of the stored copies from `FindStored*`, which already come in list order and then those outside it. The worker registers the attempt in `Copies.Attempts` (`Register` and `Unregister` by copy ID), and the deletions from task 4.3 cancel it.

  Deviations. The publication transaction takes its locks through the new `config.LockBackupConfigForPublication`, and the logical path `LockAndGetLogicalBackupConfig` now calls it too. A source read error (`ErrSourceRead`) differs from a write error into the target storage (`ErrTargetWrite`); only the second marks the storage as failing. The place for task 11.1 is `recordTargetWriteFailure` and `recordTargetWriteSuccess` in `copying/attempt_service.go`: the first is called only on `ErrTargetWrite`, the second after the write and before publication, and the `isPublished` branch in `runAttempt` marks a successful publication. The files with the service methods are named `attempt_service.go` and `publication_service.go` under the lint rule on file roles. The job is not part of the live physical loops of `apptest` (`WithPhysicalBackupLoops`): the tests run its passes themselves. The process limits (4 and 12) are not tested; only the limits of one storage are.
- [x] 5.2 Add API tests to `physicalapitests/catalog`:
  - `TestPhysicalBackupCopies`:
    - a FULL and its `.manifest` are copied to B with the same bytes;
    - an encrypted FULL in B starts with the encrypted stream header and is byte-for-byte equal to A;
    - copies of WAL of one timeline in B start in the order of reception;
    - with A unavailable, storage C catches up from B;
    - after a failed attempt the copy is `FAILING`, stays `FAILING` during the retry and becomes `STORED` when B comes back;
    - a restart during copying returns the copy to `PENDING`, and later it is stored;
    - a WAL segment committed in A right before a stop, with no copy started, has a `PENDING` copy in B after the restart, which later becomes `STORED`.
  - `TestPhysicalBackupCopyPublication`:
    - a storage removed during copying does not get a `STORED` copy, and its file is queued for deletion;
    - a storage removed and added again gets a new copy, and the old one is not published;
    - a storage removed and moved to another workspace gets no new copies;
    - an artifact deleted during copying leaves no files;
    - clearing the list during copying returns the copy to `PENDING` without `FAILING`.
  - `TestPhysicalBackupCopyErrors`: an authorization error with an access key and a signed URL in its text gives only `FAILING` in the list, and the log names the refusal without the key or the URL.
  - `TestPhysicalBackupCopyLimits`:
    - at most one FULL or INCR copy and three WAL or history copies run into one target storage at a time;
    - two databases that added B, each with a FULL and many WAL segments, together stay within the same limits of B;
    - in B, pending history and FULL or INCR copies are taken before pending WAL copies;
    - while the last attempt into a storage failed, one attempt at a time goes into it;
    - a success makes the pending copies into it ready to run at once.

  Add `TestPhysicalWalSecondaryStorage` to `physicalapitests/walstreaming`:
  - a secondary storage unavailable for a long time delays neither the WAL queue, nor WAL reception, nor backups into A;
  - with the primary A unavailable and B available, the local queue grows and backpressure works as with A alone, and B does not receive a copy of a segment that A did not commit.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run 'PhysicalBackupCopies|PhysicalBackupCopyPublication|PhysicalBackupCopyErrors|PhysicalBackupCopyLimits'` and `go test -count=1 ./internal/modules/backups/physicalapitests/walstreaming -run 'Backpressure|SecondaryStorage'`.

  Deviations. The `copies` field appears in the API in task 8.1, so the tests read the copy status from SQL: `STORED`, `FAILING` if `last_failed_at` is set, otherwise `PENDING`. The case "a storage removed and added again gets a new copy, and the old one is not published" moved to task 6.2: until then an added storage gets no copy plan, and the list row is not carried over. Until 6.2, a copy in a removed storage stays `PENDING` with the old list row, and the claim does not take it, because it joins with `backups_config_storages`; the test checks that there are no new attempts and that the file is deleted. The S3 client itself keeps only `Access Denied.` of the provider's text, so `TestPhysicalBackupCopyErrors` checks the whole chain rather than `RedactError` alone. The tests are split into the files `backup_copies_test.go`, `backup_copy_publication_test.go`, `backup_copy_errors_test.go` and `backup_copy_limits_test.go` with the shared fixture `copy_delivery_fixture_test.go`. `TestPhysicalWalPrimaryStorageChange` now waits until the segment's copy after the change becomes `STORED` in A.
- [x] 5.3 Instance recovery per design decision 17 (`instancerecovery/state_repository.go`). Extend `TestRecoveredInstallation` with a physical copy in `COPYING`, a backup that recovery marks as failed, and a WAL claim. Check: `go test -count=1 ./internal/modules/instancebackups -run TestRecoveredInstallation` and `go test -count=1 ./internal/modules/instancebackups/e2e -run TestRecoveryCycle`.

  Recovery deletes the copies of `IN_PROGRESS` backups before marking them `ERROR`, and returns `COPYING` to `PENDING` in all three copy tables. The new case of `TestRecoveredInstallation` brings the copy to `STORED` after recovery. The write incident row is left to task 11.4.

## 6. Storage list change

- [x] 6.1 Lift the one-storage limit in `config/physical_config.go` and delete the test case "refuses a list of two storages" in `physical_config_test.go` (already done in task 3.2). An added storage gets a plan of `PENDING` copies of all stored artifacts (design decision 10). Add `TestSavePhysicalBackupConfigStorages` to `backend/internal/modules/backups`:
  - the list A, B is accepted, and A is the primary;
  - a repeated storage gets 400 `invalid_request`;
  - an added storage gets a `PENDING` copy of every stored FULL, INCR, WAL segment and history;
  - C, added to a database with two chains, first has a `PENDING` copy of every artifact of both chains, and later each of them becomes `STORED`;
  - saving the same list again creates no new copies;
  - a storage added during a running FULL gets its copy when the FULL completes.

  Check: `go test -count=1 ./internal/modules/backups -run 'TestSavePhysicalBackupConfig|PhysicalBackupConfig'`.

  The case "a storage added during a running FULL" lives in `TestSavePhysicalBackupConfigStorages` of the `physicalapitests/backuping` package, because `backend/internal/modules/backups` has no live backup helpers.
- [x] 6.2 Replace `requestPhysicalStorageChangeCleanup` and `RemoveBackupsForStorageChange` with a list comparison and the removal plan from design decision 10:
  - `configsave/storage_change_cleanup_service.go`, `configsave/physical_save_service.go`, `configsave/storage_switch_service.go`, `physical/config_reaction_service.go` and `chains/storage_switch_service.go`;
  - cancellation and collecting unfinished files move to the removal path;
  - the cascade works without a WAL budget;
  - 409 `in_use` while a restore set stream of the database runs, through an in-memory stream registry in `physical/restorestream` and a stream start transaction that locks the config row `FOR KEY SHARE` (`physical/restore_stream_service.go`);
  - an added storage first moves its existing copies of the database to the new list row, and then gets `PENDING` copies only of the artifacts that have no copy there;
  - WAL and history with a stored copy stay, and the plan stops a running INCR whose parent it deletes;
  - the history generation grows only when no chain can continue or on an assignment after clearing, whether or not backups are enabled, and a FULL request is written when they are enabled.

  Add `TestRemovePhysicalBackupStorage` to `physicalapitests/catalog`:
  - removing a synchronized B changes nothing except the copies in B: the running backup and the WAL streamer keep working, and the files of the copies in B are queued for deletion;
  - removing A turns ten WAL segments that were only in A into a gap;
  - removing A when INCR 2 is only in A deletes INCR 2 and 3, and the next INCR continues from INCR 1 in B;
  - removing a synchronized primary A lets the next INCR continue the chain in B;
  - replacing A with B when the only chain is in A gives a FULL in B;
  - a save without reading the removal impact estimate deletes an INCR that was only in A;
  - a removal during a restore set download gets 409 `in_use`;
  - a stream start at the same time as a removal gives either 409 to the save or a restore set without the deleted artifacts;
  - an issued token without a stream does not block the removal;
  - A, then an empty list, then A again keeps the backups and requires a FULL;
  - A, B, then an empty list during copying into B, then A, B again: the copies move to the new list rows, and the copy in B becomes `STORED`;
  - A, B, then an empty list, then B deletes the copies in A and requires a FULL;
  - with A, B, F1 only in A, F2 stored in B and pending in A, and a FULL being written to A, replacing the list with B deletes F1, the WAL and history that are only in A, and the running FULL, while F2, its boundary segment, the WAL after it and its history stay;
  - removing B, which holds the only copy of the parent of an INCR being written to A, cancels that INCR, and it never appears completed;
  - removing B, which holds the only chain, while a FULL is being written to A, cancels that FULL, and the next backup is a FULL in A;
  - the same removal with backups disabled makes the first backup after enabling a FULL.

  The removal plan cancels the attempts of deleted copies through `Copies.Attempts.CancelAfterCommit` with `catalog.GetCopyingIDs`.

  Add "a list change without a remaining chain", "a list change that keeps a chain" and "an assignment after clearing" to `TestPhysicalBackupRequestPass` in `physicalapitests/backuping`. Check: `go test -count=1 ./internal/modules/backups -run 'TestMovePhysicalBackupConfigToAnotherStorage|TestTransferDatabase|TestCurrentStorageCleanup|TestSaveBackupConfigRacingDatabaseTransfer'`, `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run 'ChangePhysicalBackupStorage|ReassignUnfinishedPhysicalFiles|ReassignedPhysicalStorage|RemovePhysicalBackupStorage|StorageChange'` and `go test -count=1 ./internal/modules/backups/physicalapitests/backuping -run 'PhysicalBackupRequestPass|StorageReassignment'`.

  Deviations during implementation:
  - a running INCR whose parent the plan deletes is deleted together with its subtree rather than left as a cancelled row: the `RESTRICT` foreign keys `parent_backup_id` and `root_full_backup_id` and the CHECK on the INCR parent prevent deleting the parent first. Its completion publishes nothing, and it is never seen completed;
  - a running FULL that writes into a removed storage is also deleted by the plan. A running FULL in a remaining storage is cancelled by the reaction to the history reset and is seen as `CANCELED`;
  - the live cases of `TestRemovePhysicalBackupStorage` (chain continuation, cancellation of running INCR and FULL, disabled backups) live in `physicalapitests/backuping`, and the cases with a restore set stream and `409 in_use` live in `physicalapitests/restoring`, which has the stream helpers. The seeded cases stay in `physicalapitests/catalog`. The check "the WAL streamer keeps working" on removing a synchronized B is covered only by the reaction not touching the streamer: the catalog has no live streamer;
  - the WAL queue is reset through the cancellation registry on a generation change; `GetStreamerCancellation` is replaced with `RestartStreamer`, which restarts the streamer and keeps the queue when the primary storage leaves;
  - the first case of `TestChangePhysicalBackupStorage` ("removes unneeded WAL and history when a running full is removed and a target full survives") was replaced with the F1/F2 case: WAL with a stored copy stays. `TestEnableSwitchedPhysicalStorage` was deleted: the chain in the target storage now continues. `TestReassignPhysicalStorage` and `TestReassignPhysicalWalStorage` expect stored backups when the same storage is assigned again. With backups disabled, a stored chain of the previous generation waits for the next schedule, which starts it again with a FULL. In `TestPhysicalBackupCopyPublication`, a copy attempt into a removed storage is now cancelled, so only the started archive remains in the deletion queue.
- [x] 6.3 The removal impact estimate for physical configs per design decision 11, using the same removal plan (`config/storage_removal_impact_service.go` and the physical side in `chains`). Add `TestPhysicalStorageRemovalImpact` to `backend/internal/modules/backups`:
  - 0 FULL, 2 INCR, 240 WAL segments and one WAL range an hour long when the sync is not finished;
  - INCR 2, which is only in A, gives INCR 2 and 3 in the count;
  - a lost segment from yesterday plus the last hour give two ranges;
  - a synchronized storage gives zeros and no ranges;
  - a logical config gets zeros and an empty list in the new fields;
  - a user outside the workspace gets 404 `not_found`.

  Check: `go test -count=1 ./internal/modules/backups -run 'TestPhysicalStorageRemovalImpact|TestStorageRemovalImpact'`.

  Deviations. The estimate service moved from `config/storage_removal_impact_service.go` to `configsave/storage_removal_impact_service.go`: the `config` package cannot import `physical`. The physical side is `StorageRemovalPlan.GetImpact` in `chains/storage_removal_impact.go` and `physical/storage_removal_impact_service.go`. Like the logical query, the estimate runs the plan over the named storages and counts only completed FULL and INCR backups. The cases "a lost FULL takes the whole chain with it" and "of 11 ranges, the 10 newest are returned" were added.
- [x] 6.4 Republish a lost history in the WAL stream manager per design decision 13. Add `TestPhysicalHistoryRepublication` to `physicalapitests/walstreaming`:
  - after removing A, which held the only copy of the timeline 2 history, the history is published again in B within one reconcile pass, and a target on timeline 2 is reachable;
  - when the source database no longer serves that timeline, the history stays missing, and its WAL stays as waiting for history;
  - the fence rejected an upload of the timeline 2 history into A after A was removed from the list A, B, and the history is published in B within one reconcile pass.
  The manager does not run republication inside the reconcile pass. `startHistoryRepublication` starts it in the background under the streamer's context, at most one run per database at a time, and `historyRepublicationTimeout` ends a run after 30 seconds. An unresponsive source therefore cannot delay the reconcile pass or the heartbeats of the other databases' streamers.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/walstreaming -run 'HistoryRepublication'`.

  Each pass asks `startHistoryRepublication` to run `Streamer.RepublishMissingHistory` for the current streamer, which does nothing while a run is in progress; `WalHistoryRepository.ListTimelinesMissingHistory` finds timelines without history from committed WAL and completed backups. A failure is logged at Debug level so that the warning does not repeat every 15 seconds. Deviations in the tests:
  - in the first case, A leaves the list as a secondary storage: a restarted streamer receives the history of its timeline again by itself through `pg_receivewal`, so removing the primary A would not test republication. The history copy in B is set to `PENDING` through SQL so that the history stays only in A;
  - in the fence case, a second application instance saves the list, otherwise the save reaction stops the streamer before the fence check. The history in B is published by a new streamer from the kept queue or by republication;
  - "the source database does not serve the timeline" is a seeded timeline 2 segment while the live source is on timeline 1.

  `TestPhysicalRestoreAcrossStorages` and `TestPhysicalWalRetentionAcrossStorages` run without a live streamer, so their state (no history, because the source does not serve it) stays reachable, and they were not changed.
- [x] 6.5 Count physical copies in `listDatabaseIDsUsingStorage` (`config/config_repository.go`) per design decision 16. Add cases:
  - a storage move and a database move with storages are rejected because of a physical copy of another database with a cleared list, in `storages/transfer_test.go` and `TestTransferDatabase`;
  - a storage deletion is rejected because of a pending WAL copy, in `storages/deletion_test.go`;
  - in `workspaces/deletion_test.go`, a workspace deletion gets 409 `in_use` in two cases. In the first, its storage holds a pending copy of a WAL segment of a physical database of another workspace, and a member of that workspace still sees this storage's dot on the WAL range. In the second, its storage holds a stored copy of a completed FULL of a physical database of another workspace, and a member of that workspace still sees this storage's `STORED` dot on that FULL;
  - a database move with a storage change deletes all physical backup artifacts and starts a FULL in the target storage;
  - a database move with a storage change during a restore set download gets 409 `in_use` and changes neither the database, nor the config, nor the catalog.

  Check: `go test -count=1 ./internal/modules/storages -run 'TestDeleteStorage|TestTransferStorage'`, `go test -count=1 ./internal/modules/workspaces -run TestDeleteWorkspace` and `go test -count=1 ./internal/modules/backups -run TestTransferDatabase`.

  Deviations. Copy dots appear in the API in task 8.1, so the `TestDeleteWorkspace` cases check through SQL that the copy remained. `apptest.SaveBackupConfigWithStorages` and `App.InsertPendingPhysicalWalSegmentCopy` were added. The case with a restore set stream lives in `TestTransferDatabase` of the `backups` package with its own helper `holdRestoreStream`.

## 7. Usage and sync summary

- [x] 7.1 Usage sums the stored copies into the storage and database totals (`usage/usage_repository.go`), and `PhysicalBackupPage.totalUsageMb` follows the same rule. Add to `TestPhysicalBackupUsage`:
  - a 200 MB FULL and a 16 MB WAL segment in A and B give 432 MB for the database and 216 MB each for A and B, and a `PENDING` copy in C does not count;
  - the list total with a FULL in A and B is 400 MB;
  - after B is removed from the list, while its files wait for deletion, the database total drops from 432 to 216 MB, the A total stays 216 MB, and the B total becomes zero.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run Usage` and `go test -count=1 ./internal/modules/backups -run 'TestGetStorageBackupUsage|TestStorageBackupUsageRacingTransfer|TestLogicalBackupUsage'`.

  The physical and WAL parts of `usage_repository.go` no longer read the catalog rows by their own `storage_id` and `file_name`. They join `backups_physical_copies` and `backups_physical_wal_segment_copies`, count only copies with status `STORED` and take committed segments by `committed_at`. That is what makes each copy count once per storage and the database total 432 MB. `PhysicalBackupPage.totalUsageMb` takes the same `GetDatabaseUsage`.
- [x] 7.2 The sync summary and `completedBackupCount` count completed FULL and INCR backups for a physical config (`config/storage_sync_service.go`, `config/config_storage_repository.go`). Add a physical case to `TestBackupConfigStorageSync`: with 10 completed FULL and INCR backups, of which 4 are stored in B and 1 is failing, the summary for B is 4 stored, 5 pending and 1 failing of 10. A user outside the workspace gets 404 `not_found` and no copy counters. Check: `go test -count=1 ./internal/modules/backups -run 'TestBackupConfigStorageSync'`.

  `listStorageSyncs` and `listCompletedBackupCounts` combine logical and physical rows through `UNION ALL`, and `addStorageSyncs` fills in the summary for configs of both methods. The 404 case is a separate subtest.

## 8. List statuses and the Monitoring tab

- [x] 8.1 Fill `copies` in the physical list (`physical/backup_list_service.go`) and collapse the statuses of WAL ranges in the grouping query (`physical/catalog/catalog_repository.go`) per design decision 14. Add `TestPhysicalBackupCopyStatuses` to `physicalapitests/catalog`:
  - a FULL in A and B and `PENDING` in C;
  - a range with 40 `PENDING` copies in B;
  - a range with one `FAILING` copy;
  - a range with one `FAILING` and 39 `PENDING` copies in B shows `FAILING`;
  - 240 continuous segments with a `FAILING` copy of segment 120 in B stay one range row of 240 segments;
  - a running FULL, a failed FULL and a cancelled INCR have no copies in the response;
  - a FULL `STORED` in A, `FAILING` in B and `STORED` in C outside the list A, B gives copies A, B, C in that order;
  - C, added after the 100th segment of a range, is first `PENDING`, then `STORED`;
  - a user outside the workspace gets 404.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run 'GetPhysicalBackups|WalRanges|PhysicalFilteredPaging|PhysicalViewerReads|PhysicalBackupWorkspacePrivacy|PhysicalBackupCopyStatuses'`.

  The list query limits the page inside SQL and gathers copies into a JSON column only for the rows of that page: a FULL or INCR row gets all its copies, and a WAL range gets the per-segment rollup for each storage of the list. Only `COMPLETED` rows carry copies, so `CHAIN_BROKEN` rows have none either. The list filters moved to named parameters. The statuses that tasks 5.2 and 6.5 expected to see in the list are now read from the API (`getListedCopyStatus` in `physicalapitests/catalog`, `listPhysicalCopies` in `workspaces/deletion_test.go`). The wait inside `deliverCopyUntil` still reads SQL, because it also looks at `COPYING`. Deviation: the `TestDeleteWorkspace` case with a pending WAL copy checks the copy through SQL. A WAL range shows only the storages of the current list (decision 14), and a storage of another workspace cannot get into that list, so the API has no dot for it.
- [x] 8.2 Per-storage restorability per design decision 15: a copy scope for the reachability calculation in `chains/restore_set_service.go` and `chains/restore_coverage_service.go`, used by `physical/wal_stream_statistics_service.go`. Add `TestPhysicalStorageRestorability` to `physicalapitests/streamstatistics`:
  - B is 1200 seconds behind the overall moment in `secondsBehindLatestRestorable`;
  - a segment without a `STORED` copy in B ends the B range, while the overall moment moves further;
  - C without a stored FULL gives `null`;
  - a segment `STORED` only in B does not break the overall range;
  - a segment without a `STORED` copy in either A or B ends the overall range;
  - the timeline 2 history, `STORED` only in B, extends the overall coverage onto timeline 2;
  - a user outside the workspace gets 404.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/streamstatistics -run 'RestoreCoverage|Statistics|StorageRestorability'`.

  The scope is `catalog.CopyScope` (`AnyStoredCopy` or `StoredCopyIn`). Candidate chains are loaded once per statistics request, and for each scope only the FULL backups with a stored copy in it remain, along with the INCR backups up to the first completed one without such a copy; the timeline line is built again from the history in the scope. `FindByTimelineLine` filters the segments in the scope, but it always returns an uncommitted segment: otherwise a live claim would look like a gap and give `WAL_CHAIN_BROKEN`. The values are computed for each storage of the list, including a list of one storage; the lag is whole seconds, never below zero. The helper that checks the statistics response rows was renamed to `assertOnlyCodesTimesPositionsAndIDsAreStrings` and accepts `...Id` fields.

## 9. Frontend

- [x] 9.1 The list picker and the removal confirmation for physical configs per design decisions 11 and 18:
  - `canListSeveral` in `PhysicalBackupConfigFields.tsx`;
  - the logical confirmation scenario in `EditBackupConfigSection.tsx` with FULL and INCR counters and WAL ranges;
  - `confirmPhysicalStorageSwitchAndSave` deleted;
  - strings in all dictionaries of `shared/i18n/locales`.

  Add cases to `EditPhysicalBackupConfigSection.test.tsx`:
  - removing A, when the estimate reports 2 INCR and one WAL range, shows a confirmation that says the sync is not finished and names the 2 backups and that range;
  - removing a synchronized B shows a confirmation without losses;
  - cancelling the confirmation does not send the config and keeps the entered list;
  - after a confirmed removal of B, the cleanup of B's files is visible next to Storage.

  Check: `pnpm --dir frontend test src/pages/databases/backup-config src/entities/backup-configs`.

  Deviations: the case "after a confirmed removal of B, the cleanup of B's files is visible next to Storage" lives in `DatabaseConfigComponent.test.tsx`, because the settings page shows the cleanup next to Storage, not the editor itself. Along with `confirmPhysicalStorageSwitchAndSave`, `backupConfigApi.hasBackupHistory`, the key `backups.storageSwitch.confirm` and the tests of the previous physical storage switch warning went away; `backups.storageSwitch.warning` stays with the move dialog. `getStorageRemovalImpact` now returns the whole loss report.
- [x] 9.2 Move the copy dots to the page root per design decision 18: `getLogicalBackupCopyMarks` and `LogicalBackupCopyStatus` go to `pages/databases/model` as `getBackupCopyMarks` and `BackupCopyStatus`, and `LogicalBackupCopyMarks` goes to `pages/databases/ui` as `BackupCopyMarks`. Make them accept `{storageId, status}` elements; move their dictionary keys and show them on the rows of completed FULL and INCR backups and on WAL range rows in `pages/databases/physical-backups`, in the table and in the mobile cards. Add `pages/databases/model/getBackupCopyMarks.test.ts`: dots follow list order, a copy outside the list is not shown, and a list of one storage gives no dots. Add cases to the physical backups component test: a FULL with three statuses shows three dots in list order, and each dot's tooltip names its storage and state; a running FULL and a list of one storage have no dots. Check: `pnpm --dir frontend test src/pages/databases/model src/pages/databases/ui src/pages/databases/physical-backups src/pages/databases/logical-backups`.
- [x] 9.3 Show the primary storage mark and the sync summary in the Storage section of the physical settings. Add cases to `DatabaseConfigComponent.test.tsx`: with the physical list A, B and 7 of 10 backups stored in B, A shows only its name and the primary mark, and B shows "Copied 7 of 10"; with 4 stored and 1 failing, B shows "Copied 4 of 10" and one failing copy. Check: `pnpm --dir frontend test src/pages/databases/settings`. The physical config view shows the list with the same `BackupStorageSyncList` as the logical one, instead of reading a single storage.
- [x] 9.4 On the Monitoring tab, show for each storage the moment it can restore to and how far behind it is, in plain words and without the word "lag" (`pages/databases/wal-monitoring`). Add cases to `WalStreamMonitoringSections.test.tsx`: B at 11:40 and 1200 seconds behind reads as "up to 11:40, 20 minutes behind" without the word "lag"; C without a moment reads as a storage from which alone the database cannot be restored yet; a list of one storage shows no per-storage values. Check: `pnpm --dir frontend test src/pages/databases/wal-monitoring`. Deviation: the lag is written in the tab's duration format, so the B line reads "Up to 11:40 AM, 20 min behind"; a lag below 30 seconds is not named, because a rounded duration is never zero.
- [x] 9.5 Update the browser fixtures `frontend/browser/databaseFixtures.ts` and the scenarios `frontend/browser/scenarios/physicalBackups.spec.ts` and `physicalBackupConfig.spec.ts`. They cover `copies`, a physical list of two storages, the dots on a narrow screen and in both themes, and the per-storage values on the Monitoring tab. Check: the `browser-ui` suite through `mise run test-change store-physical-backups-in-several-storages`, then `pnpm --dir frontend test src/shared/i18n/dictionaries.test.ts`, `mise run frontend:lint` and `pnpm --dir frontend build`. Deviations: the `browser-ui` suite was run directly through `pnpm --dir frontend test:browser --project=ui` (338 of 338), not through `mise run test-change`. The per-storage values on the Monitoring tab are checked by a new scenario in `frontend/browser/scenarios/wal.spec.ts`, where the other scenarios of that tab live. `databaseFixtures.ts` gained shared fixtures of a two-storage list, and the new scenarios substitute responses through `page.route` and change no existing reference snapshots.

## 10. Behavior during storage outages

- [x] 10.1 Add to `internal/app/apptest` an S3 proxy in front of MinIO that cuts off an object read response after a given number of bytes, and a `StorageNamespace` method that routes a storage through this proxy. Add `TestTruncatingS3` to `internal/app/apptest`: an object read through the proxy breaks off with an error after the given number of bytes, and a write and a read after the cut is turned off go through in full. Check: `go test -count=1 ./internal/app/apptest -run TestTruncatingS3`.

  The proxy is `StartTruncatingS3` and `StorageNamespace.RouteThroughTruncatingS3` (`truncating_s3.go`). After the cut it rejects every request with `AccessDenied` until `Recover` is called: the S3 reader fetches the cut-off part with a Range request, and without this the read would finish in full. This way the proxy models "cuts off the transfer and stays unavailable" in one step.
- [x] 10.2 Add `TestLogicalBackupStorageOutages` to `backend/internal/modules/backups` (`logical_backup_storage_outage_test.go`) following the scenarios of the requirement "A logical config keeps working when a storage fails" from the `backup-copies` delta. A storage fails and comes back through `StorageNamespace.MakeUnavailable` and `MakeAvailable`, and the proxy from task 10.1 provides a cut in the middle of a transfer:
  - with the primary A unavailable, the list A, B is saved as B, A: the next dump completes in B, its copy in A is `FAILING` after the first attempt, and after A comes back every copy in A and B becomes `STORED`;
  - while a dump is being written into the unavailable A, removing A gets 409 `in_use`; after the dump fails, the removal goes through, the backups only in A go away, and the next dump is written into B;
  - A is unavailable for three scheduled runs with `BACKUP_FAILED` enabled and a webhook notifier: each failed dump brings one failed-backup notification, and after A comes back the next dump completes and is copied to B;
  - a backup stored only in A with a `PENDING` copy in B, then A and B are unavailable, and B comes back first: the copy in B stays `FAILING`, and dumps fail; after A comes back this copy becomes `STORED`, and the next dump completes in A and is copied to B;
  - a backup stored in A and B, the copy in C is read from A, and A cuts off the transfer and stays unavailable: the attempt fails, the partial file in C is deleted, and the next attempt reads from B and saves the copy.

  Check: `go test -count=1 ./internal/modules/backups -run TestLogicalBackupStorageOutages`.

  The three failed dumps follow a daily schedule on three consecutive days. Task 11.3 checks that the notification names A; here the check is one notification per failed dump. In the cut case, C is a local storage, so the partial file is visible in its staging directory before the deletion queue.
- [x] 10.3 Implement decision 21 for WAL: after a primary storage change, the streamer of the new storage does not wait for uploads stuck on the unavailable one (`walstreaming/manager.go`, `walstreaming/wal_upload.go`). Add `TestPhysicalBackupStorageOutages` to `physicalapitests/walstreaming`:
  - with the primary A unavailable and 20 segments in the queue, the list A, B is saved as B, A: all 20 segments are committed in B without a gap, the next WAL goes to B, and the copies of new artifacts in A are `FAILING` and become `STORED` after A comes back;
  - A is unavailable, every FULL, INCR and WAL segment of the chain is `STORED` in B, and A is removed: the 20 queued segments are committed in B without a gap, and the next INCR continues the chain in B;
  - A is unavailable, the FULL and INCR are `STORED` in B, the last 5 segments are only in A, and A is removed: those segments go away, a gap appears in the restorable ranges, and the next INCR continues the chain in B;
  - A is unavailable, B has no chain, and A is removed: the history is reset, the queue is deleted, and the next backup is a FULL in B;
  - A is unavailable while 50 segments pile up in the queue, and comes back: every segment is committed in A without a gap and is then copied to B;
  - A and B are unavailable, B comes back first, then A: while A is unavailable, the queue grows and B receives no new segments; after A comes back the queue drains into A, and the copies in B become `STORED`.

  Check: `go test -count=1 ./internal/modules/backups/physicalapitests/walstreaming -run TestPhysicalBackupStorageOutages`.

  No code change was needed: task 3.4 already provided the behavior. The manager cancels the streamer of the previous primary storage, stuck uploads end with a cancellation (and `walSegmentUploadTimeout`), claims are released in a context without cancellation, and the streamer of the new storage starts on the manager's next pass. The first case holds the uploads into A through `HoldUploads` and never releases them, so it passes only if the new streamer does not wait for them itself. Unfinished uploads were not detached from the stopped streamer. At startup the new streamer recovers the queue (`walClaimRecover`) and would upload a segment under a claim the old upload still holds, and the old upload's `releaseClaim` would delete the row the new one commits under. `requireContinuousWal` was fixed along the way: `ORDER BY start_lsn` sorted by a text alias, and from 16 segments on `0/10000000` came before `0/2000000`.
- [x] 10.4 Add a case to `TestPhysicalBackupCopies` from task 5.2: the FULL copy in C is read from A through the proxy of task 10.1, and A cuts off the transfer and stays unavailable; the attempt fails, the partial file in C is deleted, and the next attempt reads the FULL from B and saves the copy. Check: `go test -count=1 ./internal/modules/backups/physicalapitests/catalog -run TestPhysicalBackupCopies`.

## 11. Storage write incidents

- [x] 11.1 Add the package `backups/internal/storagewriteincidents` per design decision 20: `RecordWriteFailure`, `RecordWriteSuccess` and the job `backups_storage_write_incidents` through `background.Runner` with a one-minute interval. Time comes from the clock in `Deps`, and the threshold and the repeat interval come from the package configuration. Add the option `apptest.WithStorageWriteIncidentTimings` for tests with live physical loops. Register the job in `backups/internal/module`. Call the failure and success recording from:
  - the logical copy worker (`logical/backup_copy_delivery_service.go`);
  - the physical copy worker (`physical/copying`);
  - the WAL upload (`walstreaming/wal_upload.go`) and history publication (`timelines/history_upload.go`).

  Only a refusal by the target storage counts as a failure. The copy workers distinguish an error opening or reading the source from an error writing into the target. A cancellation, the fence, a deleted artifact and a stale attempt do not count as failures. The cascade from `backups_config_storages` closes the rows, and instance recovery deletes all rows (`instancerecovery/state_repository.go`). Check: `go build ./...` and the tests of 11.3.
  Differences from the plan: the table gained a `failed_writes` column with the kinds of unsaved writes, so that the notification names them (decision 20 was extended). A history upload inside a FULL or INCR also records failure and success, because the write lives in `UploadHistoryFile`. The logical copy worker reads the source through `io_utils.NewFailureTrackingReader` and counts only a write error into the target as a failure; likewise, the WAL upload does not count an error reading the local segment as a failure.
- [x] 11.2 Failed-backup notifications name the storage together with its error after `logging.RedactError`: logical in `logical/backup_notification_service.go`, physical in `classifyBackupNotification` (`physical/backuping/backuper.go`), including an INCR that did not read its parent. In the trigger fields `LogicalNotificationTriggerFields.tsx` and `PhysicalNotificationTriggerFields.tsx`, the hint next to `BACKUP_FAILED` says that it covers storage write failures; add the strings to all dictionaries of `shared/i18n/locales`. Add cases to `TestClassifyBackupNotification`: an archive write error and a parent read error name the storage, and the key in a signed URL and the `Authorization` header in the error are stripped. Check: `go test -count=1 ./internal/modules/backups/internal/physical/backuping -run TestClassifyBackupNotification` and `pnpm --dir frontend test src/pages/databases/backup-config src/shared/i18n/dictionaries.test.ts`.
  The frontend part is done: the hint next to `BACKUP_FAILED` in both trigger fields, strings in all dictionaries and cases in `EditLogicalBackupConfigSection.test.tsx` and `EditPhysicalBackupConfigSection.test.tsx`. The backend part is done: the physical notification names the failed storages (`backuping/storage_failure.go`), and the logical one names the storage through `pipeline.StorageWriteError`. A known bug was fixed: an INCR whose parent is stored only in unavailable storages now ends as `ERROR` with the new reason `STORAGE_READ_FAILED` and names those storages; `CHAIN_BROKEN` with `PARENT_MANIFEST_MISSING` remains only when the manifest exists nowhere. The INCR retry budget can still turn repeated `ERROR` results into `CHAIN_BROKEN`; this is the existing behavior. `logging.RedactError` did not strip the key and the signature from the header `Authorization: AWS4-HMAC-SHA256 Credential=…, Signature=…`; `lib/logging/redaction.go` now knows this scheme and the `Credential=` and `Signature=` pairs, and the notification tests use such a header.
- [x] 11.3 Add `TestStorageWriteIncidents` to `backend/internal/modules/backups` following the `storage-write-incidents` requirements. Time moves through `App.Clock`, and the test application's webhook notifier receives the notifications:
  - logical backup copies into B fail for 15 minutes: one notification of the `BACKUP_FAILED` category arrives, naming the database, the workspace, B and the time of the first failure;
  - a 10-minute failure, then a success: no notifications;
  - one failure with no new attempts: the incident opens after 15 minutes;
  - a backup only in the unavailable A, and copies into B fail to read the source for 15 minutes: no incident for B;
  - retention deletes a backup during a copy attempt into B: the interrupted attempt does not start an incident;
  - a 49-hour failure: three notifications, after 15 minutes, after a day and after another day;
  - a success after a notification: one notification of the `BACKUP_SUCCESS` category, and the incident is closed; a new failure opens a new incident with its own first failure time;
  - the `BACKUP_FAILED` trigger is disabled: no notifications, and the sync summary shows the failure; a success closes the incident without a recovery notification;
  - the trigger is enabled after 30 minutes of failure: the notification arrives at the next check;
  - a restart after 10 minutes of failure: the incident opens 15 minutes after the first failure;
  - a restart after a notification: the repeat does not arrive earlier than a day after the first;
  - reordering A, B to B, A during an incident for B: the incident and the first failure time are kept, and no new notification arrives;
  - B is removed from the list during an incident: neither a recovery notification nor a repeat; then deleting B without copies answers 204;
  - the database is deleted during an incident: the deletion goes through, and no notifications arrive;
  - an authorization error with a key in a signed URL: the incident notification names B without the key or the URL;
  - a failed dump into the primary storage A: the failed-backup notification names A, and there is no incident for A; each of the three notifications about dumps that failed during the A outage names A in the same way; the key in a signed URL and the `Authorization` header from A's error do not reach the notification.

  Add `TestPhysicalStorageWriteIncidents` to `physicalapitests/walstreaming` with a shortened threshold and interval through `apptest.WithStorageWriteIncidentTimings`:
  - the primary A refuses every WAL upload for longer than the threshold: one notification arrives saying that WAL is not being written; after A comes back, a recovery notification arrives;
  - A is removed from the list during an incident: the incident is closed without notifications;
  - a FULL that failed because of A's refusal names A and the error of A;
  - an INCR whose parent is stored only in the unavailable A fails with B as primary, and the failed-backup notification names A and the error of reading from A.

  Extend `TestPhysicalBackupNotifications` with a case where a FULL was not written into a storage and the notification names the storage. Check: `go test -count=1 ./internal/modules/backups -run TestStorageWriteIncidents`, `go test -count=1 ./internal/modules/backups/physicalapitests/walstreaming -run TestPhysicalStorageWriteIncidents` and `go test -count=1 ./internal/modules/backups/physicalapitests/backuping -run TestPhysicalBackupNotifications`.
- [x] 11.4 Instance recovery closes incidents: extend `TestRecoveredInstallation` with a `backups_storage_write_incidents` row that is gone after recovery. Check: `go test -count=1 ./internal/modules/instancebackups -run TestRecoveredInstallation`.
  The incident row was added to `newRecoveredPhysicalWork`, and the scenario checks that no rows remain.

## 12. Documentation, end-to-end and checks

- [x] 12.1 Update `docs/architecture.md` per design decision 19: "Stored files" with the subsection "Backup copies", including the storage write incident and the absence of automatic switching, "Data", "Storage switches", "Physical backups", "Reject publication into replaced storage" and "Timeline history". Rewrite the item "WAL stays consistent after cleanup" in "Storage switches": a storage removal deletes only artifacts without a `STORED` copy, and retention removes WAL and history that no stored backup needs. Add the terms "Physical backup artifact" and "History generation" to `docs/glossary.md`, extend "Primary storage" and "Backup copy" to physical backup artifacts, add the term "Storage write incident" and rewrite "Pending backup request": a manual start, a WAL slot rebuild and a physical history reset write the request, not a storage change. Check: `rg -n "FULL's storage|at most one storage|whole history|storage generation|storage-generation|storage_generation|reconciles WAL|or a storage switch" docs AGENTS.md backend/AGENTS.md` finds no outdated wording.
- [x] 12.2 Add a helper to `internal/app/apptest/physicaltest` that saves a physical list of two storages and makes a storage unavailable. Add an end-to-end physical backup scenario: a FULL and WAL in two storages, the primary storage unavailable, PITR from the secondary. Check: `go test -count=1 ./internal/modules/backups/e2e/postgresqlphysical/pg17/... -run SecondaryStorage` and `go test -count=1 ./internal/modules/backups/e2e/postgresqlphysical/pg19/... -run SecondaryStorage`.
- [x] 12.3 Update the history checks in the Patroni and CloudNativePG scenarios through `requirePublishedTimelineHistory`, rewritten in task 3.1 (`internal/app/apptest/physicaltest/published_history.go`): the history of every promoted timeline has a `STORED` copy in the primary storage of the list. Check: `go test -count=1 ./internal/modules/backups/e2e/postgresqlphysical/patroni/...` and `go test -count=1 ./internal/modules/backups/e2e/postgresqlphysical/cnpg/...`.
  The whole Patroni package passes in a separate run. The CloudNativePG package passed in a separate run, except four scenarios that failed at k3s startup (containerd did not read the coredns image under a load average of about 22); each of them then passed on its own. The primary loss scenario in `physicaltest/failover_crash.go` now waits until Databasus receives the WAL before shutting down the primary: it used to rely on WAL that might not have arrived yet.
- [x] 12.4 Run the linters and the test plan: `mise run backend:lint`, `mise run frontend:lint` and `mise run test-change store-physical-backups-in-several-storages`.
  The linters are clean. In the third run of `mise run test-change`, every suite passed except `backend-slow`: under the shared load, k3s and Patroni do not start ("the host is likely short of CPU"), and the fixtures' own tests fail too. The packages of that suite were checked in separate runs (task 12.3). The test bugs these runs found were fixed: `RunWalGap` deletes the segment's copies first, `TestRecoveryCycle` waits for the Databasus backup it started itself, the history wait in `physicaltest/promotion.go` was increased to 5 minutes, and the e2e-browser scenarios pick a storage through "Add storage".
  A fourth run followed the last review fixes: the parent manifest read classification, the copy publication of an uncommitted artifact, the background history republication and their tests. Every suite except `backend-slow` passed. In `backend-slow`, `physicalapitests/backuping`, `physicalapitests/walstreaming`, `physicalapitests/catalog`, `physicalapitests/streamstatistics`, `internal/pipeline` and the pg17 and pg19 end-to-end packages passed. The Patroni and CloudNativePG packages failed again under the shared load, their fixture self-tests included (`TestPatroniFixtureLifecycle`, `TestCNPGFixtureSwitchover` with `kubectl ... context deadline exceeded`). Their separate runs are recorded in task 12.3.
  Both packages had reached the 30-minute package timeout of the slow group (`panic: test timed out after 30m0s`), and their Docker cleanups then outlasted their one-minute deadline. The slow group now gets 60 minutes in `scripts/test.sh` (`scripts/test_sh_test.py` follows, `docs/testing.md` says so). Each Patroni cleanup step gets its own 3-minute limit and its diagnostics 30 seconds, etcd and Patroni members get 5 and 6 minutes to start, the child cleanup in `patroni/fixture_child_cleanup_test.go` gets 5 minutes, k3s gets 6 and 10 minutes to start and 4 to stop, CloudNativePG gets 10 minutes to become ready, and its status read returns the `kubectl` error so the wait retries a slow API server. The `TestRecoveryCycle` health wait now reports the body of an unhealthy answer. In the fifth run `backend-slow` passed in full, the Patroni package in 2239 seconds and the CloudNativePG package in 2742, both past the old 30-minute limit. The same run showed three more load failures, now fixed:
  - the upgrade test reached its 15-minute package timeout during the Docker cleanup of its flow, so it gets 30 minutes locally and 45 in CI (`mise-tasks/backend/test-upgrade`, `scripts/test_sh_test.py`, `docs/testing.md`);
  - in e2e-browser, `pg_ctl` gave up on a recovered cluster after its default 60 seconds while the cluster was still syncing its data directory, so page commands run with `PGCTLTIMEOUT=240` (`e2e/browser/recovery_environment.py`), and the cancelled replacement dialog in `test_databasus_recovery.py` gets the restore limit to close;
  - `TestRecoveryCycle` timed out on an unhealthy answer that the test did not show; it passed in the next run.

  In the sixth run every suite passed: `backend-slow` (2387 seconds), `backend-other`, every backend selector, `frontend`, `scripts`, `browser-ui`, `image-build`, `upgrade` and `e2e-browser`. The runner still reported a failure, because the selectors of `physical/restorestream/...` and `physical/copying/...` ran no test: those packages have no unit tests, and `physicalapitests` covers them. The two selectors were removed from the plan after that run; no code changed.
  A seventh run followed the rebase onto `develop` and the review's new tests: the stale publication cases for a cleared list and a storage leaving a two-storage list, the history generation cases where the storage stays listed, the provider error in the failed-backup notification and the incident after recovery. The plan now selects `suite e2e-unit` for `e2e/browser/recovery_environment.py`. Every suite passed except `backend-slow`, where only the CloudNativePG package failed, in `TestCNPGFixtureCleanup` and `TestCNPGFixturePrerequisites`: under a load average of about 35 the Docker daemon could not stop a k3s container ("PID ... is zombie and can not be killed"), so its volume and network stayed. Every CloudNativePG scenario and every other `backend-slow` package passed in that run, and both fixture tests then passed in a separate run (`go test -count=1 -run 'TestCNPGFixtureCleanup|TestCNPGFixturePrerequisites' ./internal/modules/backups/e2e/postgresqlphysical/cnpg/`, 133 seconds).

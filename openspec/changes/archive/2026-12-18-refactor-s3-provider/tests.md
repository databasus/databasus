# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Streaming backup failures | PostgreSQL, MySQL, MariaDB, MongoDB, files and SQLite E2E cases | A missing bucket must fail the producer promptly. Restore PostgreSQL from a storage copy. |
| Deletion preflight | TestCascadePhysicalBackup and TestApplyInstanceBackupRetention | Keep chains and WAL after a shared deadline or hold. Respect retention or destination changes during inspection. |
| Prepared archives | TestRecoveryCycle, TestDeliverInstanceBackup | Compare the encrypted download above 16 MiB with the single MinIO object, recover the installation and reject truncated delivery. |
| Interrupted delivery | TestRestartDuringInstanceBackup, TestRecoverQueuedPhysicalWal | Requeue an interrupted archive on restart and store it on attempt two. Keep WAL local after a failed upload, release its claim and publish only after S3 recovers. |
| Physical backup transfers | TestPhysicalBackupStorageFailure | A slow part must survive the source stall limit. Report denied writes and truncated parent manifest reads as storage failures. |
| Truncated copy sources | TestLogicalBackupStorageOutages, TestPhysicalBackupCopies | Remove partial output before retrying from the second source. Compare logical bytes and both the physical archive and its manifest. |
| Shared transfers | Provider S3 cases and ObjectStorage cycles | Check concurrent writers, connection reuse, credential replacement, cancellation, exact bytes and cleanup on MinIO, Garage and configured Neon. |
| Upload, download and fixtures | Full S3 package | Keep empty, exact boundary, rollover, prepared length, legacy layout, damaged parts, ranges, stalled reads, cancellation after commit, storage class, proxy and TLS cases. |
| Retry policy and probes | S3 package, TestS3, TestTestStorage and TestChangeResourceAddress | Preserve budgets, protected writes, no replay after uncertain commits, concurrent probe ownership, saved and draft errors, redaction and revisions. |
| Inventory and checkpoints | TestCheckDeletion, TestDeleteFile, TestStorageFileCleanup, TestRunPass, TestWriteFile and cleanup races | Preflight must refuse a held version, pass after release and leave both the version and upload intact with zero deletes or aborts. Check whole-file protection, changed pages, legacy progress, interrupted deletes, bounded checkpoints, neighbors and confirmed absence across restart. |
| Published copies | Logical copy, restore, deletion, retention, physical cleaner and copy error tests | Verify exact bytes, recovered rows, held versions, unavailable storage, WAL cleanup and credential-free failures. |

Strengthen existing MinIO scenarios before moving them. References are to the original `s3/provider_test.go`.

- Consolidate repeated setups into three isolated journeys. Each must call `DeleteFile` successfully and confirm an empty raw listing for the file afterward.
  - Merge lines 45 and 519. Read the raw 4 KiB object byte for byte before deletion and require reopening to fail afterward.
  - Extend line 827 and remove the duplicate at line 534. For 23 MiB with two 5 MiB parts per object, require exactly `.part000001`, `.part000002`, `.part000003` and `.parts` under the file name. Verify ordered readback before deletion.
  - Keep line 657 separate. Saving 6 MiB under the default 16 MiB layout must create only the base key. Repeat deletion after confirming absence.
- At line 1046, refuse multipart initiation and ordinary manifest PUT independently. Check attempts per operation, final keys and readback. Keep the protected retry case.
- Replace `objectExists` at line 1824 with successful raw listings and exact expected keys. A refused or failed listing must fail the test.
- Replace the 256-byte cycle at line 1715 with reproducible data. Ensure the first two full chunks differ and compare the entire ordered readback.

## Not selected

- No changes to UI, migrations or other providers. Existing restart and legacy checkpoint cases cover persistence. No new unit tests or cloud accounts. A skipped Neon cycle provides no hosted evidence.

## Selection

```tests
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
backend ./internal/modules/instancebackups -run ^TestDeliverInstanceBackup$
backend ./internal/modules/instancebackups -run ^TestRestartDuringInstanceBackup$/^returns_an_upload_cut
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/_on_S3$
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages -run ^Test(S3|StorageFileCleanup|TestStorage|ChangeResourceAddress|AbandonStorageCleanup|DeleteStorageRegistrationRace)
backend ./internal/modules/storages/internal/files -run ^Test(RunPass|WriteFile)$
backend ./internal/modules/backups -run ^Test(StorageCleanupLifecycle|LogicalBackupCopy|LogicalBackupCopyRead|LogicalBackupCopyErrorRedaction)$
backend ./internal/modules/backups -run ^TestLogicalBackupStorageOutages$/^deletes_the_partial_copy
backend ./internal/modules/backups -run ^Test(DeleteLogicalBackup|LogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopyErrors$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCleanPhysicalBackups$/^sweeps_only_eligible_orphan_WAL
backend ./internal/modules/backups/physicalapitests/backuping -run ^TestPhysicalBackupStorageFailure$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopies$/^deletes_the_partial_copy
backend ./internal/modules/backups/physicalapitests/walstreaming -run ^TestRecoverQueuedPhysicalWal$/^retains_local_segments
backend ./internal/modules/backups/e2e/postgresql -run ^Test(BackupPostgresqlToFailingStorage|RestoreFromStorageCopy)$
backend ./internal/modules/backups/e2e/mysql -run ^TestBackupMysqlToFailingStorage$
backend ./internal/modules/backups/e2e/mariadb -run ^TestBackupMariadbToFailingStorage$
backend ./internal/modules/backups/e2e/mongodb -run ^TestBackupMongodbToFailingStorage$
backend ./internal/modules/backups/e2e/files -run ^TestBackupFiles$/^fails_the_backup_with_the_storage_error
backend ./internal/modules/backups/e2e/sqlite -run ^TestSqliteBackupInterruption$/^fails_the_backup_with_the_storage_error
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestCascadePhysicalBackup$/^(keeps_the_chain_when_the_second_file|preserves_the_subtree|preserves_the_full_and_WAL)
backend ./internal/modules/instancebackups -run ^TestApplyInstanceBackupRetention$/^(keeps_the_archive_when|expires_only_the_middle_archive)
```

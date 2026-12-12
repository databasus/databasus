# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Startup cleanup of old local attempts | `TestServe` and `TestStorageFileCleanup` | Continue after a failed removal, log inaccessible paths and retry old staging files only on the next startup. A worker can finish destination cleanup independently. |
| Split-mount harness | `shellcheck e2e/docker-storage/run.sh` during implementation | Check the new in-container assertions for residual probes and failure diagnostics with only the temporary mount read-only. The plan has no selector for the filesystem suite. |
| Local provider and folder wiring | Local provider package and the Local case of `TestFileOperations` | Observe the single growing target, no staging, content after close, refused writes, cancellation, confinement, nested paths and idempotent deletion. |
| Startup checks and application wiring | `TestProbe`, `TestProbeStorage`, storage case of `TestBinary` | Exercise the shared probe once for a connection and twice at startup without an internal database. Check cleanup and diagnostics after creation failures. |
| Test application file observations | `TestApplicationIsolation` | Two test instances publish the same name while one still has a live write. |
| Storage checks and deletion through the API | `TestTestStorage`, `TestTestStorageSettings`, `TestLocalStorageAfterRecovery`, `TestDeleteStorage`, `TestStorageFileCleanup` | The destination check changes and the failed or active write now occupies its final path. Compare restart before and after registration. Verify collisions, repeated discards and retries through the real worker. |
| Storage and workspace removal while creating a local file | `TestDeleteStorageRegistrationRace`, `TestDeleteWorkspace`, `TestAbandonStorageCleanup`, `TestCrossInstanceWriteProtection`, `TestWriteProtectionConnection` | Before registration, deletion may succeed and only an empty file can remain if unlink fails. After registration, ordinary deletion must refuse. Check both orders, existing reference precedence, explicit abandonment and protection of active files. |
| File store and queue | Write, registration, claim, protection and deletion tests in the files package, including `TestLocalWriteFailures` | Check single registration after creation and before reading, refused registration without payload, cancellation, disk exhaustion, sync and close errors, receipts, failed scheduling, concurrent deletion, retries and collision safety. |
| Discard and retention callers | Logical retention and reassignment, physical cascade, WAL and history publication, instance retention and storage deletion tests | Committed files must still be removed. Unpublished names may only delete targets the attempt created. Use `TestDeleteDatabaseWithPhysicalBackups` and `TestRollbackRunningPhysicalStorageSwitch` for mixed copy states, rollback of both catalog and queue on either persistence failure, and late cleanup without a switch. Compare the conflicting registration before and after WAL and history caller cleanup. Cover a cascade before late registration and worker cleanup at the original deadline after the caller stops. Check late receipts, repeated discards and remote requests. |
| Selection validation at local registration | Logical and physical copy, storage change, stale publication, transfer, WAL and history tests | Exercise both commit orders and rollback. A removed selection or reset history stops stale work before payload. A reorder keeps a valid selection. Test final publication after the locks have been released. |
| Cleanup counts after a switch | `TestCurrentStorageCleanup`, `TestRequestDiscardedFileDeletions` | Preserve existing attribution. A file without an identifiable scope still gets removed after older requests drain. |
| Physical write coordination in test fixtures | Physical startup, shutdown, overlap, cancellation, slot, storage change and streaming deletion tests below | A pause inside local registration now holds config locks. Exercise concurrent operations outside that transaction, preserving separate tests of blocking and publication. |
| Storage write incidents | `TestPhysicalStorageWriteIncidents`, `TestStorageWriteIncidents` | Recheck selection and generation on failed creation as well as registration. A stale writer must leave the incident timer unchanged. A current failure still counts. |
| Logical backup consumers | Selected sub-path, download, cancellation, outage and copy tests in the backups package | Verify fresh attempt names, visibility before commit, failure during copying, restart cleanup and reading after commit. |
| Physical catalog and writer | Physical copy, concurrency limits during incident persistence failures, restart, failure and cancellation tests | Both the archive and manifest need cleanup after interruption. A published chain must survive cleanup of a later attempt. |
| WAL delivery | `TestArchivePhysicalWal` | Check that completed segments reach local storage and the separate local queue still drains. |
| PostgreSQL logical end-to-end cases | DocumentDB, RLS drift, streamed, file-based and encrypted restore cases | Two tests reference the staging helper. Exercise a rejected dump, failure after output and real reads of successful files, including use of temporary space for restore. |
| PostgreSQL physical end-to-end cases | `TestRestorePhysicalBackupChain` on 17 and 19 | The original failure affects FULL and INCR. Recover rows from actual archives and their manifests. |
| Databasus backup delivery | `TestBackUpToEveryStorage`, `TestRestartDuringInstanceBackup` | Delivery shares local saves and deletion while the encrypted spool has an independent lifetime. |
| Architecture guide, glossary and provider comments | Direct write, publication and restart tests above | They check the documented distinction between a visible filename and a committed copy. The prose has no separate runtime behavior. |

## Not selected

- The schema, existing queue records and lost-server recovery procedure stay unchanged. Startup and worker tests exercise the upgrade with old staged files directly.
- PostgreSQL logical versions 13 through 18 and physical version 18 use the same local provider and catalog contracts as the selected endpoints. The DocumentDB fixture runs separately because its assertion changes.
- Other engines, specialized PostgreSQL topologies and other remote provider matrices have no changes to tool output, encoding, transport or scheduling. The provider takes the same byte stream from each. The selected local and interrupted remote-to-local copy cases exercise that boundary.
- The Docker filesystem suite needs host NFS and CIFS support and is outside the plan grammar. Provider, startup and binary tests cover split locations and permission failures without claiming a real NFS run.
- Browser, frontend and verification agent suites have no changed wire formats, UI, agent code or image definitions. Previously committed files keep their locations. Lost-server recovery rules and the instance snapshot format stay unchanged.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/local
backend ./internal/modules/storages/internal/providers -run '^TestFileOperations$/^Local$'
backend ./internal/app -run '^Test(ProbeStorage|Serve)$'
backend ./cmd/databasus -run '^TestBinary$/^saves_and_deletes_the_storage_probe'
backend ./internal/app/apptest -run '^TestApplicationIsolation$'
backend ./internal/modules/workspaces -run '^TestDeleteWorkspace$'
backend ./internal/modules/storages -run '^Test(TestStorage|TestStorageSettings|LocalStorageAfterRecovery|DeleteStorage|StorageFileCleanup|AbandonStorageCleanup|DeleteStorageRegistrationRace)$'
backend ./internal/modules/storages/internal/files -run '^Test(WriteFile|LocalWriteFailures|ConfirmFileWrites|RunPass|InsertIfAbsent|InsertOrTake|CompleteIfGeneration|RescheduleIfGeneration|ClaimDue|DeletionWakeSignal|RequestFileDeletions|RequestDiscardedFileDeletions|StartBackgroundWrite|CrossInstanceWriteProtection|WriteProtectionConnection)$'
backend ./internal/modules/backups -run '^Test(LogicalBackupInLocalSubPath|DownloadLogicalBackup|CancelLogicalBackup|LogicalBackupStorageOutages|LogicalBackupCopy|LogicalBackupCopyRead|LogicalBackupCopyAfterRestart|LogicalBackupRetention|ReassignLogicalBackupStorage|ChangeLogicalBackupStorageList|ChangeLogicalBackupStorageListDuringBackup|StorageWriteIncidents|CurrentStorageCleanup|SaveBackupConfig|TransferDatabase|RollbackStorageSwitch|RollbackReassignedLogicalStorage|DeleteDatabaseWithPhysicalBackups|DeleteLogicalBackup|StorageCleanupLifecycle)$'
backend ./internal/modules/backups/physicalapitests/catalog -run '^Test(PhysicalBackupCopyLimits|PhysicalBackupCopies|RestartPhysicalCleanup|ChangePhysicalBackupStorage|RemovePhysicalBackupStorage|ReassignUnfinishedPhysicalFiles|RollbackReassignedPhysicalStorage|CascadePhysicalBackup|CascadePhysicalBackupDuringClaim|PhysicalWalRetentionAcrossStorages)$'
backend ./internal/modules/backups/internal/physical/backuping -run '^TestRunStream$'
backend ./internal/modules/backups/physicalapitests/backuping -run '^Test(PhysicalBackupFailures|SavePhysicalBackupConfigStorages|PhysicalPrimaryStorageChange|PhysicalFullHistoryFailure|PhysicalInitialBackup|PhysicalBackupRequestPass|PhysicalBackupRunOverlap|PhysicalBackupShutdown|CancelDispatchedPhysicalBackup|FailedPhysicalBackupStream|PhysicalBackupSlots|PhysicalBackupSlotStartupCleanup|CancelRunningPhysicalBackup|StaleStoragePublication|TransferPhysicalBackupStorage|ReassignPhysicalStorage|RollbackRunningPhysicalStorageSwitch|RemovePhysicalBackupStorage)$'
backend ./internal/modules/backups/physicalapitests/walstreaming -run '^Test(LateWalStoragePublication|LateHistoryStoragePublication|TransferPhysicalWalStorage|DeleteStreamingPhysicalDatabase|PhysicalHistoryRepublication|PhysicalStorageWriteIncidents|PhysicalTimelineHistoryConcurrency)$'
backend ./internal/modules/backups/physicalapitests/walstreaming -run '^TestArchivePhysicalWal$/PostgreSQL_(17|19)_streams_WAL$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupOfDocumentDBCollections$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|19)$/^(fails_and_cleans_up_only_the_failed_attempt_after_rls|restores_the_rows_with_one_job|restores_the_rows_with_four_jobs|restores_the_rows_of_an_encrypted_backup)'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run '^TestRestorePhysicalBackupChain$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run '^TestRestorePhysicalBackupChain$'
backend ./internal/modules/instancebackups -run '^Test(BackUpToEveryStorage|RestartDuringInstanceBackup|ApplyInstanceBackupRetention|DeleteDestinationStorage|DeleteStorageWithInstanceBackupCopies)$'
```

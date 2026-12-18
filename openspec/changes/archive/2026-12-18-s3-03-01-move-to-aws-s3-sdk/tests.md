# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Existing archives and clients | S3 package, provider cycles, storage and credential tests | Start with old small objects, multipart chunks and manifests. Read through the provider and reverse the reader and writer. Verify the version 1 JSON fields, sizes and checksums independently of the provider types. Verify exact bytes, key escaping, size boundaries, metadata, cancellation, ranges and connection reuse with concurrent writers and rotated keys. Keep TLS, proxy, addressing, probe stage, redaction, storage class and retry cases. |
| Manifest lookup | TestOpenFile and provider cycles | Check one GET without a preliminary HEAD on a healthy read where compatible. A missing manifest allows a single-object read. With a readable base key, denied, truncated or malformed manifests must fail the restore. |
| Uploads and probes | TestStorageClass, probe and retry cases | Check the exact class on creation and its absence on parts and completion. Preserve safe diagnostics and retry decisions for access denial, throttling and lost responses. |
| Endpoint routing | S3 provider connection tests | Reject a non-root base path before any request, including region discovery. Have a root endpoint redirect a signed request to a second server. Require failure and zero requests at the second server. |
| Region lookup | Garage and MinIO cycles | Exercise explicit and omitted regions, signed region mismatch, malformed or missing hints, cache isolation by bucket and endpoint, and cancellation. Verify fallback signing without caching on empty and XML 403 responses, the missing bucket name on NoSuchBucket and closure without draining oversized responses. Confirm the XML hint with the same authority. |
| Retention and deletion | S3, storage cleanup and lease checks | Resume a pre-switch checkpoint, retain progress on mismatch and protect against expired claims, incomplete XML, policy changes, held versions, multipart remnants and ambiguous commits. |
| Version batches | TestDeleteFile and storage cleanup | Verify Content-MD5 against the actual delete body. Check mixed successes and refusals under HTTP 200. Missing, duplicate or unexpected key/version pairs must leave deletion unconfirmed. |
| Missing MinIO bucket | Files and SQLite backup failures | Require FAILED without hanging. Keep both `save to storage` and `The specified bucket does not exist` in the failure message. Files also rules out cancellation. |
| Logical, physical and WAL copies | Backup access, publication, restore, deletion, retention, incidents and truncation | Exercise denied and delayed uploads, truncated parent manifests, notification redaction, resumed WAL after an outage, storage switches, backpressure, retention and cleanup retries after moving a logical backup. Check PostgreSQL rows after restore from the secondary copy and physical restore fallback. |
| Instance archives | Delivery, restart, incidents, retention, recovery cycle | Verify retry of the same encrypted archive and recovery to a fresh volume from MinIO. |

## Not selected

- PostgreSQL, MySQL, MariaDB and MongoDB `TestBackup*ToFailingStorage` cases repeat the shared `RequireBackupFailsWithoutHanging` check. Files and SQLite also verify the storage error text. The engine pipelines are unchanged.
- Local logical scheduling, subpaths, restore permissions and catalog-only usage, sync and removal calculations do not exercise S3. `TestLogicalBackupStorageOutages` covers scheduled failures, recovery and exact copied bytes.
- Local-only instance download, storage and workspace deletion and post-recovery history checks never reach the S3 client.
- This changes stored bytes' transport only. Standby source, WAL samples, forced rotation and local-only history concurrency do not use S3. Engine clients, local-only scheduling, workspace access rules and UI are unchanged. Other recovery variants change installation or import steps after the same transfer.
- No settings migration. Previous-release authentication runs in 03.06. The optional Neon cycle may skip without credentials. Live R2 and Supabase belong to S3 06. No new cloud requirement.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run ^Test(.*ObjectStorage|KeyRedactor)
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/S3$
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/storages -run ^Test(S3|StorageFileCleanup|TestStorage|ChangeResourceAddress|StorageSecretsLifecycle|UpdateStorageSecrets|AbandonStorageCleanup|DeleteStorage|CreateStorage)
backend ./internal/app/apptest -run ^TestTruncatingS3$
backend ./internal/modules/backups -run ^Test(LogicalBackup(Access|Copy.*|Retention|StorageOutages)|DeleteLogicalBackup|DeleteDatabaseWithLogicalBackups|ChangeLogicalBackupStorageListDuringBackup|MoveLogicalBackupConfigToAnotherStorage|TransferDatabase|StartRestore|WorkWhileRestoreRuns|StorageWriteIncidents|CurrentStorageCleanup|StorageCleanupLifecycle)$
backend ./internal/modules/backups/e2e/files -run ^TestBackupFiles$/^fails_the_backup_with_the_storage_error_when_the_storage_fails$
backend ./internal/modules/backups/e2e/sqlite -run ^TestSqliteBackupInterruption$/^fails_the_backup_with_the_storage_error_when_the_storage_fails$
backend ./internal/modules/backups/e2e/postgresql -run ^TestRestoreFromStorageCopy$
backend ./internal/modules/backups/physicalapitests/backuping -run ^Test(PhysicalBackupStorageFailure|PhysicalBackupNotifications|TransferPhysicalBackupStorage|ReassignPhysicalStorage)$
backend ./internal/modules/backups/physicalapitests/restoring -run ^TestPhysicalRestoreFromSecondaryCopy$
backend ./internal/modules/backups/physicalapitests/catalog -run ^Test(PhysicalBackup|PhysicalArtifactCopyPlanning|PhysicalHistoryInSecondaryStorage|PhysicalWalRetention|CascadePhysicalBackup|CleanPhysicalBackups|RestartPhysicalCleanup|RemovePhysicalBackupStorage)
backend ./internal/modules/backups/physicalapitests/walstreaming -run ^Test(PhysicalWal(ResumeAfterSlotAdvance|Backpressure|SlotRetentionSample|PrimaryStorageChange|SecondaryStorage)|PhysicalHistory|PhysicalTimelineHistory$|PhysicalBackupStorageOutages|PhysicalStorageWriteIncidents|TransferPhysicalWalStorage|ReassignPhysicalWalStorage|LateHistoryStoragePublication|LateWalStoragePublication|HistoryReuseStorageGeneration|RecoverQueuedPhysicalWal|PhysicalSourceClusterAdoption|WalArchiveStaleness)
backend ./internal/modules/instancebackups -run ^Test(DeliverInstanceBackup|RestartDuringInstanceBackup|ApplyInstanceBackupRetention|RecoveredInstallation|TrackInstanceBackupHealth|MailInstanceBackupIncident|BackUpToEveryStorage|DeleteDestinationStorage)$
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$/^recovers_a_fresh_named_volume
```

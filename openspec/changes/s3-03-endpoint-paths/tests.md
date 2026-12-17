# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Gateway transport, signing and destination guidance | S3 package and protocol scenarios | Cover two hostnames. On one host and bucket alternate between two paths with different inferred regions on one provider. Check signatures and paths for location lookup, SDK traffic, inspection and individual deletion. Check both TLS policies through a proxy and zero signed requests at the redirect target. Exercise Supabase query responses, malformed XML, multipart initiation through abort and ranged reads. |
| Saved and draft settings | TestTestStorage, TestS3, TestChangeResourceAddress and TestStorageFileCleanup | A changed path must invalidate secret reuse and cannot inherit cleanup. Check invalid root and path addresses make no requests. Exercise correction with fresh credentials. |
| Cleanup after URL correction | TestStorageFileCleanupDestination, TestStorageFileCleanupRetry and S3 package | Seed a legacy root URL checkpoint using the old full URL hash and `RequiresVersions`. Correct the URL without changing the normalized destination. Restart and verify that each of two due passes increments persisted attempt_count by one. Verify the persisted `S3 cleanup destination changed` error, unchanged checkpoint, pending request, zero inspection or deletion calls and intact neighbor. Without a checkpoint, verify normal inspection and cleanup. Check valid root checkpoints still resume and different gateway paths have distinct hashes. |
| Existing client construction | TestSaveFile S3 cases, TestSaveFileConcurrency, TestFileOperations/S3 and provider cycles | Cover overlapping writers, connection reuse, replaced credentials and recovery after cancellation on shared transports. |
| Upgrade and correction | Upgrade suite, TestCreateStorage, TestUpdateStorageSecrets, TestStorageSecretsLifecycle | Check encrypted values and valid saved authentication. Seed a legacy invalid URL. Verify failed rename and edit preserve all values, saved test reports disconnected and changing the URL requires both keys. |
| Endpoint guidance | storageApi, StorageComponent, edit-storage, dictionaries and browser-ui | Exercise failed rename, cancel, field error on draft test and save, live locale switch with draft intact, correction, retest and save. Assert cancellation guidance on rename and URL component, segment and HTTPS instructions in both views. For an unchanged HTTPS path, disable virtual hosting as directed and retest with stored keys. Preserve unrelated errors. Check focus and wrapping at 320 CSS pixels and 200% text. |
| Signed request errors | TestLogicalBackupCopyErrorRedaction and TestPhysicalBackupCopyErrors | Check that provider refusals expose no signed URLs or credentials in persisted copy errors, API responses or application logs. |
| Shared S3 backup operations | TestRunPass, TestWriteFile, TestDeleteLogicalBackup and TestLogicalBackupRetention | Check registration, recovery, three-storage deletion, replacement refusal, retention protection, cancellation and seven-backup retention on MinIO. These paths also serve physical and instance copies. |

## Not selected

- Exclude local-only retention and deletion cases, which never use the S3 client. No engine, generated operations or persisted schema changes. No live Supabase account required. The scheduled job follows in 06.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/S3$
frontend src/entities/storages/api/storageApi.test.ts
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/features/edit-storage
frontend src/shared/i18n/dictionaries.test.ts
suite browser-ui
suite upgrade
backend ./internal/modules/storages/internal/files -run TestRunPass|TestWriteFile
backend ./internal/modules/backups -run ^TestLogicalBackupCopyErrorRedaction$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopyErrors$
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage|TestChangeResourceAddress|TestUpdateStorageSecrets|TestStorageSecretsLifecycle|TestCreateStorage
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

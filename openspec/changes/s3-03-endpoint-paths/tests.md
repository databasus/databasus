# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Gateway requests | S3 package and protocol scenarios | Use one local TLS gateway to independently verify final signatures for region discovery, both probes, small and multipart files, escaped keys, manifests, ranges, abort, inspection and individual deletion. Check the base path occurs exactly once, with no root request or signed traffic at a redirect target. Alternate two paths with different inferred regions on one host and bucket using one provider. Check explicit region and an unrelated hostname. |
| Existing transport and cleanup | TestTransport, TestDeleteFile and S3 protection tests | Extend the proxy checks to cover both TLS policies through the gateway. Replay Supabase replies including ordinary listings on version queries and object bytes on hold queries. Reuse existing malformed XML, enabled, suspended and protected cases. A confirmed ordinary gateway must complete cleanup without batches. |
| Saved and draft settings | TestTestStorage, TestS3, TestChangeResourceAddress and TestStorageFileCleanup | Exercise validation, saved and draft checks and a transfer with implicit and explicit HTTPS on the same gateway. Verify the default for a bare host and rejection of an explicit HTTP path. Cover unreserved segments with and without a trailing slash. Check each rejected syntax in the spec before contact. A changed path requires both keys and cannot inherit cleanup. |
| Cleanup after URL correction | TestStorageFileCleanupDestination, TestStorageFileCleanupRetry and S3 package | Seed a legacy root URL checkpoint using the old full URL hash and `RequiresVersions`. Correct the URL without changing the normalized destination. Restart and verify that each of two due passes increments persisted attempt_count by one. Verify the persisted `S3 cleanup destination changed` error, unchanged checkpoint, pending request, zero inspection or deletion calls and intact neighbor. Without a checkpoint, verify normal inspection and cleanup. Check valid root checkpoints still resume and different gateway paths have distinct hashes. |
| Existing client construction | TestSaveFile S3 cases, TestSaveFileConcurrency, TestFileOperations/S3 and provider cycles | Cover overlapping writers, connection reuse, replaced credentials and recovery after cancellation on shared transports. |
| Upgrade and correction | Upgrade suite, TestCreateStorage, TestUpdateStorageSecrets, TestStorageSecretsLifecycle | Check encrypted values and valid saved authentication. Seed a legacy invalid URL. Verify failed rename and edit preserve all values, saved test reports disconnected and changing the URL requires both keys. |
| Endpoint guidance | storageApi, StorageComponent, edit-storage, dictionaries and browser-ui | Exercise failed rename, cancel, field errors on draft test and save, live locale switch with draft intact, URL correction with both keys, retest and save. Identify the invalid saved S3 endpoint on rename and explain cancellation. Check syntax, HTTPS and the Advanced settings location in both views. For an unchanged HTTPS path, disable virtual hosting as directed and retest with stored keys. Preserve unrelated errors. Check focus and wrapping at 320 CSS pixels and 200% text. |
| Signed request errors | TestLogicalBackupCopyErrorRedaction and TestPhysicalBackupCopyErrors | Extend the logical copy journey with distinct test credentials and a refusing TLS gateway under /storage/v1/s3. Configure the test certificate policy through the storage API. Confirm a signed request reached the expected path and capture its nonempty signature in memory. Assert that neither actual test key, the signature, signed address nor the echoed provider markers appear in persisted last_error, the API response or application logs. Keep both existing root cases. Avoid printing secrets in assertion failures. |
| S3 cleanup lease | TestRunPass/rejects_cleanup_progress_after_lease_expiry_and_reassignment | An expired claim cannot save progress or delete the object. The reassigned claim can finish. |
| Published S3 copies | TestDeleteLogicalBackup and TestLogicalBackupRetention | Check three-storage deletion, replacement refusal and retention of protected copies on MinIO. |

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
backend ./internal/modules/storages/internal/files -run ^TestRunPass$/^rejects_cleanup_progress_after_lease_expiry_and_reassignment$
backend ./internal/modules/backups -run ^TestLogicalBackupCopyErrorRedaction$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupCopyErrors$
backend ./internal/modules/backups -run ^(TestDeleteLogicalBackup|TestLogicalBackupRetention)$/^(refuses_deletion|keeps_both_copies|keeps_all_copies|removes_a_backup_stored|keeps_the_newest|removes_the_two_oldest|removes_an_expired_backup)
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorage|TestChangeResourceAddress|TestUpdateStorageSecrets|TestStorageSecretsLifecycle|TestCreateStorage
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
```

# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| S3 creation, part and completion requests and the class proxy | S3 provider package, especially TestStorageClass and TestSaveFile | A proxy that rejects a class on completion must reproduce the failure on the old code. Keep the STANDARD MinIO round trip and a successful controlled GLACIER_IR round trip that fails on substitution at initiation or manifest creation. Check class placement, exact 16 MiB boundary, a second part, manifest, readback and retries. |
| Ordinary and multipart connection checks | S3 provider connection and compliance tests, TestFileOperations/S3 | The new sequence changes the observed keys, request counts and order. Exercise exact GLACIER_IR on both creations, a dropped ordinary PUT reply with default retention and exactly one version, failures before and after each commit, abort and readback. |
| Protected writes and cleanup | TestS3Compliance, TestS3Publication, TestStorageFileCleanupCompliance, TestStorageFileCleanupUploads and TestStorageFileCleanupUnstartedManifest | Shared multipart code can change retention evidence, cancellation, abort and publication after failure. |
| StorageTestResult contract, generated bindings and result mapping | TestTestStorage, TestTestStorageSettings, TestTestStorageProtection and TestS3StorageClassConnection through the contract-checking client | Verify the optional stage, safe provider diagnostics and redaction, omission on unaffected outcomes, and lock code precedence in both operations. Backend lint and frontend type checking verify generation. |
| Saved and draft test results and class proxy callers | TestTestStorage, TestTestStorageSettings, TestTestStorageProtection, TestS3StorageClassConnection, TestS3SettingsRevisions and TestChangeResourceAddress, TestS3MultipartProbe | Both actions must reject partial success, preserve lock errors, credentials and revisions, and avoid sending stale or unauthorized writes. |
| S3-compatible service cycle | TestNeonObjectStorageCycleOnContainer and TestNeonObjectStorage | Both call the connection test and the multipart writer. The local cycle runs with MinIO. The managed cycle can skip without Neon settings. |
| Storage dictionaries | dictionaries.test.ts | All seven translations must retain the bucket and days placeholders. |
| Saved action, editor and confirmation | StorageComponent, EditStorageComponent, StorageLifecycle and RequestLifecycle tests | Verify localized guidance for all stages in both views, a live language switch, separate literal diagnostics and lock guidance instead of the unreachable-storage error. A single confirmation must cover both files without granting approval after a failed or stale result. |
| Narrow S3 dialog and warning | browser-ui | The storage provider and resource scenarios exercise real wrapping, long diagnostic text, enlarged text and keyboard focus. |
| S3 cleanup guide | Provider tests for scoped abort and version ownership | The guide describes the two probe keys, their retention and safe cleanup. It has no executable examples to run. |

## Not selected

- No database engine or version determines S3 headers, part boundaries or probe behavior. Logical copies and physical archives use the same storage writer. The provider regression drives it with a known multipart size. The logical copy fixtures and WAL scheduling tests exercise orchestration and small files or 16 MiB segments without selecting a class. No copy worker, backup format, database client or recovery procedure changes.
- The storage file deletion worker, inventory and upgrade suites cover persisted cleanup or migrations. Probes do not enter that queue. The selected storage cases exercise the failure boundary of shared multipart uploads. No schema, container image, restore or migration changes.
- Other storage providers and the browser end-to-end application flows do not exercise the S3 confirmation or multipart requests. The production frontend browser suite covers the changed screen. Only the two storage operations use the extended response. The selected HTTP tests cover their generated clients. No other API, browser runner or shared localization behavior changes.
- Live AWS is unnecessary for the regression. The proxy checks the exact request stage and header against a local MinIO upload. A skipped managed test provides no evidence about that service.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestNeonObjectStorage(CycleOnContainer)?$
backend ./internal/modules/storages -run ^Test(S3(Compliance|Publication|StorageClassConnection|SettingsRevisions|MultipartProbe)|TestStorage(Settings|Protection)?|ChangeResourceAddress|StorageFileCleanup(Compliance|Uploads|UnstartedManifest))$
frontend src/shared/i18n/dictionaries.test.ts
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/features/edit-storage/ui/edit/StorageLifecycle.test.tsx
frontend src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx
frontend src/app/ui/RequestLifecycle.test.tsx
suite browser-ui
```

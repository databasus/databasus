# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Google backup lifecycle | TestCloudObjectStorage | Require GCS to pass in the shared matrix with region auto, including both file digests and independent checks after cleanup and cancellation. The small read exercises HeadObject and the large write exercises CreateMultipartUpload. |
| Signing and response bytes | S3 provider package | Use the local HTTP server with dummy credentials. Check PutObject and GetObject across both address forms and a retry. Require signed host and date without signed Accept-Encoding, unchanged AWS and lookalike signing, no automatic gzip request and identical bytes on a gzip-labelled full read. |
| Shared transports | S3 file operations, concurrent saves, gateway transfers, storage API and cleanup tests including R2 | Both TLS modes share construction. Check non-Google signing, redirects, proxy reuse, probes, publication and deletion including the separately signed R2 version check. |
| Copying an encrypted backup from S3 to local storage | TestRestoreFromStorageCopy | The copy operation reads from the primary MinIO bucket. Once that bucket is unavailable, the test restores from the local copy and compares the recovered rows. |
| Cloud settings and independent inspection | TestDecideObjectStorageRun and TestObjectStorageGatewayRefusals | Exercise optional skip, required absence, partial credentials, invalid flag and region, exact Google root and unsafe destinations. Add one GCS versioning denial and require zero writes or removals. The plain AWS cases already cover enabled and suspended states through the same check. Preserve redaction, independent inspection and other targets. |
| Release workflow, example settings and setup guide | Scripts suite | Check exact GCS child and package on both architectures, existing fourteen results, secret scope, missing results, process failure and commented settings that preserve injected values. Check the documented local command against the shared cycle. |

## Not selected

- No separate local signature assertions for HEAD or multipart creation. The shared live cycle detects rejection of these requests. A skipped GCS child leaves those operations unverified. Keep existing TestReadChunkedStream coverage of resumed reads. Go does not request automatic gzip for Range requests, so the full GET exercises the decoding risk.
- No new database engine paths or engine versions. The existing PostgreSQL 17 secondary-copy scenario exercises the shared restore consumer. Engine-specific dumps, WAL, instance backup scheduling and migrations do not choose headers or HTTP decoding. The live GCS cycle verifies stored file bytes, not a database restore on Google.
- No UI, browser, agent, desktop, image, workflow runner or upgrade changes. Live GCS protection checks are outside the ordinary unversioned cycle. Other unconfigured cloud children may skip locally. Release executions and remote secret provisioning are outside local verification.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers -run ^TestSaveFile$/.*/^S3$
backend ./internal/modules/storages/internal/providers -run ^TestSaveFileConcurrency$/_on_S3$
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
backend ./internal/modules/storages -run ^Test(S3|StorageFileCleanup|TestStorageProtection)
backend ./internal/modules/backups/e2e/postgresql -run ^TestRestoreFromStorageCopy$
suite scripts
```

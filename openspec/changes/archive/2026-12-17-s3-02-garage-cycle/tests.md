# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Garage image and test harness | TestGarageObjectStorage, MinIO and Neon cycles, TestKeyRedactor | Require a passing real Garage case without Neon settings. Verify isolation, startup, credential redaction, bytes and digest, cancellation and scoped teardown. For #987 require successful deletes and independent absence before teardown. |
| Shared S3 fixture and provider tests | TestDeleteFile, S3 compliance and protection tests | Remove the paired-ID simulation. Keep exact individual deletes, adjacent keys, manifest and parts, zero batch and version calls, marker headers, versioned batches and older Garage cases. |
| Cleanup queue | TestStorageFileCleanupRetry, TestRunPass and related worker tests | Keep false-marker acknowledgement, upload cleanup, queue release and no repeated deletes. After restart check independent 501 inspection failure with a pending marker and intact neighbor. Restored permission permits only the remaining key without version calls. Retain lost replies, interrupted progress and expired lease rejection. |
| Image catalog | TestGetReference and scripts suite | Check embedded catalog resolution and inventory validation. Verify publication age and both upstream manifest entries separately from offline verify-deps. |
| Container harness | TestFixtureImageLock and TestGetUnavailableImageReason | Guard existing build serialization and architecture exclusions when adding Garage to the shared harness. |

## Not selected

- No production provider, engine, frontend, release matrix or cloud credential changes. The shared fixture is confined to storage tests. Native arm64 remains unverified on an amd64 host.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages -run TestS3|TestStorageFileCleanup|TestTestStorageProtection
backend ./internal/modules/storages/internal/files -run ^TestRunPass$
backend ./internal/lib/testimages -run ^TestGetReference$
backend ./internal/lib/testcontainers -run TestFixtureImageLock|TestGetUnavailableImageReason
suite scripts
```

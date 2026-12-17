# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Garage image, test harness and guide | TestGarageObjectStorage, MinIO and Neon cycles, fixture catalog checks | Verify isolation, startup, byte and digest matches, pre-teardown absence, cancellation and scoped teardown. Missing optional Neon settings must leave local coverage active. |
| Image inventory | scripts suite | Compare both locked platform digests once with upstream manifest entries independently of syntax and catalog checks. Run the Garage cycle locally on the available architecture. |

## Not selected

- The production provider comes from 01. No database engine, frontend, release matrix or cloud credential changes. With only native Linux amd64 available, native arm64 remains unverified. Checking a manifest establishes no execution result. The offline protocol and restart regressions belong to 01.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/lib/testcontainers -run TestFixtureImageLock|TestGetUnavailableImageReason
suite scripts
```

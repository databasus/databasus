# Tasks

## 1. Exercise Garage

- [x] 1.1 Before pinning, check each digest’s official registry publication date against the fourteen complete days in docs/how-to-upgrade-deps.md. Record the source, dates and eligibility or justified exception. Defer ineligible images. Compare the catalog’s linux/amd64 and linux/arm64 digests with `docker buildx imagetools inspect --raw dxflrs/garage:v2.6.0`. Run `mise run verify-deps` and `go -C backend test -count=1 ./internal/lib/testimages -run '^TestGetReference$'`.
- [x] 1.2 Start an isolated Garage server in the test harness. Reuse the shared file cycle in TestGarageObjectStorage and check scoped teardown on failure. Run it locally on the host architecture and report any untested native architecture. Verify with `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -p=1 -parallel=1 -timeout 40m ./internal/modules/storages/internal/providers -run '^TestGarageObjectStorage$' -v`. Confirm the named cycle passed without skipping.

## 2. Retire the Garage 2.6.0 simulation

- [x] 2.1 Once TestGarageObjectStorage passes, remove HasInternalIDs, its paired-ID response and unused XML fields. Adapt TestDeleteFile and TestStorageFileCleanupRetry to check generic S3 behavior with independent listing failures. Preserve older Garage cases. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`, `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorageProtection'` and `mise run backend:lint`.

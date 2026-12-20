# Tasks

## 1. S3 connection probes

- [x] 1.1 Extend the existing probe cases first. Reproduce Garage 200 and R2 501 on the ordinary and multipart probes, then swap the responses. Use one verifier for both probes. Check bytes and ownership on every successful read. Allow removal only by an independently confirmed immutable ID. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run TestTestConnection`.
- [x] 1.2 Preserve ownership and version headers in the shared S3 fixture and both changed-content cases. Assert no removal of a corrupted probe. Check saved and draft results, lock failures and safe diagnostics with `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestTestStorage'`.

## 2. Provider compatibility

- [x] 2.1 Verify the shared cycle on Garage and MinIO with `mise exec -- go -C backend test -count=1 -v -timeout 40m ./internal/modules/storages/internal/providers -run 'TestGarageObjectStorage|TestNeonObjectStorageCycleOnContainer'` and `go -C backend test -count=1 ./internal/modules/storages/internal/providers -run '^TestFileOperations$/^S3$/^connects_when_the_settings_are_right$'`. Run `mise run backend:lint`.

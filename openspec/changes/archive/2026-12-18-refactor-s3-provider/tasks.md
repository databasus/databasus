# Tasks

## 1. Establish reliable S3 coverage

- [x] 1.1 Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3` before and after strengthening the four checks in tests.md. Confirm the old fixture misses each condition before correcting it.
- [x] 1.2 Consolidate MinIO setup and raw object operations. Group size and corruption cases by input. Move upload, retry, download, deletion, inventory, transport and probe tests beside their operations. Remove the empty provider_test.go. Verify concurrent ownership and all moved cases with `go -C backend test -race -count=1 -timeout 40m ./internal/modules/storages/internal/providers/s3`.

## 2. Simplify operations

- [x] 2.1 Separate file transfers from client setup. Give multipartUpload one object's lifetime and decouple retries from log labels. Correct manifest comments about when reads verify integrity. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [x] 2.2 Isolate probe diagnostics while preserving both checks, safe errors and cleanup. Run `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestTestStorage'`.
- [x] 2.3 Separate inventory scans, checkpoint recovery and deletion. Consolidate page failures. Exercise preflight with an unfinished upload alongside a held version and after release. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`, `go -C backend test -count=1 ./internal/modules/storages -run TestStorageFileCleanup` and `mise run backend:lint`.

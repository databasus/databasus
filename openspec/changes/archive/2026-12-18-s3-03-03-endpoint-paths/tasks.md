# Tasks

## 1. Native gateway requests

- [x] 1.1 Confirm the current client rejects gateway paths. Cover explicit HTTP, explicit HTTPS and omitted schemes. Share endpoint parsing between client creation and destination identity. Enable the validated full endpoint on all AWS operations. Run `go -C backend test ./internal/modules/storages/internal/providers/s3`.
- [x] 1.2 Check the recorded destination and checkpoint before region discovery on resume. Verify isolation with the existing region cache, cold restarts, exact keys, proxy settings and both connection checks with `go -C backend test ./internal/modules/storages -run '^Test(S3.*|StorageFileCleanupDestination|TestStorageProtection)$'` and `go -C backend test ./internal/modules/storages -run '^Test(TestStorage|TestStorageSettings|ChangeResourceAddress)$/(?i)s3'`. Run `mise run backend:lint`.

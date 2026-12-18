# Tasks

## 1. Native gateway requests

- [ ] 1.1 Exercise a mounted TLS service and confirm the current client refuses paths. Share endpoint parsing between client creation and destination identity. Enable the validated full endpoint on all AWS operations. Run `go -C backend test ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Isolate region discovery and cleanup by path. Verify cold resume, exact keys, proxy settings and both connection checks with `go -C backend test ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.

# Tasks

## 1. S3 verification and removal

- [ ] 1.1 Reproduce the failed version read in the existing probe cases. Verify both writes independently and restrict removal to verified immutable versions. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run TestTestConnection` and `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestTestStorage'`.
- [ ] 1.2 Extend inspection cases first. Recognize R2 in ordinary cleanup, retry native lock refusals and document the restore limitation in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`, `go -C backend test -count=1 ./internal/modules/storages -run TestStorageFileCleanup` and `go -C backend test -count=1 ./internal/modules/backups -run 'TestDeleteLogicalBackup|TestLogicalBackupRetention'`.

## 2. Shared file cycle

- [ ] 2.1 Add both preflights and independent inventory to the shared cycle. Reuse Neon's settings checks for R2 and isolate teardown. Document setup in docs/testing.md and comment examples in .env.example. Run `mise exec -- go -C backend test -count=1 -v -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`. Report any R2 skip explicitly.

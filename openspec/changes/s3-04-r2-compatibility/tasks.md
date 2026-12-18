# Tasks

## 1. Verify probes and R2 cleanup

- [ ] 1.1 Extend the existing generic probe cases for missing and unsupported IDs, exact identity and unsafe removal. Extend the shared inspection fixture for successful R2 preflight, scoped deletion, final confirmation and retry after a refused delete. Reproduce failures with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run 'TestTestConnection|TestCheckDeletion|TestDeleteFile'`.
- [ ] 1.2 Implement readback with existing region discovery. Handle a confirmed R2 bucket lock refusal on deletion through the existing retry path. Reuse discovery and final inventory. Confirm location at the start and after the final listing. Recheck only version mode per key. Preserve mandatory scans, protection and both Neon root-path checks. Document the evidence and restore limitation in docs/architecture.md. Check manual refusal and retention with `go -C backend test -count=1 ./internal/modules/backups -run "TestDeleteLogicalBackup|TestLogicalBackupRetention"`. Check saved and draft tests, transfers and cleanup with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3` and `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'`.

## 2. Exercise a dedicated unversioned R2 bucket

- [ ] 2.1 Reuse Neon's cycle with four R2 settings and blank provider region. Add preflight, independent inventory and isolated teardown. Fail on history or uncertain bucket state. Comment examples in `.env.example` and document setup in docs/testing.md. Verify with `mise exec -- go -C backend test -count=1 -v -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`. Report a skip explicitly. If a live run fails at region discovery, reproduce and resolve it before claiming compatibility.

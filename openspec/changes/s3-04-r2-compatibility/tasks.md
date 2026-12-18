# Tasks

## 1. Verify both probes

- [ ] 1.1 Extend the existing generic probe cases for missing and unsupported IDs, exact identity and unsafe removal. Extend the shared inspection fixture for successful R2 preflight, scoped deletion, final confirmation and locked or uncertain parts. Reproduce failures with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3 -run 'TestTestConnection|TestCheckDeletion|TestDeleteFile'`.
- [ ] 1.2 Implement readback and signing. Check every R2 object for locks before catalog removal and worker deletion. Reuse discovery and final inventory. Refresh only bucket and version evidence per key. Preserve mandatory scans, protection and both Neon root-path checks. Document the evidence in docs/architecture.md. Check manual refusal and retention with `go -C backend test -count=1 ./internal/modules/backups -run "TestDeleteLogicalBackup|TestLogicalBackupRetention"`. Check saved and draft tests, transfers and cleanup with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3` and `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'`.

## 2. Require the real R2 cycle

- [ ] 2.1 Reuse Neon's cycle with four R2 settings and blank provider region. Add preflight, independent bucket confirmation, inventory before and after removal and isolated teardown. Verify the cases in tests.md with `mise exec -- go -C backend test -count=1 -v -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`. Report a local R2 skip explicitly.
- [ ] 2.2 Require the exact R2 result alongside Neon in ci-release.yml. Extend neon_secret_test.py, comment the examples in .env.example and document setup in docs/testing.md. Verify with `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise run python:lint` and `mise run lint-workflows`.

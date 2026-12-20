# Tasks

## 1. R2 backup removal

- [x] 1.1 Extend inspection cases first. Distinguish the query-signed R2 response from denials and unrelated parameter errors. Carry the original protection flag into preflight and cleanup. Extend TestStorageFileCleanupCompliance for a failed protected write, a cleared minimum and restart. Restrict the exception to verified R2 endpoints. Reuse denied-delete retries for confirmed native lock refusals and document the restore limitation in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`, `go -C backend test -count=1 ./internal/modules/storages -run 'TestStorageFileCleanup|TestS3GatewayCleanup'` and `go -C backend test -count=1 ./internal/modules/backups -run 'TestDeleteLogicalBackup|TestLogicalBackupRetention'`.

## 2. Shared file cycle

- [x] 2.1 Add both preflights and independent inventory to the shared cycle. Add `TestR2ObjectStorage` with the live subtest named in design.md and share Neon's settings checks. Independently check R2 versioning and history before probe or backup removal, after deletion and cancellation, and at teardown. On history, a delete marker or inconclusive evidence, fail and stop all further removal, including teardown. Replace batch teardown with sequential individual deletes on unversioned targets. Adapt the MinIO refusal cases and preserve Neon's sweep. Document R2 setup, key rotation and lifecycle rules in docs/testing.md and comment examples in .env.example. Run `mise exec -- go -C backend test -count=1 -v -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`. Confirm the named R2 subtest ran or explicitly skipped for absent optional settings. Report the skip. A missing subtest fails verification.

## Verification

On Linux amd64, `go -C backend test -count=1 ./internal/modules/backups -run 'TestDeleteLogicalBackup|TestLogicalBackupRetention'` passed in 27.978 seconds. The change plan also selects both full test groups.

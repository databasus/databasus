# Tasks

## 1. Require cleanup for S3 connection success

- [x] 1.1 Update shared S3Bucket fixtures to filter by requested prefix before pagination and echo it. Share exact-version retention reads while preserving caller policies. Use one UUID. Skip listing for two verified locks. Check versioning only before the pair during cleanup. Inspect both delete responses. Run the isolation scenario concurrently and exercise the other modes once each. Reject mixed evidence. Reuse S3Bucket for deletes. Remove owner metadata, diagnostics, replacement tests and fixture state. Preserve abort and failure cleanup deadlines. Require one complete, empty page after both deletions. Document the exclusive test prefix in docs/architecture.md. Verified with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [x] 1.2 Return a safe cleanup reason and what to check before retesting in `error`. Verify saved and draft results, redaction and unchanged settings. Check real removal and retention on MinIO. Verified with `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.

## 2. Correct the shared storage test prefix

- [x] 2.1 Change only the prefix in `storages.connectionTestFailed` in all seven dictionaries. Keep `{{error}}` and replace the old wording in the five existing test expectations. Verified with `pnpm --dir frontend test src/pages/storages/ui/StorageComponent.test.tsx src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx src/shared/i18n/dictionaries.test.ts` (187 passed), `mise run frontend:lint` and `pnpm --dir frontend build`.

## Verification on Linux amd64

All task commands above passed, including the frontend build. `mise run test-change s3-05-cleanup-diagnostics` passed the local checks, including Garage and MinIO. Hosted Neon skipped because its settings were absent. Only the live R2 cycle failed. Its independent history check stopped removal after the connection check passed. A read-only listing found two backup objects, zero probe objects and zero incomplete uploads for this run. The same history check also failed in a separate earlier run of `mise exec -- go -C backend test -count=1 -v ./internal/modules/storages/internal/providers -run '^TestR2ObjectStorage$'`.

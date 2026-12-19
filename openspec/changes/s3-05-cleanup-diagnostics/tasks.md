# Tasks

## 1. Require cleanup for S3 connection success

- [ ] 1.1 Update shared S3Bucket fixtures to filter by requested prefix before pagination and echo it. Share exact-version retention reads while preserving caller policies. Use one UUID and one scan per required listing per phase. Keep backup filtering separate. Remove owner metadata, diagnostics, replacement tests and fixture state. Preserve abort and failure cleanup deadlines. Capture the upload ID before completion. Check protection, deletion mode and final inventory. Document exclusive probe keys in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Return a safe cleanup reason and what to check before retesting in `error`. Verify saved and draft results, redaction and unchanged settings. Check real removal and retention on MinIO. Run `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.

## 2. Correct the shared storage test prefix

- [ ] 2.1 Change only the prefix in `storages.connectionTestFailed` in all seven dictionaries. Keep `{{error}}` and replace the old wording in the five existing test expectations. Run `pnpm --dir frontend test src/pages/storages/ui/StorageComponent.test.tsx src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx src/shared/i18n/dictionaries.test.ts`, `mise run frontend:lint` and `pnpm --dir frontend build`.

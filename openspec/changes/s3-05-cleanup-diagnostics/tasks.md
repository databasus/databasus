# Tasks

## 1. Require cleanup for S3 connection success

- [ ] 1.1 Cover both success paths and cleanup failures in the existing S3 tests. Retain the upload ID and return safe errors. Confirm only ordinary delete success and protected 403s. Preserve remaining safe deletes and mode checks. Document the probe ownership boundary in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Verify saved and draft responses with the shared bucket fixture and MinIO. Update successful fixtures to serve real inventory responses. Check redaction and unchanged settings with `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.
- [ ] 1.3 Replace immediate probe removal with `findLeftovers` before backup writes. Check failure before teardown and run `go -C backend test -count=1 ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage'`.

## 2. Explain failed tests

- [ ] 2.1 Separate S3 guidance from diagnostics and show the Backup lock hint beside the field. Update seven dictionaries. Check both alerts, hint, warning and blocked draft until retest. Run `pnpm --dir frontend test src/pages/storages/ui/StorageComponent.test.tsx src/features/edit-storage src/shared/i18n/dictionaries.test.ts`, `pnpm --dir frontend test:browser --project=ui`, `mise run frontend:lint` and `pnpm --dir frontend build`.

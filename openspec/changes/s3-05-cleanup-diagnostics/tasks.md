# Tasks

## 1. Require cleanup for S3 connection success

- [ ] 1.1 Reuse inventory and version retention checks. Cover removal, explicit and inherited protection, and unexplained refusals. Capture the upload ID before completion. Attempt both safe deletes with mode checks before evaluating the pair. Return safe errors. Document the probe ownership boundary in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Verify both operations with the shared fixture and inherited protection on MinIO. Update successful fixtures to serve real inventory responses. Check operation-specific diagnostics, redaction and unchanged settings with `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.

## 2. Explain failed tests

- [ ] 2.1 Translate the neutral S3 message in seven dictionaries. Separate diagnostics. Replace Info with the visible Backup lock hint and warning. Check both alerts, warning after clearing days and blocked draft until retest. Run `pnpm --dir frontend test src/pages/storages/ui/StorageComponent.test.tsx src/features/edit-storage src/shared/i18n/dictionaries.test.ts`, `pnpm --dir frontend test:browser --project=ui`, `mise run frontend:lint` and `pnpm --dir frontend build`.

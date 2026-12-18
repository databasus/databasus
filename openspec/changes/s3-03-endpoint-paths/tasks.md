# Tasks

## 1. Sign path-style requests

- [ ] 1.1 Document implicit HTTPS, endpoint syntax, rejection and credential reuse on `S3StorageSettings.s3Endpoint` in backend/api/openapi.yaml. Specify HTTP 400 `invalid_request` on `settings.s3Endpoint` for invalid create, update and draft test requests. A saved test retains HTTP 200 with `isConnected=false`. Run `mise run generate-api` before implementation and verify with `mise run backend:lint`.
- [ ] 1.2 Reproduce the path rejection with a TLS gateway verifying request signatures independently. Include Supabase replies and another hostname. Confirm failure with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.3 Extend the existing client setup with shared parsing, gateway signing and region caching by full endpoint and bucket. Route both direct requests through the same transport. Verify the gateway and existing host-only cases in tests.md with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.4 Extend the logical copy redaction journey to a refusing HTTPS gateway. Check persisted errors, API responses and logs with `go -C backend test -count=1 ./internal/modules/backups -run ^TestLogicalBackupCopyErrorRedaction$`.

## 2. Isolate destinations

- [ ] 2.1 Bind the cleanup checkpoint to the full destination. Extend the settings and restart scenarios in tests.md. Document the configuration break and recovery in docs/architecture.md. Run `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage|TestChangeResourceAddress|TestUpdateStorageSecrets|TestStorageSecretsLifecycle|TestCreateStorage'` and `mise run backend:lint`.
- [ ] 2.2 Share localized endpoint guidance across both views and all seven dictionaries. Verify the correction journeys in tests.md with `pnpm --dir frontend test src/entities/storages/api/storageApi.test.ts src/pages/storages/ui/StorageComponent.test.tsx src/features/edit-storage src/shared/i18n/dictionaries.test.ts`, `pnpm --dir frontend test:browser --project=ui`, `mise run frontend:lint` and `pnpm --dir frontend build`.

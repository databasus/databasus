# Tasks

## 1. Correct S3 settings

- [ ] 1.1 Preserve validated field names in shared API errors. Classify endpoint and region failures in the storage entity. Validate S3 drafts immediately and guard test and save errors by settings revision. Block tests and saves while invalid. Localize field corrections, saved test guidance by role and rename errors in all seven dictionaries. Verify the correction journeys in tests.md with `pnpm --dir frontend test src/shared/api/apiClient.test.ts src/entities/storages/api/storageApi.test.ts src/features/edit-storage src/shared/i18n/dictionaries.test.ts`, `pnpm --dir frontend test:browser --project=ui`, `mise run frontend:lint` and `pnpm --dir frontend build`.

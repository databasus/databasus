# Tasks

## 1. Correct S3 settings

- [x] 1.1 Validate S3 drafts on open and on every edit. Block tests and saves while invalid. Localize endpoint and region corrections in all seven dictionaries. Verify the correction journeys in tests.md with `pnpm --dir frontend test src/features/edit-storage src/pages/storages/ui/StorageComponent.test.tsx src/shared/i18n/dictionaries.test.ts`, `pnpm --dir frontend test:browser --project=ui`, `mise run frontend:lint` and `pnpm --dir frontend build`.

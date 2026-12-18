# Tasks

## 1. Saved settings

- [ ] 1.1 Classify name errors in the storage adapter. Localize role and name guidance. Handle saved test results and rename cancellation. Run `pnpm --dir frontend test src/entities/storages/api/storageApi.test.ts src/shared/i18n/dictionaries.test.ts src/pages/storages/ui src/app/ui/RequestLifecycle.test.tsx src/app/ui/WorkspaceResources.test.tsx`, `pnpm --dir frontend test:browser --project=ui` and `mise run frontend:lint`.
- [ ] 1.2 Verify saved authentication with a reachable S3 service using `mise run backend:test-upgrade` and `mise run backend:lint`.

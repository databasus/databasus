# Tasks

## 1. Record setup progress on database creation

- [x] 1.1 In `TestCompleteOnboardingStep`, verify that failed creation leaves all steps pending and adding a database in another workspace completes only `SETUP_CHOICE`, even after deletion. Check the pending steps before and after creation with an acknowledged key. Subscribe to database creation in the same transaction. Before and after the fix run `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^(TestCompleteOnboardingStep|TestCreateMasterKeyExport|TestCreateDatabase)$' ./internal/modules/instancebackups ./internal/modules/databases`.
- [x] 1.2 Use four steps in the existing language-to-key test and check numbering and submitted steps. Run `pnpm --dir frontend test src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.test.tsx`, `mise run frontend:lint` and `pnpm --dir frontend build`.

## 2. Cover existing installations

- [x] 2.1 Add the forward data migration with Goose. Extend `TestSetupChoiceMigration` to start after the previous choice migration, including an installation with a later database, a completed choice and storage alone. Preserve other progress and key acknowledgment. Verify with `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^TestSetupChoiceMigration$' ./migrations` and `mise run test-group upgrade`.

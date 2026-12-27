# Tasks

## 1. Record setup progress on database creation

- [ ] 1.1 Reproduce the pending choice in `TestCompleteOnboardingStep` with a database created through the API outside the owner's workspace. Cover unsuccessful creation, deletion of the last database and the unchanged key on a second download before acknowledgment. In the existing upgrade case with an acknowledged key and no database, retain the pre-create assertion that `SETUP_CHOICE` is pending. After creation expect exactly `LANGUAGE`, `SERVER_LOSS`, `CLOUD_LOSS`. Leave the deletion branch unchanged. Wire the creation event to record only the choice in the same transaction. Run `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^(TestCompleteOnboardingStep|TestCreateMasterKeyExport|TestCreateDatabase)$' ./internal/modules/instancebackups ./internal/modules/databases` before and after the fix.
- [ ] 1.2 Clarify the automatic choice in the user contract, regenerate with `mise run generate-api` and run `mise run backend:lint`. Extend the existing onboarding screen test to follow the four-step list from language to key. Check numbering, no choice submission and the owner's confirmation with `pnpm --dir frontend test src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.test.tsx`, `mise run frontend:lint` and `pnpm --dir frontend build`.

## 2. Cover existing installations

- [ ] 2.1 Add the forward data migration with Goose. Extend `TestSetupChoiceMigration` to start after the previous choice migration, including an installation with a later database, a completed choice and storage alone. Preserve other progress and key acknowledgment. Verify with `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^TestSetupChoiceMigration$' ./migrations` and `mise run test-group upgrade`.

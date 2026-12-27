# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| First visit after API setup | `TestCompleteOnboardingStep`, `TestCreateMasterKeyExport`, `MasterKeyOnboardingPage.test.tsx` | Create a database in another workspace before sign-in. Compare two authorized key downloads without printing the key. Verify only the choice disappears, the UI advances from language to key at step 2 of 4 and explicit owner confirmation is still required. Preserve empty-installation order, recovery choice, access restrictions and confirmation codes. |
| Database creation transaction and event wiring | `TestCreateDatabase`, `TestCompleteOnboardingStep` | A failed first creation must leave the choice pending. A successful one must persist progress even after deletion. Existing database creation checks catch a subscriber that prevents valid saves. |
| First database after upgrade with an acknowledged key | `TestCompleteOnboardingStep` | In the existing no-database branch, assert that the choice is pending before API creation and that only `LANGUAGE`, `SERVER_LOSS`, `CLOUD_LOSS` remain afterward. This catches accidental loss of the key acknowledgment. Keep the existing deletion branch and its expectation unchanged. |
| Upgrade with existing data | `TestSetupChoiceMigration`, `upgrade` | Exercise a database created after the original migration and preserve previous progress for a completed choice or a storage-only instance. The release upgrade checks pending steps after the new migration. |
| Progress saved in an instance backup | `TestRecoveryCycle` | Its source creates databases before explicitly completing the choice. Repeating completion must stay safe and the recovered installation must retain the recorded steps. |
| User API description and generated clients | Backend and frontend lint in task 1.2, plus the API and screen tests above | The step list changes in the documented case. Existing clients must consume the same enum and ordered response. |

## Not selected

- No engine-specific code changes. The creation test uses its existing PostgreSQL 16 fixture; the subscriber runs after validation for every engine. No version matrix exercises another branch.
- The screen test uses the real onboarding page with typed HTTP responses. The server tests cover the source of the list. Browser recovery on a fresh target still starts with no databases. The recovery dialog, story animations and Desktop startup are unchanged.
- No test for an internal event handler in isolation. The API scenario exercises the real transaction and subscription. No changes to review hooks in this part.

## Selection

```tests
backend ./internal/modules/instancebackups -run ^(TestCompleteOnboardingStep|TestCreateMasterKeyExport)$
backend ./internal/modules/databases -run ^TestCreateDatabase$
backend ./migrations -run ^TestSetupChoiceMigration$
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
frontend src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.test.tsx
suite upgrade
```

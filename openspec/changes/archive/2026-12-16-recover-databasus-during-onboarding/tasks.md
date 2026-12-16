## 1. Onboarding

- [x] 1.1 Add the step to the contract, generated clients, progress and upgrade migration. Verify with `TestCompleteOnboardingStep`, `TestSetupChoiceMigration` and `mise run backend:test-upgrade`.
- [x] 1.2 Share the settings dialog, add the localized choice and update registration. Check `pnpm --dir frontend test src/pages/master-key-onboarding src/features/instance-recovery`, `pnpm --dir frontend test:browser --project=ui` and `mise run e2e:browser`.

## 2. Storage and FAQ

- [x] 2.1 Pass the encrypted size to the S3 writer and reuse multipart upload. Verify both layouts with `TestSaveFile` and recover a direct MinIO download in `TestRecoveryCycle`.
- [x] 2.2 Illustrate S3 and settings, explain recovery and show join commands in seven languages. Run `pnpm --dir website lint`, `pnpm --dir website build` and check exported pages with Playwright at 320 and 1280 pixels.

# Proposal

## Why

Editors need to catch invalid addresses before submitting a draft.

## What Changes

- Validate drafts immediately and prevent unsafe tests and saves.
- Show field corrections in seven languages.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Localized endpoint correction.

## Impact

Change baseline: b06e7b7b8bb6dd3c716c5fe513947f3fc68d12fe

Owned paths:
- frontend/browser/scenarios/storageProviderDetails.spec.ts
- frontend/src/features/edit-storage/lib/getS3AddressError.ts
- frontend/src/features/edit-storage/lib/isStorageSettingsFilled.ts
- frontend/src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx
- frontend/src/features/edit-storage/ui/edit/storages/EditS3StorageComponent.tsx
- frontend/src/shared/i18n/locales/en.ts
- frontend/src/shared/i18n/locales/es.ts
- frontend/src/shared/i18n/locales/fr.ts
- frontend/src/shared/i18n/locales/id.ts
- frontend/src/shared/i18n/locales/pt.ts
- frontend/src/shared/i18n/locales/ru.ts
- frontend/src/shared/i18n/locales/zh.ts

Part 03.05 requires the endpoint and region rules from s3-03-04-endpoint-validation. Follow frontend/AGENTS.md. The change adds 70 UI, 67 translation and 236 test lines. It removes 53 test lines for a net increase of 320 lines.

Size rationale: The tests share field entry and saved storage fixtures. One scenario checks restoration of an invalid address. One table checks both key entry orders and the exact test and save requests for each correction. Further cuts would lose scoped IPv6, AWS label boundaries, live translation or browser checks of focus and wrapping.

**Out of scope**

- Changes to API error handling, new providers, server changes and automatic URL repair.

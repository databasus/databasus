# Proposal

## Why

S3 connection tests leave two files on unversioned storage. A successful read can hide missing permissions to list or delete expired backups.

## What Changes

- **BREAKING** Saved and draft S3 tests require confirmed removal of both probes or verified active Object Lock on both versions, including inherited retention. Two verified locks suffice without listing.
- **BREAKING** Replace separate flat test keys with `single` and `multipart` under one fresh `connection-test-{uuid}/` prefix. Check versioning once before the key deletes and inspect both delete responses. Require one complete, empty page under that prefix after deletion. Reject mixed version evidence. Remove the owner token and replacement checks. A same-content overwrite of an unversioned key can pass readback and be deleted.
- Share retention reads and parsing across writes, probes and cleanup. Keep each caller's protection rules.
- Return a short, safe cleanup reason in `error`. Change only the shared failure prefix in all seven translations so a failed storage test no longer implies the storage was unreachable.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` defines safe probe removal and verification.
- `storages` uses that evidence to decide whether the S3 test passes and reports generic test failures consistently across providers.

## Impact

Change baseline: 784225f4b1cf340b9c9bdbbef30c642af34f93cf

Owned paths:
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe_test.go
- backend/internal/modules/storages/internal/providers/s3/errors.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inspection.go
- backend/internal/modules/storages/internal/providers/s3/inventory.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan.go
- backend/internal/modules/storages/internal/providers/s3/multipart_upload.go
- backend/internal/modules/storages/internal/providers/s3/object_lock.go
- backend/internal/modules/storages/internal/providers/s3/probe_cleanup.go
- backend/internal/modules/storages/internal/providers/s3/probe_diagnostic.go
- backend/internal/modules/storages/internal/providers/s3/upload.go
- backend/internal/modules/storages/internal/providers/s3/version_protection.go
- backend/internal/modules/storages/internal/storage/test_result.go
- backend/internal/modules/storages/s3_class_test.go
- backend/internal/modules/storages/s3_compliance_test.go
- docs/architecture.md
- frontend/src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx
- frontend/src/pages/storages/ui/StorageComponent.test.tsx
- frontend/src/shared/i18n/locales/en.ts
- frontend/src/shared/i18n/locales/es.ts
- frontend/src/shared/i18n/locales/fr.ts
- frontend/src/shared/i18n/locales/id.ts
- frontend/src/shared/i18n/locales/pt.ts
- frontend/src/shared/i18n/locales/ru.ts
- frontend/src/shared/i18n/locales/zh.ts

Requires 01–03, 04-01 and 04-02 in order. Callers with write and read access alone can now see a failed test. Response fields and provider signatures stay unchanged.

The implementation adds 196 backend lines, 7 translations, 294 lines of tests and fixtures, and 2 guide lines.

Size rationale: the test shares deletion, retention, page validation and the S3 test bucket. One concurrent scenario covers isolation. It skips preliminary and unfinished upload listings and rejects mixed version evidence. API tests check safe errors and MinIO verifies actual removal and protection. Cutting either would leave those outcomes unverified.

Follow root, `backend/AGENTS.md` and `frontend/AGENTS.md`.

**Out of scope**

- Listing unfinished uploads after successful completion, testing lock enforcement, Save API changes, extra probes, changes to backup formats, retention policy, stored deadlines or deletion rules. Independent provider checks belong to 06.
- Frontend logic, layout, Backup lock guidance and new frontend tests.

# Proposal

## Why

In #988 a bucket-scoped Backblaze key can delete versions but cannot inspect Object Lock. Manual deletion and retention block ordinary backups on any S3 service with this permission split.

## What Changes

- Allow deletion attempts when S3 explicitly denies or lacks protection reads and Databasus requested no lock at upload.
- **BREAKING** An unreadable external lock can now leave files behind after catalog removal. Restore access and already deleted parts cannot be recovered by cleanup retries.
- Require a real restricted B2 cycle alongside both existing B2 checks.

## Capabilities

### New Capabilities

### Modified Capabilities

- `backup-deletion-protection` covers catalog decisions.
- `logical-backups` and `physical-backups/operations` apply the same protection decision to copies and chains.
- `databasus-backups` applies the decision separately to each expired archive copy.
- `storage-file-cleanup` defines the shared exception for policy reads.
- `storages` aligns inherited protection with deletion.
- `managed-object-storage-tests` exercises restricted credentials.
- `ci-pipeline` requires the additional result on both architectures.

## Impact

Change baseline: e949e31b08d206efed0e398cb47dfc4aff9b475b
Size rationale: Reusing the validated inventory removed a separate B2 scan. The remaining coverage checks raw denials, readable protection, the persisted lock request after restart and CI isolation. Cutting any of these would leave a distinct failure untested. All seven README copies need the restore warning.

Owned paths:
- .github/workflows/ci-release.yml
- README.md
- assets/readme/README.es.md
- assets/readme/README.fr.md
- assets/readme/README.id.md
- assets/readme/README.pt.md
- assets/readme/README.ru.md
- assets/readme/README.zh.md
- backend/internal/app/apptest/storage_inspections.go
- backend/internal/modules/backups/logical_backup_delete_test.go
- backend/internal/modules/backups/logical_backup_retention_test.go
- backend/internal/modules/instancebackups/backup_retention_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_test.go
- backend/internal/modules/storages/internal/providers/object_storage_clients_test.go
- backend/internal/modules/storages/internal/providers/object_storage_file_cycle_test.go
- backend/internal/modules/storages/internal/providers/object_storage_gateway_test.go
- backend/internal/modules/storages/internal/providers/object_storage_run_test.go
- backend/internal/modules/storages/internal/providers/object_storage_settings_test.go
- backend/internal/modules/storages/internal/providers/object_storage_target_test.go
- backend/internal/modules/storages/internal/providers/providertest/cloud.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/errors.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inspection.go
- backend/internal/modules/storages/internal/providers/s3/inventory.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan_test.go
- backend/internal/modules/storages/internal/providers/s3/version_protection.go
- backend/internal/modules/storages/s3_compliance_test.go
- docs/glossary.md
- docs/testing.md
- openspec/changes/allow-s3-deletion-without-lock-read-access/proposal.md
- openspec/changes/allow-s3-deletion-without-lock-read-access/tasks.md
- scripts/ci/tests/neon_secret_test.py

Under AGENTS.md and backend/AGENTS.md, estimate 240 handwritten lines across S3 and its callers (55), extensions to existing regression tests (105), cloud checks (55), CI and guidance (25). Required cloud runs need five additional settings. API, schema, dependencies, UI and retry behavior stay unchanged. The deletion rule applies to all S3 providers.

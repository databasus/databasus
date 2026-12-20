# Proposal

## Why

After 04-01, R2 can pass a connection check while backup cleanup still stalls. R2 rejects the versioning query Databasus normally uses before deletion.

## What Changes

- Use ordinary S3 cleanup and existing retries for native lock refusals on verified R2 buckets.
- Share settings checks and individual test object removal across targets. Verify stored files before deletion and run the cycle on real R2 when configured.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` — Safe removal.
- `managed-object-storage-tests` — Verify the full lifecycle independently.

## Impact

Change baseline: 2ef5e4b1ac74e05a0bdbb1e4401fd71ae8376de0

Requires `s3-04-01-probe-verification`. Verify with Docker and a dedicated R2 bucket. Estimate 465 lines across the provider and file store (120), local cases (110), shared cycle and R2 tests (220) and guides and examples (15).

Size rationale: Reuse S3 inventory and retries, Neon settings checks and one sequential teardown. Local cases must reproduce settings edits, ambiguous deletes and lock refusals. Only the live cycle proves R2 accepts the requests and removes the files.

Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- Probe verification (04-01), new providers, provisioning, emulation, versioned R2 test buckets, lock bypass, diagnostics (05), Supabase (06) and release CI (07).

Owned paths:
- .env.example
- backend/internal/modules/storages/internal/files/deletion_check.go
- backend/internal/modules/storages/internal/files/deletion_job.go
- backend/internal/modules/storages/internal/files/file_destination_repository.go
- backend/internal/modules/storages/internal/providers/key_redactor_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_settings_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_test.go
- backend/internal/modules/storages/internal/providers/object_storage_file_cycle_test.go
- backend/internal/modules/storages/internal/providers/object_storage_run_test.go
- backend/internal/modules/storages/internal/providers/object_storage_target_test.go
- backend/internal/modules/storages/internal/providers/provider.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/deletion_checkpoint.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inspection.go
- backend/internal/modules/storages/internal/providers/s3/inventory.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan.go
- backend/internal/modules/storages/internal/providers/s3/upload.go
- backend/internal/modules/storages/s3_compliance_test.go
- docs/architecture.md
- docs/testing.md
- openspec/changes/s3-04-02-r2-compatibility/proposal.md
- openspec/changes/s3-04-02-r2-compatibility/tasks.md
- openspec/changes/s3-04-02-r2-compatibility/tests.md

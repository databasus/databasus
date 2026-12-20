# Proposal

## Why

A successful cleanup can conceal a failed deletion. A visible object list alone can conceal older versions and delete markers.

## What Changes

- Require an independently verified file cycle across nine targets. Preserve overlapping prefixes and stop before writing to an unsafe bucket.
- **BREAKING** Replace per-service flags with `TEST_IS_CLOUD_S3_REQUIRED`, and require distinct AWS versioned and plain buckets. Delete both legacy flag readers.
- Remove timestamp-based Neon storage cleanup. Interrupted runs require manual recovery.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` defines ordinary cycles, configuration, ownership and inventory guarantees.

## Impact

Follow AGENTS.md and backend/AGENTS.md. Part 06.02 requires the clients and provider behavior from 06.01. The original cycle and fixtures used 493 additions. The approved follow-up refactor brings the total to 606 additions against the same baseline while reducing test support across the four changes. The exception covers only this follow-up.

Behavior-preserving refactor: yes

**Out of scope**

Protection and gateway failures follow in 06.03. Release CI follows in 06.04. Roll out the flag, new test names and release workflow together. Automatic cloud deletion of test data after retention ends is outside all four parts.

Size rationale: Reuse the previous file cycle and its final inventory. Replace the duplicate MinIO run and sweep fixtures with overlapping runs. Losing further fixtures would leave probes or hidden versions unchecked.

Change baseline: f0290b85fd8878331ded0e8be553f8f00b93cc13

Owned paths:
- backend/internal/modules/storages/internal/providers/key_redactor_test.go
- backend/internal/modules/storages/internal/providers/providertest/cancel_after_reader.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
- backend/internal/modules/storages/internal/providers/s3/upload_test.go
- backend/internal/modules/storages/internal/providers/garage_object_storage_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_settings_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_test.go
- backend/internal/modules/storages/internal/providers/object_storage_file_cycle_test.go
- backend/internal/modules/storages/internal/providers/object_storage_inventory_test.go
- backend/internal/modules/storages/internal/providers/object_storage_run_test.go
- backend/internal/modules/storages/internal/providers/object_storage_settings_test.go
- backend/internal/modules/storages/internal/providers/object_storage_target_test.go
- openspec/changes/s3-06-02-cloud-cycles/.openspec.yaml
- openspec/changes/s3-06-02-cloud-cycles/design.md
- openspec/changes/s3-06-02-cloud-cycles/proposal.md
- openspec/changes/s3-06-02-cloud-cycles/specs/managed-object-storage-tests/spec.md
- openspec/changes/s3-06-02-cloud-cycles/tasks.md
- openspec/changes/s3-06-02-cloud-cycles/tests.md

# Proposal

## Why

A successful unversioned batch can return internal version IDs. Issue #987 then waits for a version listing the service cannot provide.

## What Changes

- Use individual deletes on confirmed unversioned S3, including unfamiliar services. Verify absence and retain evidence of every uncertain outcome.
- Separate ordinary deletes from version batches. Keep per-key recovery records small even for backups with thousands of parts.
- Document upgrade handling for outstanding work. Keep version-aware batches and protection checks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` — Ordinary deletion and recovery across interrupted attempts.

## Impact

Change baseline: e93e482634cbe2b1aa11d10f9d0b8fddb3f93b34

Apply in order 01 → 02 → 03 → 04 → 05 → 06. The gateway client in 03 supplies the endpoint checks for 04. Include the offline #987 regression before the fix. Build and verify with the current S3 fixtures and MinIO. Estimate 140 provider, 210 test and 15 guide lines.

Size rationale: Removed the separate batch server and reused the worker and checkpoint schema. Provider tests alone cannot verify persisted progress after a lost response or bounded records across a thousand deletes.

Follow root and `backend/AGENTS.md`. No breaking changes.

Owned paths:
- backend/internal/app/apptest/storage_deletion_hold.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/provider_test.go
- backend/internal/modules/storages/s3_cleanup_retry_test.go
- docs/architecture.md

**Out of scope**

- Changing probe behavior, forcing queue completion, relaxing version evidence or adding storage types.

# Proposal

## Why

The simulation from 01 can drift from Garage 2.6.0. The real server can exercise issue #987 through the same S3 calls used for backups.

## What Changes

- Make disposable Garage 2.6.0 the sole compatibility check for that release in the required provider group.
- Delete the paired-ID simulation once the real cycle passes. Keep general S3 failure, queue recovery and older Garage checks.
- Verify both image platforms and the complete local file cycle.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — Required local Garage coverage for the ordinary S3 lifecycle.

## Impact

Change baseline: ecb0cc4ed46d74be1022c317dbaf26b0b26a5060

Owned paths:
- backend/internal/lib/testimages/images.json
- backend/internal/lib/testcontainers/garage.go
- backend/internal/modules/storages/internal/providers/garage_object_storage_test.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/provider_test.go
- backend/internal/modules/storages/s3_cleanup_retry_test.go

Requires 01 and Docker for verification. Estimate 135 container and cycle lines and 20 shared test lines. No production changes.

Follow root and `backend/AGENTS.md`. No breaking changes.

**Out of scope**

- New Garage detection, hosted credentials and changes to Neon.

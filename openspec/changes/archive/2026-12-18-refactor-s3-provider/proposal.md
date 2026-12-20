# Proposal

## Why

Four S3 checks can miss regressions in cleanup, retries or byte order. Before adding endpoint and probe scenarios, simplify the 1,862-line test file and separate inspection from destructive operations.

## What Changes

- Strengthen those checks first. Consolidate fixtures and group tests by operation.
- Separate file layout from individual uploads, keep retries with their safety rules and isolate probe diagnostics.
- Give deletion preflight access only to the inventory and protection checks it already shares with cleanup. Keep checkpoint recovery explicit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The existing `storages`, `storage-file-cleanup` and `managed-object-storage-tests` requirements apply unchanged.

## Impact

Behavior-preserving refactor: yes

Change baseline: 72f091e4129ff4c5d9f714e8ac2843f10bc64722

Owned paths:
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
- backend/internal/modules/storages/internal/providers/s3/chunked_manifest.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe_test.go
- backend/internal/modules/storages/internal/providers/s3/deletion_checkpoint.go
- backend/internal/modules/storages/internal/providers/s3/download.go
- backend/internal/modules/storages/internal/providers/s3/download_test.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inventory.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan_test.go
- backend/internal/modules/storages/internal/providers/s3/inventory_verification.go
- backend/internal/modules/storages/internal/providers/s3/multipart_upload.go
- backend/internal/modules/storages/internal/providers/s3/object_lock.go
- backend/internal/modules/storages/internal/providers/s3/probe_diagnostic.go
- backend/internal/modules/storages/internal/providers/s3/provider_test.go
- backend/internal/modules/storages/internal/providers/s3/storage_class_test.go
- backend/internal/modules/storages/internal/providers/s3/transport_test.go
- backend/internal/modules/storages/internal/providers/s3/upload.go
- backend/internal/modules/storages/internal/providers/s3/upload_retry.go
- backend/internal/modules/storages/internal/providers/s3/upload_retry_test.go
- backend/internal/modules/storages/internal/providers/s3/upload_test.go
- backend/internal/modules/storages/internal/providers/s3/version_protection.go

After S3 02 and before 03. Follow root `AGENTS.md` and `backend/AGENTS.md`. Verification needs Docker for MinIO and Garage.

Estimate 750 implementation and 1,650 test lines added or replaced in the S3 package. About 2,300 of those move or rewrite existing lines and 100 add checks or private operations. Remove duplication before splitting files. Compare implementation and test support separately against the starting revision.

**Out of scope**

- API, settings, dependencies, storage format, checkpoint schema and behavior changes, including stricter manifest validation.
- Endpoint handling, compatibility exceptions, cleanup reporting and hosted jobs planned in S3 03–06.

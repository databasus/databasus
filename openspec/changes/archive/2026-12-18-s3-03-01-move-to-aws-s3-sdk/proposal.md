# Proposal

## Why

minio-go rejects base paths. Move existing S3 operations to AWS SDK for Go v2 before enabling gateways so the SDK signs the final URL once.

## What Changes

- Replace the production S3 client and remove workarounds specific to minio-go. Keep stored settings, HTTP responses, permissions, object formats, retries and cleanup guarantees unchanged.
- Keep MinIO and Garage as test servers and minio-go as an independent test reader.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This refactor preserves the storage contract.

## Impact

Change baseline: 812102a08243f441ee9240cd9ec7cb9c801a628e

Owned paths:
- backend/go.mod
- backend/go.sum
- backend/internal/modules/backups/physicalapitests/walstreaming/storage_write_incident_linux_test.go
- backend/internal/modules/storages/internal/providers/garage_object_storage_test.go
- backend/internal/modules/storages/internal/providers/neon_object_storage_test.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
- backend/internal/modules/storages/internal/providers/s3/chunked_manifest.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe.go
- backend/internal/modules/storages/internal/providers/s3/deletion_checkpoint.go
- backend/internal/modules/storages/internal/providers/s3/download.go
- backend/internal/modules/storages/internal/providers/s3/download_test.go
- backend/internal/modules/storages/internal/providers/s3/errors.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inspection.go
- backend/internal/modules/storages/internal/providers/s3/inventory.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan.go
- backend/internal/modules/storages/internal/providers/s3/multipart_upload.go
- backend/internal/modules/storages/internal/providers/s3/object_lock.go
- backend/internal/modules/storages/internal/providers/s3/probe_diagnostic.go
- backend/internal/modules/storages/internal/providers/s3/reassembling_reader.go
- backend/internal/modules/storages/internal/providers/s3/reassembling_reader_test.go
- backend/internal/modules/storages/internal/providers/s3/region.go
- backend/internal/modules/storages/internal/providers/s3/region_test.go
- backend/internal/modules/storages/internal/providers/s3/response.go
- backend/internal/modules/storages/internal/providers/s3/retryable_error.go
- backend/internal/modules/storages/internal/providers/s3/transport.go
- backend/internal/modules/storages/internal/providers/s3/upload.go
- backend/internal/modules/storages/internal/providers/s3/upload_retry_test.go
- backend/internal/modules/storages/internal/providers/s3/upload_test.go
- backend/internal/modules/storages/internal/providers/s3/version_protection.go
- backend/internal/modules/storages/s3_compliance_test.go
- openspec/changes/s3-03-01-move-to-aws-s3-sdk/design.md
- openspec/changes/s3-03-01-move-to-aws-s3-sdk/proposal.md
- openspec/changes/s3-03-01-move-to-aws-s3-sdk/tasks.md
- openspec/changes/s3-03-01-move-to-aws-s3-sdk/tests.md

Behavior-preserving refactor: yes

The user approved exceeding 500 handwritten lines for this refactor, including removal of minio-go workarounds.

Part 03.01 follows S3 02 and precedes 03.02 response safety. Follow backend/AGENTS.md and docs/how-to-upgrade-deps.md. Estimate 850 provider and 450 test and fixture additions across the shared client, transfers, probes and cleanup.

Size rationale: reuse storage orchestration, object layout, checkpoints and integration fixtures. The 15 production files importing minio-go share client and response types. Switching them together avoids two production clients and makes compatibility verifiable end to end.

**Out of scope**

- New endpoint syntax, validation, UI, cloud providers, changed error policy, data migration and a runtime SDK switch.

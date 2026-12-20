# Proposal

## Why

Real buckets returned different evidence for unset protection and final multipart pages. R2 and UpCloud also exhausted a ten-second connection check. We need reliable inspection before running the shared file cycle.

## What Changes

- Accept verified B2 evidence of a single unset policy and distinguish active retention and native lock refusals.
- Give the S3 connection check 30 seconds for its two probes and normal cleanup. Keep separate limits for abort and failure cleanup.
- Validate cloud destinations and construct separate inspection and removal clients. Preserve gateway paths, validate listing pages and cap retries on safe reads.
- **BREAKING** Replace the R2 restart test flag with `TEST_IS_CLOUD_S3_REQUIRED`. Add commented examples for all six services.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` limits independent cloud retries.
- `storage-file-cleanup` recognizes the verified B2 response for an unset version policy.

## Impact

Follow AGENTS.md and backend/AGENTS.md. Part 06.01 follows both 05 fixes. Allow 500 additions for provider compatibility, regression cases and independent clients.

**Out of scope**

The ordinary cycle and all-cloud flag migration continue in 06.02. Production upload retry rules stay unchanged. Automatic cloud deletion of test data after retention ends is outside all four parts.

Size rationale: Reuse the SDK retry policy, existing transport and TLS fixtures. Keeping one client for both reads and cleanup would also replay uncertain deletions.

Change baseline: f0290b85fd8878331ded0e8be553f8f00b93cc13

Owned paths:
- .env.example
- backend/internal/modules/storages/internal/providers/object_storage_clients_test.go
- backend/internal/modules/storages/internal/providers/providertest/cloud.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/errors.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inspection.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan_test.go
- backend/internal/modules/storages/internal/providers/s3/version_protection.go
- backend/internal/modules/storages/s3_compliance_test.go
- openspec/changes/s3-06-01-cloud-compatibility/.openspec.yaml
- openspec/changes/s3-06-01-cloud-compatibility/design.md
- openspec/changes/s3-06-01-cloud-compatibility/proposal.md
- openspec/changes/s3-06-01-cloud-compatibility/specs/managed-object-storage-tests/spec.md
- openspec/changes/s3-06-01-cloud-compatibility/specs/storage-file-cleanup/spec.md
- openspec/changes/s3-06-01-cloud-compatibility/tasks.md
- openspec/changes/s3-06-01-cloud-compatibility/tests.md

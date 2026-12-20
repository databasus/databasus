# Proposal

## Why

Supabase Storage exposes S3 below `/storage/v1/s3`. The AWS SDK can sign that destination directly.

## What Changes

- Allow fixed base paths on HTTP and HTTPS endpoints with path-style addressing for every storage operation. Default to HTTPS when the scheme is omitted.
- Keep region selection, credentials and cleanup bound to the intended destination.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — S3 endpoint paths and destination isolation.

## Impact

Change baseline: 534d1be0f6fdefa93b5d50be31d4fa2315794396

Owned paths:
- backend/internal/lib/testcontainers/minio.go
- backend/internal/modules/storages/internal/providers/providertest/s3_gateway.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe_test.go
- backend/internal/modules/storages/internal/providers/s3/deletion_checkpoint.go
- backend/internal/modules/storages/internal/providers/s3/destination.go
- backend/internal/modules/storages/internal/providers/s3/download_test.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inventory.go
- backend/internal/modules/storages/internal/providers/s3/inventory_scan.go
- backend/internal/modules/storages/internal/providers/s3/region_test.go
- backend/internal/modules/storages/internal/providers/s3/transport.go
- backend/internal/modules/storages/s3_class_test.go
- backend/internal/modules/storages/s3_gateway_test.go

Part 03.03 requires 03.01 and 03.02. Follow backend/AGENTS.md. The patch adds 60 provider lines and 440 lines of tests and fixtures.

Size rationale: the region and transfer cases also check HTTP and HTTPS proxies. Two MinIO instances authenticate different key pairs on one proxy. A shared TLS gateway verifies signed transfers and both API probes. Its bucket listings let us verify actual removal after interrupted reads and writes. The worker tests need separate restarts to catch requests before discovery for both a changed file destination and a changed checkpoint. Ship with 03.04–03.06 before S3 04.

**Out of scope**

- Custom signing, a second production client, provider-specific routing, native Supabase APIs and the legacy endpoint correction UI.

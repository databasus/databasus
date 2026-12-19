# Proposal

## Why

Garage 2.6.0 returns bytes without a version header when asked for the uploaded ID. Cloudflare R2 can reject that read with 501. Both can still prove that Databasus read its own write.

## What Changes

- Verify each ordinary and multipart probe by content and ownership on any S3 endpoint.
- Require an exact immutable version for requested protection and probe removal.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` determines which reads prove connectivity.
- `storage-file-cleanup` limits deletion to verified versions.

## Impact

Change baseline: f83408c5d979a93dd892654003999cc4d002a1f2

Owned paths:
- backend/internal/modules/storages/internal/providers/s3/connection_probe.go
- backend/internal/modules/storages/internal/providers/s3/connection_probe_test.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/probe_diagnostic.go
- backend/internal/modules/storages/s3_class_test.go

Requires 01–03. 356 added lines across the S3 provider (108) and tests (248). Verify with local S3 cases, MinIO and Garage. Follow root and backend/AGENTS.md. No breaking changes.

Size rationale: Both uploads share one verifier. The shared bucket replaces the separate diagnostic server. A single test table covers both upload orders, corrupt fallback reads and refusal diagnostics. The remaining cases distinguish malformed responses from unsupported reads and verify the removal key and version even after a later failure. Cutting these checks could hide deletion of an unconfirmed probe.

**Out of scope**

- Backup deletion and live R2 verification (04-02), diagnostics (05), UI, release CI and new providers.

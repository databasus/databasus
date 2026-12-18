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

Requires 01–03. Estimate 190 lines across the S3 provider (70) and tests (120). Verify with local S3 cases, MinIO and Garage. Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- Backup deletion and live R2 verification (04-02), diagnostics (05), UI, release CI and new providers.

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

Part 03.03 requires 03.01 and 03.02. Follow backend/AGENTS.md. Estimate 80 provider and 270 test lines.

Size rationale: reuse SDK signing, the region cache, existing MinIO fixtures and the failure cases from 03.02. Gateway tests must verify signed paths and bucket routing. Restart tests must catch requests sent to a different destination before cleanup. Ship with 03.04–03.06 before S3 04.

**Out of scope**

- Custom signing, a second production client, provider-specific routing, native Supabase APIs and the legacy endpoint correction UI.

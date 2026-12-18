# Proposal

## Why

Cloudflare R2 can return a version ID on upload and reject reads by that ID. Its S3 API also lacks the versioning check Databasus normally uses before deleting backups.

## What Changes

- Verify each S3 probe by content and ownership when version reads are unavailable.
- Use ordinary S3 cleanup on verified R2 buckets. Retry native lock refusals.
- Check stored files before deletion in the shared cycle and run it on real R2 when configured.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Probe verification.
- `storage-file-cleanup` — Safe removal.
- `managed-object-storage-tests` — Independent evidence of both outcomes.

## Impact

Requires 01–03. Estimate 250 handwritten lines across the S3 provider (70), local cases (80), shared cycle and R2 tests (85) and guides and examples (15). Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- New providers, provisioning, emulation, versioned R2 test buckets, lock bypass, diagnostics (05), Supabase (06) and release CI (07).

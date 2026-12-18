# Proposal

## Why

After 04-01, R2 can pass a connection check while backup cleanup still stalls. R2 rejects the versioning query Databasus normally uses before deletion.

## What Changes

- Use ordinary S3 cleanup and existing retries for native lock refusals on verified R2 buckets.
- Share settings checks and individual test object removal across targets. Verify stored files before deletion and run the cycle on real R2 when configured.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` — Safe removal.
- `managed-object-storage-tests` — Verify the full lifecycle independently.

## Impact

Requires `s3-04-01-probe-verification`. Verify with Docker and a dedicated R2 bucket. Estimate 465 lines across the provider and file store (120), local cases (110), shared cycle and R2 tests (220) and guides and examples (15).

Size rationale: Reuse S3 inventory and retries, Neon settings checks and one sequential teardown. Local cases must reproduce settings edits, ambiguous deletes and lock refusals. Only the live cycle proves R2 accepts the requests and removes the files.

Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- Probe verification (04-01), new providers, provisioning, emulation, versioned R2 test buckets, lock bypass, diagnostics (05), Supabase (06) and release CI (07).

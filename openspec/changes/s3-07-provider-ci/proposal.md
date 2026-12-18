# Proposal

## Why

Release CI already requires Neon and R2 after 04. Each release needs the same evidence of upload, readback and removal for MinIO, Garage and Supabase.

## What Changes

- Require exact MinIO, Garage and Supabase results alongside Neon Object Storage and R2 in the existing storage provider group on both architectures.
- Keep routine local cloud runs optional. Require a one-time Supabase development pass before making it mandatory in release CI.
- Require direct evidence of stored files and an empty run prefix. Inconclusive cleanup fails.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — One file cycle and cleanup verdict for all five services.
- `ci-pipeline` — Required release results and test credentials.

## Impact

Follow 06. Reuse the shared inventory from 04 and Supabase target from 06. Verify with Docker, local CI fixtures and a dedicated Supabase bucket. Estimate 65 provider test, 20 workflow, 90 CI test and 20 guide lines. The release gate must require the exact cycles that establish removal.

Follow root and `backend/AGENTS.md`. **BREAKING** Release CI needs the additional Supabase S3 credential set. Missing settings or inaccessible history can now block publication.

**Out of scope**

- Production changes, provisioning accounts, storing keys or relaxing deletion checks.

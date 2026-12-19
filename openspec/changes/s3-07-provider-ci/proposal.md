# Proposal

## Why

Release CI requires only Neon in the storage provider group. A release can pass without verifying R2, MinIO, Garage or Supabase.

## What Changes

- Require exact MinIO, Garage, R2 and Supabase results alongside Neon Object Storage in the existing storage provider group on both architectures.
- Keep routine local cloud runs optional. Require a one-time Supabase development pass before making it mandatory in release CI.
- Require a successful connection test without requested retention and an independently verified empty prefix before backup writes. Verify stored files and final absence independently.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — One file cycle and cleanup verdict for all five services.
- `ci-pipeline` — Required release results and test credentials.

## Impact

Start after 06 and only with working local access to its dedicated, never-versioned Supabase test bucket. Reuse the shared inventory from 04-02 and Supabase target from 06. Verify with Docker, local CI fixtures and that bucket. Estimate 45 provider test, 30 workflow, 120 CI test and 20 guide lines. The release gate must require the exact cycles that establish removal.

Follow root and `backend/AGENTS.md`. **BREAKING** Release CI needs four R2 and five Supabase secrets. Missing settings or inaccessible history can now block publication.

**Out of scope**

- Production changes, provisioning accounts, storing keys or relaxing deletion checks.

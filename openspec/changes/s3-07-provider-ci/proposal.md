# Proposal

## Why

A weekly result from 06 cannot prove that the commit being released still works with R2 and Supabase. All five S3 services need the same evidence of upload, readback and removal.

## What Changes

- Require the MinIO, Garage, Neon Object Storage, R2 and Supabase cycles in the existing storage provider group on both architectures.
- Keep routine local cloud runs optional. Require a one-time development pass on R2 and Supabase before enabling the release gate. Keep weekly checks independent.
- Require direct evidence of stored files and an empty run prefix. Inconclusive cleanup fails.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — One file cycle and cleanup verdict for all five services.
- `ci-pipeline` — Required release results and test credentials.

## Impact

Follow 06. Reuse its cloud targets and independent inventory. Verify with Docker, local CI fixtures and dedicated R2 and Supabase buckets. Estimate 65 provider test, 20 workflow, 90 CI test and 20 guide lines. The release gate must require the exact cycles that establish removal.

Follow root and `backend/AGENTS.md`. **BREAKING** Release CI needs both additional S3 credential sets. Missing settings or inaccessible history can now block publication.

**Out of scope**

- Production changes, provisioning accounts, storing keys or relaxing deletion checks.

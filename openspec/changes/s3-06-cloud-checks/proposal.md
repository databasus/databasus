# Proposal

## Why

Release CI requires only Neon. Test cleanup can hide failed deletes, and an empty listing can hide retained versions.

## What Changes

- Prepare dedicated buckets and run one file cycle on Garage, MinIO, Backblaze B2, Cloudflare R2, Supabase Storage, Neon Object Storage, UpCloud Managed Object Storage and AWS S3.
- Run the standard deletion preflight on Supabase before writing. Inspect all buckets before teardown. Distinguish active retention from other deletion errors. Bound independent client retries and fix reproduced compatibility defects.
- Each run cleans its own randomly named prefix. Remove timestamps and the Neon Object Storage sweep. Document manual cleanup after interruption.
- **BREAKING** Replace `TEST_IS_NEON_S3_REQUIRED` and `TEST_IS_R2_S3_REQUIRED` with `TEST_IS_CLOUD_S3_REQUIRED` without aliases. Release CI requires all eight cycles and four protection checks on both architectures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` defines the shared scenarios and settings.
- `ci-pipeline` requires their results and isolates credentials.

## Impact

Follow root and backend/AGENTS.md. Estimate 305 provider test lines, 40 for compatibility fixes, 100 for workflow and CI tests and 50 for setup guidance and examples. CI needs 23 additional settings from repository secrets.

Size rationale: Reuse the file cycle, worker and transfer tests and CI runner. UpCloud shares R2’s region discovery and adds four settings. Further cuts risk losing version checks, lock refusals or missing-result detection. Measure after live verification.

**Out of scope**

Account and policy automation, secret storage in the repository, new release triggers, automatic Supabase crash recovery and changes to production retry or deletion guarantees.

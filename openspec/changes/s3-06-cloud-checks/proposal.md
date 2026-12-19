# Proposal

## Why

Release CI requires only Neon. Test cleanup can hide failed deletes, and an empty listing can hide retained versions.

## What Changes

- Run one file cycle across the [nine targets](tests.md#scenario-matrix), including separate unversioned and Object Lock buckets on AWS.
- Run the standard deletion preflight on Supabase before writing. Inspect all buckets before teardown. Distinguish active retention from other deletion errors. Bound independent client retries and fix reproduced compatibility defects.
- Each run cleans its own randomly named prefix. Remove timestamps and the Neon Object Storage sweep. Document manual cleanup after interruption.
- **BREAKING** Replace `TEST_IS_NEON_S3_REQUIRED` and `TEST_IS_R2_S3_REQUIRED` with `TEST_IS_CLOUD_S3_REQUIRED` without aliases. Release CI requires all nine cycles and four protection checks on both architectures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` defines the shared scenarios and settings.
- `ci-pipeline` requires their results and isolates credentials.

## Impact

Follow root and backend/AGENTS.md. Estimate 310 provider test lines, 40 for compatibility fixes, 100 for workflow and CI tests and 50 for setup guidance and examples. CI needs 24 additional settings from repository secrets.

Size rationale: Reuse the file cycle, worker and transfer tests, SDK retries and CI runner. Share one settings table across the six clouds and test required results once in the runner. Further cuts risk losing version checks, lock refusals or missing-result detection. Measure after live verification.

**Out of scope**

Account and policy automation, secret storage in the repository, new release triggers, automatic Supabase crash recovery and changes to production retry or deletion guarantees.

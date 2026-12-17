# Proposal

## Why

Offline fixtures cannot detect future changes to hosted S3 behavior.

## What Changes

- Run isolated weekly R2 and Supabase file cycles outside the release gate. Require both outcomes in that workflow.
- Keep offline regressions and Garage mandatory in release CI. Preserve required Neon coverage.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — Cloud cycles and isolation.
- `ci-pipeline` — Weekly verification and secret boundaries.

## Impact

Follow 05. Extend the cycle used by 02 with the new diagnostic outcome. Verify locally with Garage, MinIO and protocol fixtures. Estimate 220 test, 50 workflow, 60 workflow check and 20 guide lines. Size rationale: reuse one cycle and raw inventory for verification and teardown. Current keys alone cannot reveal retained versions. Both deltas cover one scheduled outcome.

Follow root and `backend/AGENTS.md`. No breaking changes.

**Out of scope**

- Changing release triggers, provisioning accounts, storing keys or running hosted checks on pull requests.

# Proposal

## Why

Live checks on 2026-12-19 blocked deletion of eligible backups. Databasus treated an unset AWS policy as a missing version and a concurrent Neon upload as an invalid file inventory.

## What Changes

- Let read-only preflight and cleanup distinguish an unset policy from a missing version. Keep active protection and uncertainty blocking deletion.
- Filter unscoped Neon multipart pages by exact file ownership. Preserve neighboring uploads and all required version checks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` defines the evidence both operations need before clearing a file.

## Impact

Follow root `AGENTS.md` and `backend/AGENTS.md`. Build on archived `s3-05-cleanup-diagnostics` before `s3-06-cloud-checks`. Estimate 35 provider lines and 125 regression test lines. Local tests use existing S3 fixtures. Live confirmation uses the dedicated AWS and Neon settings.

**Out of scope**

- UI copy, API changes, migrations, bucket configuration and retry policy.
- Shared cloud test infrastructure, CI and a distinct active-retention error belong to 06.

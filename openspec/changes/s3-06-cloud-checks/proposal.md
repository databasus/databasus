# Proposal

## Why

Supabase can reject batch deletion. The independent check from 05 covers visible probes and uploads but misses versions hidden by delete markers.

## What Changes

- Add a dedicated, never-versioned Supabase bucket to the shared cycle from 04-02 and require a successful test without requested retention and independent proof of probe removal on every target.
- Verify individual cleanup, detect hidden versions on MinIO and document recovery after an interrupted run.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — Supabase and probe cleanup evidence.

## Impact

Requires 04-02 and 05. Estimate 125 provider test lines and 25 lines for the guide and example settings. Change 07 requires both R2 and Supabase results in release CI.

Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- Changing release requirements, provisioning accounts, storing keys or running hosted checks on pull requests.

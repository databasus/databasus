# Proposal

## Why

Supabase can reject batch deletion. The shared file cycle must verify that backups disappear and distinguish an unsafe probe deletion from incomplete discovery.

## What Changes

- Add real Supabase to the shared cycle from 04 and check the cleanup diagnostics from 05.
- Verify individual cleanup and document recovery after an interrupted run.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — Supabase and probe cleanup evidence.

## Impact

Requires 04 and 05. Estimate 90 provider test lines and 20 lines for the guide and example settings. Change 07 requires the Supabase result in release CI.

Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- Changing release requirements, provisioning accounts, storing keys or running hosted checks on pull requests.

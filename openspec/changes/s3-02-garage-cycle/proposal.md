# Proposal

## Why

The offline regression in 01 covers the reported response. It cannot catch other differences in a real Garage installation.

## What Changes

- Run the normal S3 cycle on disposable Garage 2.6.0 in the required provider group.
- Verify both image platforms and the complete local file cycle.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` — Required local Garage coverage for the ordinary S3 lifecycle.

## Impact

Requires 01 and Docker for verification. Estimate 135 fixture and 15 testing guide lines. No production changes.

Follow root and `backend/AGENTS.md`. No breaking changes.

**Out of scope**

- New Garage detection, hosted credentials and changes to Neon.

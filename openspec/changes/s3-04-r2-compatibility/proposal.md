# Proposal

## Why

R2 returns an ID that fails on read. Cleanup fails earlier because the signed bucket query cannot establish versioning.

## What Changes

- Centralize S3 compatibility decisions for connection checks and backup cleanup. Preserve the existing Garage and Neon exceptions.
- Recognize verified R2 account endpoints inside ordinary S3. Check probe ownership by key when safe and use 01 for cleanup.
- Replay the observed protocol in required offline tests.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Ordinary S3 readback on verified R2.
- `storage-file-cleanup` — R2 evidence, probe isolation and absence checks.

## Impact

Build on 01 and the client from 03. Verify with 02 and a local HTTPS fixture. Estimate 125 provider lines including moves, 195 test and 15 guidance lines. Size rationale: reuse the existing protocol fixture. Both deltas need coverage because a correct read can still lead to an unsafe delete.

Follow root and `backend/AGENTS.md`. No breaking changes.

**Out of scope**

- New settings, storage types, custom-domain inference and protection bypass.

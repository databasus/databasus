# Proposal

## Why

Some S3 services cannot report bucket history or read an upload by ID. A connection test can still verify the write. Backup deletion needs stronger evidence.

## What Changes

- Verify ordinary probes by content and per-write metadata when version support is unknown or absent. Keep exact verification for Object Lock.
- Default the region on verified R2 endpoints. Leave cleanup pending when history is inaccessible. Preserve Garage and Neon behavior.
- Replay the observed protocol in required offline tests.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Provider-independent probe verification.
- `storage-file-cleanup` — Probe identity and cleanup when version inspection fails.

## Impact

Build on 01 and the client from 03. Verify with 02 and a local HTTPS fixture. Estimate 95 provider, 230 test and 15 guide lines. Size rationale: extend the existing probe and inventory tests. Both deltas need coverage because readback must never grant deletion rights.

Follow root and `backend/AGENTS.md`. No breaking changes.

**Out of scope**

- New settings, storage types, custom-domain inference and protection bypass.

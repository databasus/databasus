# Proposal

## Why

Connection tests leave both files on unversioned storage. Editors also cannot tell whether cleanup succeeded.

## What Changes

- Delete each probe by its confirmed version or, on confirmed unversioned storage, by its unique key. Verify removal with fresh listings.
- Report cleanup separately after saved and draft S3 tests. Keep saving available with a clear warning when only cleanup is uncertain or denied.
- Retain blocking failures for writing, reading and requested protection.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Connection outcome and localized feedback.
- `storage-file-cleanup` — Bounded deletion and verification of both probes.

## Impact

Requires 01–03, 04-01 and 04-02 in that order. Extend the response only. Estimate 180 backend lines, 55 UI, 42 translation, 200 test and 15 guide lines. Size rationale: reuse backup discovery, individual deletes and UI actions. One status covers both deletion modes. Both deltas are needed to verify removal and report it without blocking saves.

Follow root and `backend/AGENTS.md` and `frontend/AGENTS.md`. No breaking changes.

**Out of scope**

- Mandatory deletion rights, changing the save API, extra probes and changing retention policy.

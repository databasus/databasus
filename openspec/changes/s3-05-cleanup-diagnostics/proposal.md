# Proposal

## Why

Reading both test files proves the writes succeeded. It cannot tell an editor whether expired backups can be removed.

## What Changes

- Reuse backup discovery for both probes, including writes verified without an exact version in 04-01. Remove only verified immutable probe versions.
- Report cleanup separately after saved and draft S3 tests. Keep saving available with a clear warning when only cleanup is uncertain or denied.
- Retain blocking failures for writing, reading and requested protection.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Connection outcome and localized feedback.
- `storage-file-cleanup` — Bounded, ownership-safe probe diagnostics.

## Impact

Requires 01–03, 04-01 and 04-02 in that order. Extend the response only. Estimate 165 backend lines, 55 UI, 42 translation, 195 test and 15 guide lines. Size rationale: reuse the existing inventory scan, ownership checks and UI actions. Both deltas are needed to distinguish a safe probe result from permission to delete backups.

Follow root and `backend/AGENTS.md` and `frontend/AGENTS.md`. No breaking changes.

**Out of scope**

- Mandatory deletion rights, changing the save API, extra probes and changing retention policy.

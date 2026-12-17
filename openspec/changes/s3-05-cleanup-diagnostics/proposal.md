# Proposal

## Why

A passing connection test can hide automatic cleanup failures. Credentials may also deliberately forbid deletion.

## What Changes

- Share read-only S3 discovery with backup cleanup while keeping separate rules for which objects each operation may remove.
- Report cleanup separately after saved and draft S3 tests. Keep saving available with a clear warning when only cleanup is uncertain or denied.
- Retain blocking failures for writing, reading and requested protection.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Connection outcome and localized feedback.
- `storage-file-cleanup` — Bounded, ownership-safe probe diagnostics.

## Impact

Requires 01, 02, 04 and 03 in that order. Extend the response only. Estimate 195 backend lines including moves, 55 UI, 42 translation, 175 test and 15 guide lines. Size rationale: reuse the existing listing code and UI actions. Both deltas are needed to distinguish a safe probe result from permission to delete backups.

Follow root and `backend/AGENTS.md` and `frontend/AGENTS.md`. No breaking changes.

**Out of scope**

- Mandatory deletion rights, changing the save API, extra probes and changing retention policy.

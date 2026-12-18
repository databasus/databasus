# Proposal

## Why

Ordinary replay can fail when power loss destroys a required log record.

## What Changes

- Attempt one automatic WAL reset only when PostgreSQL reports a missing or invalid checkpoint or required REDO record during this startup. Ignore earlier entries in the shared log. Keep a protected copy and a persistent warning about possible data loss.
- Apply after `desktop-08-restore`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
- `desktop-wal-recovery` — Emergency recovery of the private database.

### Modified Capabilities
- `runtime-configuration` — Permit emergency WAL recovery only after ordinary replay fails.

## Impact

Launcher recovery branch, shutdown, warning, Go verification of the recovered installation and real damaged-cluster journey. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Size rationale: Reuse the step 04 log and crash journey. Skipping checks for stale errors or interrupted resets could allow an unnecessary or repeated reset.

Budget 205 implementation + 125 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- User databases, resetting on generic errors, repeated repair attempts or deleting saved copies.

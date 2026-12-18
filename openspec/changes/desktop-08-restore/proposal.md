# Proposal

## Why

A local installation replacement needs a clear handoff when the backend gives up its listener.

## What Changes

- **BREAKING** Finish an accepted Databasus recovery on Desktop when the user reopens the application. Preserve automatic live publication on Docker.
- Apply after `desktop-07-window`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `databasus-recovery` — Desktop publication after relaunch.
- `runtime-configuration` — Check compatibility before switching databases and finish interrupted replacements after the switch.

## Impact

Go recovery exit, pending operation compatibility, Desktop notice and existing recovery checks. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Budget 65 implementation + 105 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- New journal, live listener handover, changing archives or Docker behavior.

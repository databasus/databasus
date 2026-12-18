# Proposal

## Why

Desktop starts PostgreSQL, but a fresh cluster lacks the database the backend opens. The launcher test creates it by hand.

## What Changes

- Create the internal database when missing on any managed Desktop launch, as Docker does. Keep the shared recovery, migration and master key behavior.
- Apply after `desktop-05-backend` in the numbered series starting at `21bf0ccd`. Build the Desktop tools for the Linux x64 integration test.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Start Desktop with or without an existing internal database.

## Impact

Desktop server startup, internal PostgreSQL maintenance, the launcher integration test and startup guidance. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Estimate 30 implementation, 35 test and 5 documentation lines. Count replacements and fixtures. Split before exceeding 500 handwritten additions against the preceding step.

**Out of scope**
- Changes to Docker, console commands, cluster initialization or WAL recovery.
- Setup markers, first-launch permissions, separate migration checks and Desktop-specific key handling.

# Proposal

## Why

The window must distinguish its own server from an unrelated listener and stop it on exit.

## What Changes

- **BREAKING** Remove standalone Desktop server startup. Require the internal Electron launch mode and a control pipe. Report readiness and stop on channel loss.
- Apply after `desktop-04-postgres`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Launcher-only server startup and shutdown.

## Impact

Go command, application composition, Desktop child process and existing backend fixtures. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Budget 255 implementation + 105 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Parent authentication, database creation, a second client checker or changes to Docker startup.

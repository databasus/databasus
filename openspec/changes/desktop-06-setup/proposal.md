# Proposal

## Why

Recovering from a damaged installation must never silently create an empty workspace or replace its key.

## What Changes

- Authorize creation only during the first managed launch. Refuse interrupted setup and preserve established data. Use the existing Go database driver for the internal database creation statement.
- Apply after `desktop-05-backend`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — New installation and safe reopen.

## Impact

First-run flow, database initialization, keys, migration checks and console guards. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Budget 165 implementation + 90 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Resuming setup, generating replacement secrets, transferring PostgreSQL process management to Go.

# Proposal

## Why

A packaged application must finish a scheduled backup while the window is hidden and restore it after reopening.

## What Changes

- Test encrypted backup and restore with a temporary PostgreSQL 17 cluster from the Desktop package. Document how to run the check offline.
- Apply after `desktop-10-windows`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
None.

## Impact

Desktop integration tests and about 10 lines of verification instructions in `docs/testing.md`. Follow root `AGENTS.md`.

Budget 170 test lines including the package command. Cap at 500 additions against the preceding step, including replacements, new files and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Client version matrix, new production behavior, new test runner, CI changes.

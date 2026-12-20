# Proposal

## Why

The packaged Desktop window needs coverage from confirming a Databasus backup import through signing in to the restored workspace.

## What Changes

- Add one end-to-end recovery scenario to the existing window suite. Desktop stays open throughout recovery.
- Apply after `desktop-07-window`. Build the Linux x64 package with `mise run desktop:build` before verification.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
None.

## Impact

Change baseline: 536578f0eb92895793b109b49b2c77b152f2b985

Owned paths:
- desktop/window.test.js

Only Desktop tests change. Follow root `AGENTS.md`. The series baseline is `21bf0ccd`.

Budget 100 test lines including setup and cleanup. Cap at 500 additions against the preceding step, including replacements and fixtures. Deletions give no credit. Split before exceeding the cap.

**Out of scope**
- Changes to recovery, the launcher, HTTP port handling or the API.
- Concurrent Quit and Apply, resuming with another build after a crash, and port ownership tests.

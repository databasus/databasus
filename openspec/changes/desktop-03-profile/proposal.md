# Proposal

## Why

The first launch needs a safe place for settings and browser data before it can connect to anything.

## What Changes

- Prepare the private Linux profile and select two free loopback ports. Preserve valid settings on restart and fail safely on damaged input.
- Apply after `desktop-02-package`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Profile preparation and port choice.

## Impact

Desktop files and port selection. Retain the existing backend settings format. Follow root `AGENTS.md`.

Budget 170 implementation + 80 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Server startup, Windows access controls, profile repair.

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

Change baseline: bce65eee67d51885a4aba4739d06d0405c620993

Owned paths:
- backend/README.md
- openspec/changes/desktop-03-profile/specs/runtime-configuration/spec.md
- desktop/package.json
- desktop/build.js
- desktop/profile.js
- desktop/settings.js
- desktop/ports.js
- desktop/profile.test.js
- docs/architecture.md
- docs/glossary.md
- openspec/changes/desktop-03-profile/proposal.md
- openspec/changes/desktop-03-profile/tasks.md
- openspec/changes/desktop-03-profile/tests.md

Desktop files and port selection. Retain the existing backend settings format. Follow root `AGENTS.md`.

Size rationale: One disposable profile and one listener helper cover both occupied and replacement ports. Removing the control connections would miss queued contacts. File checks cannot establish that the launcher also rejects redirected profile and browser directories.

Budget 170 implementation + 80 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Server startup, Windows access controls, profile repair.

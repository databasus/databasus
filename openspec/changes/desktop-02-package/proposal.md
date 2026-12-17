# Proposal

## Why

A tool bundle alone cannot launch the application on a clean machine.

## What Changes

- Create the locked Desktop package and assemble a relocatable distribution from a supplied application entry, the existing UI, backend and prepared tool bundles.
- Apply after `desktop-01-recovery-tools`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
- `desktop-distribution` — Build and verify an unpacked application.

### Modified Capabilities
None.

## Impact

New desktop package, build script, dependency guide and staged inventory. Keep the existing root task names. Follow root `AGENTS.md`.

Estimate 190 implementation, 50 test and 40 documentation lines (280 total). Cap at 500 additions against the preceding step, including replacements, new files, build code, config, fixtures and handwritten guidance. Deletions are unlimited and give no credit. Exclude generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- User-facing launcher, installers, signing, changes to shared commands.

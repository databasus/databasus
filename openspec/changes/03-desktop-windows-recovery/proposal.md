# Proposal

## Why

A successful import in one window cannot show that Windows Desktop can finish installing a different master key after a restart.

## What Changes

- Exercise an interrupted installation replacement in packaged Windows x64 Desktop. Confirm a single completion, cleanup, sign-in and delivery of a saved webhook authorization header.
- Run this scenario only on the native Windows runner. Ubuntu skips it before setup.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

Stage 09, part 03 of 04. Follow 02 for the shared window tests. Use its matching Windows build and an interactive NTFS session. Follow root `AGENTS.md`. Estimate 205 lines for Desktop tests and 10 for `docs/testing.md`.

**Out of scope**
- Product changes, new CI jobs, simulated Windows runs, forced WAL repair and changes to shared recovery coverage.

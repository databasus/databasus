# Proposal

## Why

An owner who loses a password or phone needs to know which executable in the Desktop package can recover access without signing in.

## What Changes

- Document the five existing account commands of the bundled Go binary on Linux and Windows.
- Explain profile selection, PostgreSQL availability, password handling and the two different 2FA commands.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

Change baseline: d35427027c1bf7a262efb6c35aa23eb0842807a5
Owned paths:
- desktop/README.md

Stage 09, part 02 of 04. Follow 01 and the root `AGENTS.md`. About 20 lines of documentation. No rebuild or migration required.

**Out of scope**
- Changes to Electron, the backend, packaging, tests or service management.

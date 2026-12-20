# Proposal

## Why

An owner who has lost a password or phone needs to regain access from the Desktop executable without signing in first or quitting the running application.

## What Changes

- Use the selected running Desktop profile, including when the window is hidden. Keep both services running and leave the window alone.
- If Desktop is closed, tell the operator to start it and retry. Help and argument errors still work offline.
- Verify terminal results and sign-in. Document the two different 2FA commands.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `host-console-commands` adds account commands to the Desktop launcher.

## Impact

Stage 09, part 02 of 04. Apply after 01. Rebuild Desktop with the updated backend. Follow root and `backend/AGENTS.md`. Estimate 245 lines across Go validation (20), launcher and ownership checks (65), tests (140) and guidance (20).

**Out of scope**
- Starting or stopping services from the CLI, unattended commands on stopped profiles, new account APIs, screens, recovery coordination, installers and CI.

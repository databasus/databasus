# Proposal

## Why

Operators already keep account commands outside installation recovery. Reading recovery state on every command adds a second startup policy for the same database.

## What Changes

- **BREAKING** Remove the console journal check and its tests in Docker and Desktop. A bad journal, unfinished replacement or mismatch with the recorded key no longer independently blocks commands.
- Keep ordinary master key handling and all server recovery checks. Document operator responsibility after interruption.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `host-console-commands` removes the recovery checks from command startup.

## Impact

Change baseline: cac6175df606bc035c76b42e45d203aec3b081dc

Owned paths:
- backend/cmd/databasus/main.go
- backend/cmd/databasus/binary_test.go
- backend/cmd/databasus/desktop_recovery_test.go
- backend/internal/app/lifecycle.go
- backend/internal/app/lifecycle_test.go
- backend/internal/modules/instancebackups/module.go
- backend/internal/modules/instancebackups/internal/recovery/startup.go
- backend/internal/modules/instancebackups/internal/recovery/publisher_test.go
- docs/architecture.md

Desktop stage 09, part 01 of 04. Start here with the standard backend test environment. Follow root and `backend/AGENTS.md`. Estimate 12 added or replaced lines across Go, tests and `docs/architecture.md`, mostly deletions.

**Out of scope**
- Concurrent recovery support, changes to server startup, command syntax and Desktop launch.

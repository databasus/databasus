# Design

## Context

backend/cmd/databasus/main.go:133,161 publishes after a rebuild. backend/internal/app/lifecycle.go:20 handles recovery on reopen.

## Goals / Non-Goals

Keep one journal and the existing API. Preserve application wiring under backend/AGENTS.md and docs/architecture.md:55.

## Decisions

Use a distinct successful Desktop exit outcome only after Apply drains. Revoke window access, stop PostgreSQL and ask the owner to reopen. Publish through the existing startup path. After draining, check for accepted work regardless of whether Quit or the rebuild signal won (backend/internal/app/server.go:82). On timeout record failure before exit and preserve the original pair. Keep the Docker rebuild loop. Live Desktop publication would require coordinating access across two listeners.

In instancebackups, store the authenticated migration bundle digest with SourceRelease during preparation (backend/internal/modules/instancebackups/internal/recovery/preparer.go:83). Before switching on reopen compare both with the running build and verify effective versions using the existing schema rules. Guard pending Desktop publication in backend/internal/modules/instancebackups/internal/recovery/startup.go:146. A mismatch preserves the operation and original pair. Never migrate an import to make it fit. Completed operations must not prevent later upgrades.

## Risks / Trade-offs

A disconnect is ambiguous → reserve the notice for the accepted, drained outcome. Update the recovery guide with the restart requirement.

## Screens

```text
Databasus recovery accepted
  Open Databasus again to finish recovery.
  [Close] (primary)

Databasus
  [Existing sign-in, then the restored workspace and recovery result]

Databasus could not start
  Databasus <running release> cannot restore this backup from Databasus <source release>.
  Reopen the matching build of Databasus <source release> to finish recovery, then upgrade normally.
  [Close] [Open logs folder] (primary)
```

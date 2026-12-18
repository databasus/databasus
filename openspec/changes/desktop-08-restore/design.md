# Design

## Context

backend/cmd/databasus/main.go:186–191 publishes only on rebuild. backend/internal/app/lifecycle.go:20–35 handles recovery on reopen.

## Goals / Non-Goals

Keep one journal and the existing API. Preserve application wiring under backend/AGENTS.md and docs/architecture.md:55.

## Decisions

After draining, check for accepted work even if Quit won the race with Apply (backend/internal/app/server.go:96–100). Only a successful drain with an accepted recovery gets a distinct Desktop exit outcome. Revoke window access, stop PostgreSQL and ask the owner to reopen. Publish on startup to avoid handing off a live listener. Keep Docker's rebuild loop.

On a Desktop drain timeout, atomically record QUIESCENCE_FAILED and clear acceptance in the journal before exit. Retain the staging references for startup to discard. Cleaning up first can leave an accepted operation after interruption (backend/internal/modules/instancebackups/internal/recovery/publisher.go:134–141, docs/architecture.md:183).

Keep the authenticated schema and imported version checks in backend/internal/modules/instancebackups/internal/recovery/preparer.go:83–130. Save the authenticated migration bundle digest with SourceRelease. Compare only these values with the build before a Desktop switch. The private import already passed validation, so reopening needs no migration history query. Preserve the journal and original pair on mismatch. Never migrate an import to make it fit.

Publishing can stop on either side of the swap. Reuse the staging database check in publisher.go:187–205 to distinguish them. After the switch finish key replacement and cleanup regardless of build. Completed operations never block upgrades.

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
  Logs: <folder> (when available)
  [Close] (primary)
```

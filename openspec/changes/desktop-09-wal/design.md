# Design

## Context

docs/architecture.md:44,546 separates the internal server and client tools. scripts/desktop/inventory.py:61 owns the tool inventory.

## Goals / Non-Goals

Recover only a stopped internal cluster after ordinary replay fails. Retry once.

## Decisions

Under the profile lock, open step 04's private `logs/postgres.log`, creating it if absent. Record its identity and byte length in memory immediately before starting PostgreSQL. After a failed start and confirmed shutdown, read only bytes appended during the attempt. Scanning the whole file could trigger a reset on an old error. Refuse reset if the file was replaced or truncated, or the boundary is uncertain.

Match explicit errors such as `could not locate a valid checkpoint record` or `could not find redo location` referenced by a checkpoint. This avoids a separate probe. Refuse reset on incomplete setup, ambiguous failure or any permission or I/O error in the same attempt, even alongside a matching message.

Copy the full stopped tree privately, rejecting links. Persist pending copy paths and an unresolved attempt flag atomically before invoking pg_resetwal once. Let the utility retain the lock across launcher failure. Bound the wait without terminating a live reset. Retry startup once after success unless quitting. Only confirmed successful application startup clears the unresolved flag. On later launches allow ordinary replay but no repeated reset while unresolved. Warning acknowledgement is separate and never enables a new attempt.

Keep pending publication and key checks before migrations (backend/internal/modules/instancebackups/internal/recovery/startup.go:107). A matching key can survive an undone database swap. On Desktop only, while a WAL reset remains unresolved, have internal/app call instancebackups after migrations (backend/internal/app/app.go:82) and before starting modules, HTTP or jobs. Follow backend/AGENTS.md. The marker lookup reads current settings (internal/configs/recovery_state_service.go:55), which older schemas may lack.

If publication has completed, compare the active marker with the journal's latest completed operation ID. Refuse startup on a missing, unreadable or different marker. Repeat on reopen until startup succeeds. Leave ordinary upgrades and Docker unchanged.

## Risks / Trade-offs

Reset may lose changes → retain independent copies and warn until acknowledged, including on early failures. Read one pending file instead of scanning old copies. A manually substituted private cluster may be reset. Explain this in the Desktop guide.

## Screens

```text
Databasus recovered the internal database / Databasus could not start
  <failed stage, if applicable>
  Recovery may still be running. Wait before reopening. (on timeout)
  Changes may be missing or inconsistent. Check settings, schedules and backup history.
  Copy before recovery: <folder>
  Logs: <folder>
  [Close] (primary) [Open logs folder]
```

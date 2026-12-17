# Design

## Context

docs/architecture.md:44,546 separates the internal server and client tools. scripts/desktop/inventory.py:61 owns the tool inventory.

## Goals / Non-Goals

Recover only a stopped internal cluster after ordinary replay fails. Retry once.

## Decisions

Under the profile lock, read only the PostgreSQL 17 log from the failed startup in step 04. Match explicit errors such as `could not locate a valid checkpoint record` or `could not find redo location` referenced by a checkpoint. This avoids an extra utility and a single-user startup probe. Refuse reset if the cause is ambiguous, setup is incomplete, shutdown is unconfirmed or the log reports permission or I/O errors, even alongside a matching message.

Copy the full stopped tree privately, rejecting links. Persist pending copy paths and an unresolved attempt flag atomically before invoking pg_resetwal once. Let the utility retain the lock across launcher failure. Bound the wait without terminating a live reset. Retry startup once after success unless quitting. Only confirmed successful application startup clears the unresolved flag. On later launches allow ordinary replay but no repeated reset while unresolved. Warning acknowledgement is separate and never enables a new attempt.

After reset, instancebackups must compare the active recovery marker with the last completed operation ID alongside the existing key hash before serving or running schedules. Reuse backend/internal/modules/instancebackups/internal/recovery/startup.go:107 and publisher.go:204 under backend/AGENTS.md. A key hash alone cannot detect an undone database swap. Resolve pending publication first and skip the comparison when no publication has completed.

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

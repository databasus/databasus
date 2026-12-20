# Design

## Context

Root `AGENTS.md` governs Desktop. The profile lock and ownership checks in `docs/architecture.md:340-344` protect a single writer. Windows skips the probe at `desktop/src/postgres.js:71-84`. The current recovery path recognizes Linux process results and PID records (`desktop/src/postgres-recovery.js:10-18,38-65`).

## Goals / Non-Goals

Share the recovery decision across platforms. Keep the existing cluster, password, startup dialog and timeout policy. Never repair customer databases.

## Decisions

Extend the existing Linux recovery path to Windows. Keep a single probe and reset sequence in `desktop/src/postgres-recovery.js`. A server launch error alone could be a port conflict. Use the existing executable resolver and Windows PID decoding (`desktop/src/tools.js:3-5`, `desktop/src/platform/windows.js:267-275`). Match the probe's negative PID across line endings.

[PostgreSQL PANIC](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/backend/utils/error/elog.c#L560-L570) calls [abort](https://learn.microsoft.com/en-us/cpp/c-runtime-library/reference/abort). Windows termination codes can vary. First compare the bundled probe's exit status for missing WAL and interrupted startup on Windows. Use status alone if it reliably identifies an opening failure. Only inspect the current probe's diagnostics if the result is ambiguous. Refuse a reset if the cause remains unclear. Exclude launch errors, cancellation, timeouts and unexplained termination. Never infer corruption from old log entries.

Pass the profile lock to both children. Recheck ownership after probe exit, before removing only its stale PID record, and before server start. A free port cannot establish ownership (`desktop/src/postgres-owner.js:25-45`). Launch the reset with `detached: isWindows` as for the backend (`desktop/src/backend.js:17`). On timeout or Quit, stop waiting and let it finish with its lock. Calling `unref()` alone leaves it subject to [libuv job termination](https://github.com/libuv/libuv/blob/v1.x/src/win/process.c#L1075-L1098) on launcher exit. Update the platform distinction in `docs/architecture.md`.

## Risks / Trade-offs

[Forced reset](https://www.postgresql.org/docs/17/app-pgresetwal.html) can discard valid changes or leave inconsistent data. Log that risk before the single attempt. A failed reset or subsequent start leaves the backend stopped. Reverting the launcher cannot recover discarded WAL.

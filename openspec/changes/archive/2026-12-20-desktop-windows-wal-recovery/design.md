# Design

## Context

Root `AGENTS.md` governs Desktop. The profile lock and ownership checks in `docs/architecture.md:340-344` protect a single writer. Windows skips the probe at `desktop/src/postgres.js:71-84`. The current recovery path recognizes Linux process results and PID records (`desktop/src/postgres-recovery.js:10-18,38-65`).

## Goals / Non-Goals

Share the recovery decision across platforms. Keep the existing cluster, password, startup dialog and timeout policy. Never repair customer databases.

## Decisions

Extend the existing Linux recovery path to Windows. Keep a single probe and reset sequence in `desktop/src/postgres-recovery.js`. A server launch error alone could be a port conflict. Use the existing executable resolver and Windows PID decoding (`desktop/src/tools.js:3-5`, `desktop/src/platform/windows.js:267-275`). Match the probe's negative PID across line endings.

On Windows the bundled PostgreSQL 17.12 probe exited with 1 on external termination and [0xc0000409](https://learn.microsoft.com/en-us/cpp/intrinsics/fastfail) on a missing checkpoint. Neither code identifies the cause alone. Require a matching FATAL or PANIC from this PID in the current probe's verbose output, with an internal or corruption error (XX000 or XX001) in PostgreSQL's WAL code. Check the entire probe output. A [WAL read error](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/backend/access/transam/xlogrecovery.c#L3195-L3217) can precede the same checkpoint panic as a missing segment. Refuse a reset on a preceding non-success SQLSTATE, incomplete or unfamiliar diagnostics, or more than 8 KiB of output. Recheck this signature when changing the bundled server.

Pass the profile lock to both children. Recheck ownership after probe exit, before removing only its stale PID record, and before server start. A free port cannot establish ownership (`desktop/src/postgres-owner.js:25-45`). Launch the reset with `detached: isWindows` as for the backend (`desktop/src/backend.js:17`). On timeout or Quit, stop waiting and let it finish with its lock. Calling `unref()` alone leaves it subject to [libuv job termination](https://github.com/libuv/libuv/blob/v1.x/src/win/process.c#L1075-L1098) on launcher exit. Update the platform distinction in `docs/architecture.md`.

## Risks / Trade-offs

[Forced reset](https://www.postgresql.org/docs/17/app-pgresetwal.html) can discard valid changes or leave inconsistent data. Log that risk before the single attempt. A failed reset or subsequent start leaves the backend stopped. Reverting the launcher cannot recover discarded WAL.

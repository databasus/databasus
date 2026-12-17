# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Process ownership, cleanup and guide | test:postgres | A stopped or surviving server must preserve rows and credentials |
| Profile and ports | test:profile, TestDesktopSettings | A wrong port can select another service |

Run `pnpm --dir desktop test:profile` and `pnpm --dir desktop test:postgres`. Inspect the disposable listener, commit a row, reopen with the same process, stop cleanly and occupy the saved port. Verify a new port and no contact with the occupant.

On the replacement server commit a distinct row and interrupt PostgreSQL with WAL intact. After all cluster processes exit, remove any stale PID file and occupy the saved port. Require another replacement without contacting the occupant. Read both rows with the original password and stop cleanly.

Move the stopped cluster aside, keeping the established profile. Require refusal without initdb, a replacement cluster or settings changes. Restore the directory and read both rows again.

At the initdb process boundary capture the supplied password path, check privacy and verify removal on completion, failure and cancellation after handoff. On conflicting process evidence exercise both reopen and shutdown. Require unchanged settings, no reuse or signal, the unrelated process still alive and bounded nonzero shutdown with an uncertainty diagnostic.

Suspend the surviving server and hide its PID file. Repeat with that cluster running on another port and an unrelated listener on the saved port. Monitor processes using the directory throughout each reopen. Require refusal, unchanged settings, no second writer, no contact with the unrelated listener and survival of both processes when present. Restore the PID file before resuming and cleaning up each time.

## Not selected

Only the bundled internal PostgreSQL 17 is affected. No external engines or UI. Run the new package scripts separately on Linux x64.

## Selection

```tests
backend ./internal/lib/config -run '^TestDesktopSettings$'
```

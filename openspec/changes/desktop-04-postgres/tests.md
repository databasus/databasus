# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Process ownership, cleanup and guide | test:postgres | A stopped or surviving server must preserve rows and credentials |
| Profile and ports | test:profile, TestDesktopSettings | A wrong port can select another service |

Run `pnpm --dir desktop test:profile` and `pnpm --dir desktop test:postgres`. Inspect the disposable listener, commit a row, reopen with the same process, stop cleanly and occupy the saved port. Verify a new port and no contact with the occupant.

After each port change, reopen `desktop.json`. Check the published port against the running server and the password against the original without logging it. Use those settings to read all committed rows.

On the replacement server commit a distinct row and interrupt PostgreSQL with WAL intact. Wait for every cluster process to exit and reopen without touching the data directory or PID file. Verify both rows and the original password.

Interrupt the server again. After all cluster processes exit, remove any stale PID file and occupy the saved port. Require another replacement without contacting the occupant. Check the published settings and both rows as above, then stop cleanly.

Move the stopped cluster aside, keeping the established profile. Require refusal without initdb, a replacement cluster or settings changes. Restore the directory and read both rows again.

In separate fresh profiles, force the privacy check to fail for the temporary directory and then for the new empty file. Record write attempts without recording their contents. Require refusal before any secret write or initdb launch, and removal of temporary credentials in both cases.

At the initdb process boundary capture the supplied password path, check privacy and verify removal on completion, failure and cancellation after handoff.

On conflicting process evidence exercise both reopen and shutdown. Require unchanged settings, no reuse or signal, the unrelated process still alive and bounded nonzero shutdown with an uncertainty diagnostic.

Suspend the surviving server and hide its PID file. Repeat with the same cluster running on another port, first with the saved port free and then with an unrelated listener on it. Monitor processes using the directory throughout each reopen. Require refusal, unchanged settings, no second writer, no contact with the unrelated listener and survival of both processes when present. Restore the PID file before resuming and cleaning up each time.

## Not selected

Only the bundled internal PostgreSQL 17 is affected. No external engines or UI. Run the new package scripts separately on Linux x64.

## Selection

```tests
backend ./internal/lib/config -run '^TestDesktopSettings$'
```

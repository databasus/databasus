# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Process ownership, cleanup and guide | test:postgres | A stopped or surviving server must preserve rows and credentials |
| Profile and ports | test:profile, TestDesktopSettings | A wrong port can select another service |

Run `pnpm --dir desktop test:profile` and `pnpm --dir desktop test:postgres`. With a disposable cluster, inspect the listener, write a row, reopen with the original process, then stop and occupy the saved port. Verify a replacement, no contact with the occupant and a clean stop. Interrupt PostgreSQL with WAL intact and reopen using the original password to read the committed row. Reuse this journey for emergency recovery later.

At the initdb process boundary capture the supplied password path, check privacy and verify removal on completion, failure and cancellation after handoff. On conflicting process evidence exercise both reopen and shutdown. Require unchanged settings, no reuse or signal, the unrelated process still alive and bounded nonzero shutdown with an uncertainty diagnostic.

In an isolated experiment hold the surviving server with its PID file temporarily absent. Observe OS processes using the data directory through the refusal. Require no second writer, unchanged settings and survival of the original server. Restore the file before resuming and cleaning up.

## Not selected

Only the bundled internal PostgreSQL 17 is affected. No external engines or UI. Run the new package scripts separately on Linux x64.

## Selection

```tests
backend ./internal/lib/config -run '^TestDesktopSettings$'
```

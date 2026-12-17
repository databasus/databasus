# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Packaged backup journey, disposable endpoint and offline instructions | test:offline | A hidden window or an external dependency could prevent scheduled work or restore |

Run `pnpm --dir desktop test:offline` separately on Linux x64 with no outbound network, Docker socket or system database clients in the application account. Supply a valid loopback port and credentials through the test harness only. Confirm PostgreSQL 17. Use unique source and target names, register cleanup immediately and seed identifiable rows. Keep the schedule disabled until the window is confirmed hidden. Enable it through the API. Require completion and an encrypted archive while still hidden. Reopen the window, restore that archive and compare the target rows with the source. Keep credentials out of assertions.

## Not selected

No existing runner-selected code or tests change. Desktop has no repository selector. The new packaged check runs directly. Existing Go engine suites retain client version coverage. This check targets scheduling and the offline package only.

## Selection

```tests
none
```

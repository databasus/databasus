# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared window fixture | Desktop window tests | Changes to launch or cleanup could break relaunch and recovery |
| Offline test, package command and instructions | test:offline | A hidden window or missing tools could prevent backup or restore |

On Linux x64, build with `mise run desktop:build` and run `pnpm --dir desktop test` for the shared fixture. Run `pnpm --dir desktop test:offline` separately with only loopback networking and no access to the Docker socket or system database clients.

1. Start a separate temporary cluster from the package. Confirm PostgreSQL 17, seed identifiable rows in a unique source database and create an empty target with a distinct name. Keep credentials out of logs and assertions.
2. Keep scheduling disabled until the window is confirmed hidden. Enable it through the API. Verify the backup completes with encryption while the window stays hidden.
3. Reopen the window, restore that archive and compare target rows with the source. Stop the cluster and remove temporary profiles even on failure.

## Not selected

Desktop has no repository selector, so both commands run directly. The Go engine suites cover other client versions and do not use the Desktop test fixtures.

## Selection

```tests
none
```

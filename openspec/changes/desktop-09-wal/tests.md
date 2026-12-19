# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| PostgreSQL startup and documented reset policy | test:postgres | A reset could discard healthy WAL or fail to reopen the same cluster |
| Profile lock and service startup | test:backend, test:window | A competing launch could write during reset or the backend could start too early |

On Linux x64 prepare the tools with `python3 scripts/desktop_tools.py`. Extend `pnpm --dir desktop test:postgres` on its disposable cluster. Check no reset during intact crash replay and ownership conflicts. After a checkpoint and shutdown, remove the required WAL segment. Require one logged reset, successful SQL with the original credentials and checkpointed rows, then a clean reopen without another reset.

Run these one-time experiments on disposable profiles. Always release held processes in cleanup.

- Pause a real single-user probe on intact WAL after it writes a negative PID. In separate runs cancel it, let it time out, and kill the launcher followed by the probe. In the last run verify refusal while the probe lives and leave its stale file in place. Each time require zero resets and no backend before exit, then reopen without reset and read the committed rows.
- Pause the reset before it changes the cluster. Kill the launcher and verify a competing launch cannot modify the profile until reset exits.
- Separately force a reset failure and a server start failure after reset. Check one attempt, startup failure and no backend in each case. Force a port conflict after a healthy probe and check zero resets.

Run `mise run desktop:build`, `pnpm --dir desktop test:backend` and `aa-exec -p playwright-chromium -- pnpm --dir desktop test:window` to verify normal startup and shutdown.

## Not selected

Desktop tests run separately. Only the bundled PostgreSQL 17 is affected. Docker, Go recovery, external engines and browser code are unchanged. Native Windows coverage follows in step 10.

## Selection

```tests
none
```

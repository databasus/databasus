# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| PostgreSQL startup and WAL reset | test:postgres | A reset could discard healthy WAL or fail to reopen the same cluster |
| Profile lock and service startup | test:backend, interruption experiments | A competing launch could write during reset or the backend could start too early |
| Electron startup, Quit and packaging | desktop:build, test:window | A missing recovery module or incorrect cancellation could prevent the packaged app from starting or closing |

On Linux x64 prepare the tools with `python3 scripts/desktop_tools.py`. Extend `pnpm --dir desktop test:postgres` on its disposable cluster. Check no reset during intact crash replay and ownership conflicts. After a checkpoint and shutdown, remove the required WAL segment. Require one logged reset, successful SQL with the original credentials and checkpointed rows, then a clean reopen without another reset.

Run these one-time experiments on disposable profiles. Always release held processes in cleanup.

- Pause a real single-user probe on intact WAL after it writes a negative PID. In separate runs cancel it, let it time out, and kill the launcher followed by the probe. In the last run verify refusal while the probe lives and leave its stale file in place. Each time require zero resets and no backend before exit, then reopen without reset and read the committed rows.
- Remove the server executable, then separately break a server-only shared library. Keep the reset tool runnable. Require startup failure, no reset and no backend. Restore the tools and read the committed rows.
- Pause the reset before it changes the cluster. Separately kill the launcher, quit and reach the deadline. Require an uncertain completion message on Quit and timeout. Verify no backend and no competing launch can modify the profile until reset exits.
- Separately force a reset failure and a server start failure after reset. Check one attempt, startup failure and no backend in each case. Force a port conflict after a healthy probe and check zero resets.

Run `mise run desktop:build`, `pnpm --dir desktop test:backend` and `aa-exec -p playwright-chromium -- pnpm --dir desktop test:window` to verify normal startup and shutdown.

### Linux x64 results

Before implementation, `pnpm --dir desktop test:postgres` failed at `pg_ctl start` after segment removal. After implementation it passed all five tests. Ordinary replay logged zero resets. The damaged cluster logged one, retained both checkpointed rows and reopened with no further reset. The build, `mise run desktop:lint`, three backend tests and two window tests passed.

`python3 -u -` ran disposable profiles through `node --input-type=module -e` with `withPostgres`. The harness counted reset warnings and recorded entry into the backend callback. No failed or interrupted launch reached that callback.

| Experiment | Resets per launch | Observation |
|---|---:|---|
| Cancel, time out or kill the probe and launcher | 0 | Reopened with committed rows intact |
| Occupy the port after selection during a healthy probe | 0 | Server start failed |
| Remove postgres or break its ICU library | 0 | Restoring the tool or library allowed normal reopen. Before the fix, loader exit 127 triggered one reset |
| Fail the reset or occupy the port before the post-reset start | 1 | Startup failed without retry |
| Kill the launcher, quit or reach the deadline during reset | 1 | A competing launch failed until reset exit. Quit and timeout reported uncertain completion |

With `aa-exec -p playwright-chromium -- xvfb-run -a` and Playwright, Quit during a held reset showed the warning and log path in the packaged app. Closing the dialog exited with status 1 while the reset remained alive.

## Not selected

Desktop tests run separately. Only the bundled PostgreSQL 17 is affected. Docker, Go recovery, external engines and browser code are unchanged. Native Windows coverage follows in step 10.

## Selection

```tests
none
```

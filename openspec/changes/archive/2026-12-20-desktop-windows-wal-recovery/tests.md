# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Recovery and PostgreSQL startup | Desktop Windows, PostgreSQL, backend and window journeys | A wrong exit decision can lose data, block startup or admit a second writer. |
| Windows fixture | Existing Windows conflict and restart journey | Missing WAL now triggers recovery. Preserve the refusal checks for a live owner. |
| Architecture | None | Documents the two platforms' common recovery policy. |

## Direct checks

After `mise run desktop:build`, run `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test` on Ubuntu x64. Copy the same build to [Windows x64](../../../docs/testing.md#native-windows-tools) and run `pnpm --dir desktop test` as an ordinary user.

Use disposable PostgreSQL 17 clusters and Unicode paths with spaces. Require zero resets on normal reopen, a live cluster with missing or conflicting PID, and successful crash replay with a committed row. Share missing-WAL checks with Linux only where this simplifies both journeys. In the Windows journey checkpoint the `commits` row, stop the cluster and truncate a required segment. Require failure without a reset on a short read. Then remove the segment. Require one logged reset with a data-loss warning. Authenticate with the saved password, read back `id = 1` and reopen cleanly without another reset.

Record these Windows checks separately on disposable copies. Every failed cluster startup must preserve settings, report the database log path and leave the backend stopped.

- Make the probe unavailable. Expect zero resets. Force reset failure separately and require exactly one attempt.
- Stall the probe after its negative PID record appears. In separate runs cancel startup, reach the probe's one-minute timeout and interrupt the probe externally. In the last run first release the launcher's copy of the lock in the disposable harness while the probe remains alive. Verify the child alone keeps the profile busy and a competing launch cannot write. In every run confirm probe exit and zero resets. Leave the stale negative PID record in place. Require ordinary recovery, the committed row and zero resets on reopen.
- Hold the selected port from another listener while the probe is suspended. Resume it and require a bind failure with zero resets. Repeat during a suspended reset with missing WAL. Require one cumulative reset, then release the port and reopen successfully.
- Suspend the reset process before it finishes. In separate runs reach the one-minute deadline and abort the startup signal used by Quit. The tray appears only after services start (`desktop/src/main.cjs:43-65`, `desktop/src/window.js:55-68`). Require uncertain completion without killing the child. Close the launcher and confirm its exit while the reset remains alive. A competing launch must report a busy profile without writing. Resume the reset, wait for exit and verify the profile reopens.

## Results

- The original Windows package failed only the updated missing-WAL case at server start. PostgreSQL 17.12 exited with 1 on external termination, 0 on normal recovery and 0xc0000409 with PANIC in InitWalRecovery on missing WAL.
- Before the diagnostic check, a short WAL read reached the backend callback. The corrected Windows test stopped without resetting, then recovered once after segment removal.
- A listener claimed the selected port during the probe and during reset. Both starts failed to bind, preserved settings and skipped the backend. Cumulative reset counts were zero and one. Reopening after releasing the port preserved the committed row without another reset.
- Windows x64 passed all seven applicable tests under an ordinary account with Unicode paths and spaces. Six Linux cases skipped. An early setup run hit a MariaDB client timeout. The original and rebuilt packages both passed the client check in the full runs.
- Linux x64 passed 11 tests with AppArmor and Xvfb. Two Windows cases skipped. Linux arm64 was built only.
- On disposable Windows x64 profiles, an unavailable probe, cancellation, external interruption and the one-minute timeout caused zero resets. A surviving probe alone blocked competing access. Reopening after interruption preserved the committed row. A failed reset stopped startup after one attempt.
- On both cancellation and timeout, the suspended reset outlived the launcher, blocked another launch and allowed reopening after resumption and exit. The isolated checks waited on the Windows process handle. During setup, polling by PID raced lock release and a separate run overlapping other PostgreSQL tests refused uncertain ownership. The failure checks verified unchanged settings and no backend callback. Windows UI Automation confirmed that a configuration error displayed the database log path without a reset or settings changes.

## Not selected

Desktop tests run [separately](../../../docs/testing.md#what-runs-separately). The runner has no Desktop selector. Linux arm64 is build-only. The Windows change leaves the Linux recovery decision intact. No other database version, application backend, web UI or Docker startup changes.

## Selection

```tests
none
```

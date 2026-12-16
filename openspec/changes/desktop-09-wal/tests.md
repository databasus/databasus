# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Replay, reset, copies, glossary and operator guide | test:window and test:postgres | Missing WAL must be distinguished from ordinary crash recovery |
| Control data and reset executable | suite scripts | The pinned programs must still match the server |
| Recovered installation consistency | TestPublishedState and TestServerLifecycle | A surviving key alone cannot prove publication survived |
| Shutdown and warning | window journey and interruption experiment | Relaunch must respect an active reset and preserve warnings |

Run `pnpm --dir desktop test:postgres` and `pnpm --dir desktop test:window` on Linux x64. Extend step 04's intact-WAL crash journey with rows before and after a checkpoint. Verify no pre-reset cluster copy or reset. Checkpoint, crash again and remove the required segment. Snapshot remaining WAL. With an unwritable destination require a copy-stage error, unchanged WAL and no reset before repairing access. Verify one automatic reset, retained private copy, rows, key and warning across Quit and reopen until acknowledged.

Use disposable copies for these isolated experiments and observe the actual processes.

- Present stale diagnostics, then current checkpoint evidence conflicting with the control data. Require zero resets and unchanged WAL in both cases.
- Hold the reset at entry. Verify an independent complete pre-reset cluster copy and durable warning already exist. Kill the launcher and attempt a competing launch. Require refusal without modification until reset exits. Release the held process in cleanup. Reopen and check the warning with both paths.
- Repeat with Quit during a held reset. Check bounded unsuccessful exit with an uncertain-completion message, no restart and a surviving locked reset. On failure verify retention, warning on reopen and no second reset despite acknowledgement. After successful reset force the next start to fail and observe exactly one restart with no further reset.
- In TestPublishedState use a matching key with a different completed operation marker. Require refusal before readiness or scheduling, then reopen with the matching pair.

## Not selected

No user database engine is involved. No new fault simulator or repeated installation for access checks. Desktop commands run separately.

## Selection

```tests
suite scripts
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestPublishedState|TestInterruptedPublication)$'
backend ./internal/app -run '^TestServerLifecycle$'
```

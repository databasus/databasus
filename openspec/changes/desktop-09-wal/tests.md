# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Replay, reset, copies, glossary and operator guide | test:window and test:postgres | Missing WAL must be distinguished from ordinary crash recovery |
| Reset utility | suite scripts | The packaged pg_resetwal must match the server |
| Recovered installation consistency | TestPublishedState, TestInterruptedPublication, TestStartupRecoveryConsumption and TestServerLifecycle | The shared startup check must accept a completed recovery on restart or upgrade and refuse a mismatched publication |
| Shutdown and warning | window journey and interruption experiment | Relaunch must respect an active reset and preserve warnings |

Run `pnpm --dir desktop test:postgres` and `pnpm --dir desktop test:window` on Linux x64. Extend step 04's intact-WAL crash journey with rows before and after a checkpoint. Verify no pre-reset cluster copy or reset. Checkpoint, crash again and remove the required segment. Snapshot remaining WAL. With an unwritable destination require an explicit checkpoint or REDO error in this startup's log, a copy-stage error, unchanged WAL and no reset. Restore access and verify one automatic reset, retained private copy, rows, key and warning across Quit and reopen until acknowledged.

Use disposable copies for these isolated experiments and observe the actual processes.

- Leave a checkpoint error in the previous log and cause an unrelated startup failure with invalid configuration. Separately deny read access to a required WAL segment. Require zero resets and unchanged WAL in both cases.
- A real access failure can abort before a checkpoint error or prevent copying. Reuse the missing-segment failure with readable files and a writable destination. Before the launcher reads the current log, append a permission diagnostic alongside the real checkpoint error. Repeat with an I/O diagnostic. Require refusal before copying, zero resets and unchanged WAL. Without the added diagnostic the same failure must reach recovery.
- Hold the reset at entry. Verify an independent complete pre-reset cluster copy and durable warning already exist. Kill the launcher and attempt a competing launch. Require refusal without modification until reset exits. Release the held process in cleanup. Reopen and check the warning with both paths.
- Repeat with Quit during a held reset. Check bounded unsuccessful exit with an uncertain-completion message, no restart and a surviving locked reset. On failure verify retention, warning on reopen and no second reset despite acknowledgement. After a successful reset force application startup to fail. Verify exactly one restart. Acknowledge the warning and reproduce the eligible WAL failure on reopen. Require no further reset until the application starts successfully.
- In TestPublishedState use a matching key with a different completed operation marker. Require refusal before readiness or scheduling, then reopen with the matching pair.

## Not selected

No user database engine is involved. No new fault simulator or repeated installation for access checks. Desktop commands run separately.

## Selection

```tests
suite scripts
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestPublishedState|TestInterruptedPublication|TestStartupRecoveryConsumption)$'
backend ./internal/app -run '^TestServerLifecycle$'
```

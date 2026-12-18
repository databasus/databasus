# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Replay, reset, copies, glossary and operator guide | test:window and test:postgres | Missing WAL must be distinguished from ordinary crash recovery |
| Recovered installation consistency | TestDesktopProfile, TestPublishedState, TestInterruptedPublication, TestStartupRecoveryConsumption, TestServerLifecycle and test:window | Pending publication and key checks precede the Desktop marker check. A mismatch must prevent readiness and scheduled work |
| Shutdown and warning | test:backend, window journey and interruption experiment | Launcher loss and normal shutdown must preserve profile exclusion, active resets and warnings |

On Linux x64 run `pnpm --dir desktop test:postgres`, `pnpm --dir desktop test:backend` and `pnpm --dir desktop test:window` separately. Extend step 04's intact-WAL crash journey with rows before and after a checkpoint. Verify no pre-reset cluster copy or reset. Checkpoint, crash again and remove the required segment. Snapshot remaining WAL. With an unwritable destination require a newly appended checkpoint or REDO error in `postgres.log`, a copy-stage error, unchanged WAL and no reset. Restore access. Verify compatibility by observing one successful reset with the bundled pg_resetwal and restart of the bundled server. Check retained private copy, rows, key and warning across Quit and reopen until acknowledged.

Use disposable copies for these isolated experiments and observe the actual processes.

- Leave an earlier checkpoint error in the same `postgres.log` and fail startup with invalid configuration. Separately deny read access to a required WAL segment. Require zero resets and unchanged WAL in both cases.
- Reuse the missing-segment failure with a writable destination. Before the launcher reads the new entries, replace the log with a copy containing the same error to invalidate the boundary. Separately append a permission or I/O error alongside the real checkpoint error, one case each. Real access failures can abort before both messages appear. Require refusal before copying, zero resets and unchanged WAL in every case. The unmodified failure must reach recovery.
- Hold the reset at entry. Verify an independent complete pre-reset cluster copy and durable warning already exist. Kill the launcher and attempt a competing launch. Require refusal without modification until reset exits. Release the held process in cleanup. Reopen and check the warning with both paths.
- Repeat with Quit during a held reset. Check bounded unsuccessful exit with an uncertain-completion message, no restart and a surviving locked reset. On failure verify retention, warning on reopen and no second reset despite acknowledgement. After a successful reset force application startup to fail. Verify exactly one restart. Acknowledge the warning and reproduce the eligible WAL failure on reopen. Require no further reset until the application starts successfully.
- In TestPublishedState exercise the post-migration check for an unresolved Desktop reset with a completed journal and matching key but no active recovery marker. Require refusal.
- Extend step 08's `test:window` reopen after a completed recovery. With a reset unresolved, keep the key, substitute a different operation ID in the active marker and leave a scheduled backup due. Observe the backend control channel through exit. Reopen once without correcting the marker. On both attempts require an inconsistency error, no readiness, no backup run and retention of the pre-reset copy. Restore the matching marker and reopen. Require readiness and observe the due backup start.

## Not selected

Exclude the Docker named-volume upgrade in TestRecoveryCycle. Only Desktop with an unresolved WAL reset runs the new comparison, after migrations. The shared pre-migration path stays unchanged. No user database engine is involved. Desktop commands run separately.

## Selection

```tests
backend ./cmd/databasus -run '^TestDesktopProfile$/^resumes_only_a_confirmed_recovery$'
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestPublishedState|TestInterruptedPublication|TestStartupRecoveryConsumption)$'
backend ./internal/app -run '^TestServerLifecycle$'
```

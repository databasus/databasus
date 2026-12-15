# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Logical and physical planners | `TestPlanRestore` and `TestPlanPhysicalRestore` | Separate the unchanged estimates from assigned budgets. Cover CPU and index limits, metadata gaps, rounding, physical copies and WAL, and rejection when an estimate exceeds free disk. |
| Claim service, per-agent locking and reservation writes | HTTP tests in the root `verification` package | Reproduce #967 and its logical counterpart with 10 and 24 GiB. Check the 34434 and 31786 MiB WAL cases above the 40 GiB agent's share. Obtain the 65000 and 70000 MiB reservations from real assignments so a wrong stored limit affects the next claim. Exercise shares, zero concurrency, exact fit, mixed claims in both orders, overlapping requests, heartbeat eligibility and release after every exit from running. Protocol, stream, cancellation, retry, scheduler, diagnostic and notification scenarios also claim work through this path. |
| Agent contract descriptions and regenerated server and client | Verification HTTP tests and `internal/agent/api.TestClaimVerification` | Check that an agent can still decode the limit and job count and that the server emits the agreed fields. Backend lint checks generation. |
| Disk exhaustion comment in `internal/agent/restore` | `TestIsDiskExhausted` | The documented no-space error path still recognizes tool failures before the watcher fires. |
| Agent runner tests and explanation of the assigned ceiling | `TestDiskWatcher`, `TestExecuteJob` and `TestPhysicalVerification` | Observe the reported usage below the budget and cancellation at the actual budget. Check the recorded restore command for two assigned jobs on eight CPUs, exercise both physical limits and interrupt the recovery script during chain assembly. Preserve the distinct failure reports for the two methods and the script running out of space. |
| Server assignments consumed by the agent | `internal/agent/e2e/...` | Exercise both restore methods with a real agent, including TimescaleDB and the gateway's deliberately reduced budgets. A wrong limit or changed job count can fail the restore or change its verdict. |
| Glossary and specification examples | Claim and planner cases above | The numerical examples distinguish admission from enforcement. The documents have no separate executable checks. |

## Not selected

- No separate engine tests. The allocation has no version branch and the engine tools, backup sizes and recovery script stay unchanged. Agent end-to-end coverage includes logical PostgreSQL 12 through 19 and physical 17 and 19. Physical 18 uses the same allocation. Other database engines do not use these verification planners.
- No migration or upgrade suite. Existing running reservations are read as stored. The claim tests include a previously assigned amount that differs from a fresh share. There is no schema change or backfill.
- No additional agent packages or Podman run. Container setup, disk probes, transport and flags stay unchanged. The selected runner and agent tests cover consumption of the limit under Docker.
- No browser, frontend or website suites. Only the agent contract describes these assignment fields. User operations and screens do not change.

## Selection

```tests
backend ./internal/modules/verification/internal/verifications -run ^TestPlan(Physical)?Restore$
backend ./internal/modules/verification
backend ./internal/agent/api -run ^TestClaimVerification$
backend ./internal/agent/restore -run ^TestIsDiskExhausted$
backend ./internal/agent/runner -run ^Test(ArchivePreparation|DiskWatcher|ExecuteJob|PhysicalVerification)$
backend ./internal/agent/e2e/...
```

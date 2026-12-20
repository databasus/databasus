# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Agent startup | `internal/agent/start`, `internal/agent/e2e/...` | The agent creates a stateless verifier. Check startup and run the real agent with the new wiring. |
| Required reads in both verification methods | `internal/agent/e2e/...` | The real agent must still restore, collect results and clean up. TestVerifyBackup exercises logical PostgreSQL 12 through 19. TestVerifyPhysicalBackup covers 17 and 19, including catalog, manifest and checksum failures. |
| Physical summary and job logger | `internal/agent/runner` | TestPhysicalVerification drives the real summary against the container fixture. A timeout during role lookup or on a later database must preserve session restrictions and completed results. Exhaustion must name the database and retain backup rejection. |
| Logical size and optional statistics | `internal/agent/verifier`, `internal/agent/runner` | TestCollectStats checks final errors and partial statistics. TestExecuteJob runs the real collector through recovery and checks the reported size, absence of a probe, single optional read and job identity on both warnings. Probe and runner tests distinguish unreachable databases from responsive ones after a failed size check. |
| Job identity on retries | `internal/agent/runner` | Capture both methods' retry warnings in the runner using the real summary and logical verifier. Compare `job_id`, `job_name` and `verification_id` with the same job's restore planning record and assignment. A process-wide logger would lose these fields. |
| Connection classification, deadlines and logs | `internal/agent/psql` | A false match could repeat a failed command. Check actual command arguments, timeout environment, elapsed waits, final error identity, interruption, log fields and credential exclusion. |
| Shared command execution | `internal/agent/container`, `internal/agent/restore`, `internal/agent/psql` | Startup, TimescaleDB setup, owner roles and restore statements use the same command path. They must retain their existing budgets and execution counts. |

A real restore cannot reliably stall only the second database handshake or cancel exactly between attempts. Reuse the existing container command fixtures for these external failures. Use Go's virtual time in `testing/synctest` for the two pauses, command deadlines and cancellation. Cover a matching timeout followed by success or a permanent error, three timeouts, and misleading text with the same exit code. Keep the existing real restore scenarios as the check on actual client and image behavior.

## Not selected

- No PostgreSQL versions are filtered out of the agent suite. The policy has no version branch. The physical suite exercises both ends of its supported range.
- The standalone physical restore tests exercise the server liveness script. The summary runs through the runner tests. The script, startup loop and recovery tools are unchanged.
- Server module and backup creation suites exercise scheduling, storage and report processing. Their code, contracts and final classification rules are unchanged. The agent suite sends real reports to the backend.
- No changes to the UI, image builds, migrations or other database engines. Podman uses the same container API and its separate host setup is outside the Docker run.

## Selection

```tests
backend ./internal/agent/e2e/...
backend ./internal/agent/start
backend ./internal/agent/runner
backend ./internal/agent/verifier
backend ./internal/agent/psql
backend ./internal/agent/container
backend ./internal/agent/restore
```

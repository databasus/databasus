# Proposal

## Why

The verification agent restores a PostgreSQL backup in an isolated container and checks whether it can read the restored data. In [issue #982](https://github.com/databasus/databasus/issues/982), one connection timed out after five seconds during the final checks. The physical verification failed almost 16 hours into the run. The cause of the delay is unknown.

Logical verification has the same exposure. If the connection for the required database size query times out, a successful follow-up health check can lead the server to reject the backup. Retrying that read in the restored database gives the agent a chance to finish without repeating the restore.

## What Changes

- Allow 30 seconds to connect for each required read after recovery of a physical cluster or logical restore of a database. Retry only a confirmed connection timeout, with two seconds between attempts and three attempts total per read.
- Keep the restored container, completed checks and full SQL time limit. Use the job logger for retries and optional statistics. Honor cancellation during both connection attempts and waits.
- Keep the existing failure handling after the last attempt or any other error. A persistent delay can cost 94 seconds in connection timeouts and waits per read, plus command overhead.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-verification` defines the shared retry policy and when the logical database size check uses it.
- `physical-backup-verification` applies that policy to every required cluster summary read and defines when a connection failure rejects the backup.

## Impact

Both methods use the verification agent's PostgreSQL client. The two deltas cover one behavior with different failure paths. The change follows `AGENTS.md` and `backend/AGENTS.md`. Estimate 280 handwritten lines across the client, physical summary and logical verifier (115), their wiring and logging (25), and tests (140). No new dependencies or changes to public APIs, configuration, schemas or stored data.

Size rationale: Both restore paths share one retry loop and one runner fixture for checking job identity. The tests reuse existing command fixtures and virtual time. Further cuts would lose coverage of ambiguous client errors, cancellation, preserved session settings or the different final verdicts for physical and logical backups.

Out of scope

- User settings, new verification statuses and changes to server retries.
- Startup polling, retries of optional statistics, restore commands, health probes and retries of SQL failures.
- New dashboards, collecting server logs and changes to container isolation.

Change baseline: 1bd9f36e39818724b8c35930a2580384af9df774

Owned paths:
- backend/internal/agent/physicalrestore/summary.go
- backend/internal/agent/psql/client.go
- backend/internal/agent/psql/client_linux_test.go
- backend/internal/agent/runner/fake_cluster_container_linux_test.go
- backend/internal/agent/runner/fakes_linux_test.go
- backend/internal/agent/runner/interfaces_linux.go
- backend/internal/agent/runner/job_execution_linux.go
- backend/internal/agent/runner/physical_verification_linux.go
- backend/internal/agent/runner/physical_verification_linux_test.go
- backend/internal/agent/runner/runner_linux_test.go
- backend/internal/agent/start/start_linux.go
- backend/internal/agent/verifier/verifier.go
- backend/internal/agent/verifier/verifier_linux_test.go

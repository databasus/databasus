# Design

## Context

See [the incident and scope](proposal.md#why). The agent runs each query through a separate `psql` process inside the isolated restore container. The client sets a five-second connection limit and gives the container command the SQL limit plus ten seconds. It turns every nonzero exit into `ErrQueryFailed` (`backend/internal/agent/psql/client.go:18-25,75-90,110-120`).

The [verification agent architecture](../../../docs/architecture.md#verification-agent) and [backend rules](../../../backend/AGENTS.md#verification-agent) require container API access and agent-local dependencies. Follow the backend error and logging rules for typed error handling, contextual logging and redaction.

## Goals / Non-Goals

Give required reads one shared retry policy. Keep the decision to retry next to the command result, where the exit code and diagnostic are still separate. Leave the runner in charge of the final verdict and the server in charge of reassigning work.

## Decisions

### Opt in at each required read

Keep one command builder and executor in the agent's `psql` package. Expose a distinct operation for a required single-value read. Use it for the role lookup, recovery state, WAL position, database list and individual database summaries (`backend/internal/agent/physicalrestore/summary.go:62-124`). Preserve the role, database and session restrictions on every attempt. In logical verification use it only to read the size. Share integer parsing with optional reads, which retain their current policy (`backend/internal/agent/verifier/verifier.go:75-149`).

A retry around the entire summary would repeat completed work. Changing every client call would also affect readiness, optional statistics, role creation and TimescaleDB operations (`backend/internal/agent/psql/client.go:54-72`, `backend/internal/agent/restore/archiveownerroles.go:55-68`, `backend/internal/agent/restore/timescaledb.go:15-25`). A persistent host connection would cross the container boundary and still could not check every database in one session.

### Recognize a connection timeout before formatting the error

Both paths use one loopback endpoint (`backend/internal/agent/container/container.go:41-45`, `backend/internal/agent/physicalrestore/paths.go:23-24`). Set the client message locale to C for these reads. Require a completed command with exit code 2, empty standard output and exactly the connection diagnostic below, allowing a trailing newline and matching the actual host and port.

```text
psql: error: connection to server at "127.0.0.1", port 5432 failed: timeout expired
```

Local PostgreSQL 12.22, 17.12 and 19.0 clients produced this response against a loopback listener that never replied. The [exit status](https://www.postgresql.org/docs/19/app-psql.html#APP-PSQL-EXIT-STATUS) alone also covers lost connections. A substring could match server output. Treat any other diagnostic, execution error, interrupted command or SQL failure as final. Never parse a wrapped Go error. Return the final error with its existing identity and diagnostic so callers can still use `errors.Is` and `errors.As`.

### Bound each attempt and keep failure handling intact

Use the [connection limit](https://www.postgresql.org/docs/19/libpq-connect.html#LIBPQ-CONNECT-CONNECT-TIMEOUT) independently of the server's statement timeout. Allow each command 30 seconds for connection plus the full statement limit and existing ten-second grace. That gives 70 seconds for the logical command and 340 for a physical command. Raising the connection limit alone would leave only ten seconds for a logical query after a slow connection.

Derive each attempt from the job context, release it before the next wait and check cancellation before launching a command. Wait on a two-second timer or job cancellation only when another attempt remains. A cancelled container call can leave a process running (`backend/internal/agent/psql/client.go:22-24`), so never retry an execution deadline. Three connection timeouts and two waits account for 94 seconds per read, excluding command overhead. There is no new limit on the entire verification.

### Identify the job in both retry paths

The original verifier received a process-wide logger (`backend/internal/agent/start/start_linux.go:98`). It cannot distinguish concurrent jobs checking the same database. The runner already attaches `job_id`, `job_name` and `verification_id` to each job's logger (`backend/internal/agent/runner/job_execution_linux.go:36-58`).

Pass `spec.Logger` to the physical summary and to every tier of the logical stats collector (`backend/internal/agent/runner/physical_verification_linux.go:49`, `backend/internal/agent/runner/job_execution_linux.go:464`). Group the logical collection inputs in a request struct and update the internal collector interface, callers and test double together. Remove the process-wide logger from the verifier. Each call uses its own job logger for retry warnings and skipped statistics so concurrent jobs retain their identifiers. Emit a contextual warning with the database, next attempt number, elapsed milliseconds of the previous attempt and a fixed reason. Raw command output could expose data. Keep the existing redaction layer.

On exhaustion, keep the physical database error and the logical health probe (`backend/internal/agent/runner/physical_verification_linux.go:154-190`, `backend/internal/agent/runner/job_execution_linux.go:464-505`). Reclassifying every timeout as an agent failure could trigger another full restore.

## Risks / Trade-offs

- A client with a different diagnostic will fail immediately. Keep the match strict and cover the supported output and misleading messages in tests.
- Several slow reads can accumulate delays. Each has a finite attempt count, earlier job deadlines still win and retries are visible in the agent log.

# Design

## Context

The motivation is in the Why section of proposal.md. Paths below are relative to `backend/internal/agent/`, and the line references describe the code before this change.

How the agent works with the container before this change:

- For each attempt the agent creates a bridge network labeled with the agent and the verification (`container/manager.go:149-162`, `container/leftovers.go:68-84`). The network is deliberately not `Internal`: Docker disables port publishing on internal networks, and the agent needs the port (`container/dockerengine.go:158-178`).
- The container publishes port 5432 on the host's `127.0.0.1` with a random number (`container/dockerengine.go:215-236`). The agent learns the number after the start (`container/manager.go:185-191`).
- Commands inside the container already go through exec:
  - writing the dump with `dd` (`restore/restorer.go:24-43`);
  - `pg_restore` (`restore/restorer.go:45-99`), which connects to `127.0.0.1:5432` from inside the container (`container/container.go:44-49`);
  - reading the dump's TOC for the owner roles (`restore/archiveownerroles.go:24-40`);
  - measuring disk usage with `du` (`container/container.go:58-70`).
- The exec result is the `ExecResult` type in `restore/dto.go:10-14`. It is returned by `ExecRunner` (`restore/interfaces.go:8-10`), `PostgresContainer.Exec` (`container/container.go:37-42`), `DockerEngine.Exec` and the runner's container interface (`runner/interfaces.go:16`).
- pgx in the agent process reaches the database through the published port in five places:
  - waiting for readiness (`container/manager.go:193`, `:235-283`);
  - creating the owner roles from the dump's TOC (`restore/archiveownerroles.go:110-121`);
  - the TimescaleDB steps before and after the restore (`restore/timescaledb.go:13-35`);
  - collecting statistics (`verifier/verifier.go:71-138`);
  - the `ProbeConnAlive` probe after a failed step (`verifier/verifier.go:140-154`). The runner keeps it in the `connAlive` field (`runner/runner.go:58`, `:94`) and uses it to tell an environment failure from a broken backup (`runner/job_execution.go:442-470`).
- Leftover cleanup removes containers, then networks: before an attempt by the agent and verification labels, at startup by the agent label (`container/leftovers.go:25-66`, `container/purge.go:8-28`).
- The `TestVerifyBackup` scenarios run sequentially with a `tparallel` suppression, because each scenario's agent creates a network and a simultaneous start exhausts Docker's address pools (`e2e/verify_backup_test.go:19`).

Constraints from the "Verification agent" section of `backend/AGENTS.md`: the agent talks to containers only through the Docker Engine API, which Podman also serves, and imports only `lib`, `engines` and the generated agent client. The agent runs no external processes on the host: everything that runs in the container goes through the exec API.

## Goals / Non-Goals

**Goals:**

- The restore container has no network besides loopback and no published ports.
- Every check the agent makes today works through exec with the same result: the same statistics fields, the same rules for ignored errors, the same distinction between an environment failure and a broken backup.
- The network and port code is removed entirely.
- The `TestVerifyBackup` scenarios run in parallel, because the only reason for their sequential run disappears.

**Non-Goals:**

- Changing the set of checks or the format of the report to the server.
- Other container restrictions and other runtimes.

## Decisions

### 1. The container is created with `NetworkMode: none`

The container creation request sets the network mode `none` and has no `PortBindings` or `ExposedPorts`. In this mode Docker and Podman leave the container only loopback. `pg_restore` and `psql` connect to `127.0.0.1` inside the container, so loopback is enough.

Rejected alternatives:

- **A network with `Internal: true`.** It blocks outbound access, but Docker then publishes no ports, and without a network the agent needs no port anyway. An extra network remains that has to be created and cleaned up and that takes an address pool.
- **Keep the network and close outbound access with iptables rules.** The agent does not manage the host firewall, and the rules work differently on Podman and in rootless modes.

### 2. The exec result type moves to its own package

The new `containerexec` package holds `Result` (formerly `restore.ExecResult`) and the `Runner` interface with an `Exec` method (formerly `restore.ExecRunner`). `restore`, the new `psql` package, `container` and `runner` use it. `restore.ExecResult` and `restore.ExecRunner` are removed, and every implementation and fake returns `containerexec.Result`.

The package is needed because `restore` imports `psql`, and `psql` must accept what `PostgresContainer.Exec` returns. If the type stayed in `restore`, `psql` could not name it without an import cycle. A result type of its own in `psql` does not work either: Go has no covariant return types, so `PostgresContainer` would not satisfy such an interface.

Rejected alternatives:

- **Put the type in `psql`.** The exec result has nothing to do with `psql`: `dd`, `du` and `pg_restore` return it too.
- **An adapter around the container for `psql`.** An extra layer for what moving one type solves.

### 3. SQL runs through `psql` inside the container

The `psql` package runs `psql -X -A -t -q -v ON_ERROR_STOP=1 -h 127.0.0.1 -p 5432 -U <user> -d <db>` in the container and passes the password through `PGPASSWORD` in the exec environment, as `pg_restore` already does. The package has one output mode: the value of one row and one column. The table list for the statistics is wrapped in `SELECT coalesce(json_agg(t ORDER BY t.row_count DESC), '[]') FROM (...) t`, read in the same scalar mode and parsed with `encoding/json`. The server escapes names with commas, quotes and newlines. A set of statements (owner roles, TimescaleDB steps) goes in one call with `ON_ERROR_STOP`, so an error in the first statement stops the rest, as the loop in `restore/timescaledb.go:28-32` did. Every verification image has `psql`.

The readiness query from decision 4 lives in the same package. Waiting for readiness in `container` and the liveness probe in `verifier` use it.

Rejected alternatives:

- **pgx over an exec stream.** pgx can connect through its own dial function. It could be wired to an exec in which a process inside the container forwards bytes to `127.0.0.1:5432`. But the image has no `socat` or `nc`, which leaves the `/dev/tcp` trick in bash. Besides, an exec stream without a TTY multiplexes stdout and stderr, and it would have to be demultiplexed. pgx's typed results are not worth it: the queries are few and return numbers and short strings.
- **`--csv` mode for the table list.** A second output mode with its own parsing and escaping tests, while `json_agg` gives the same as one scalar value.
- **A Unix socket in a directory shared with the host.** It breaks the "no host directory in the container" requirement of `verification-container-resources`, and in modes with user namespaces the socket's permissions depend on the host setup.
- **A small binary of our own inside the container.** It would have to be copied into every container and built for both architectures, while the image already has `psql`.

### 4. Readiness is checked with `SELECT 1` over TCP loopback

Waiting for readiness runs the readiness query in a loop: `SELECT 1` through `psql` to `127.0.0.1`, each attempt bounded by its own timeout. The error of the last attempt that finished before the timeout goes into the failure message, as the error of the last ping did (`container/manager.go:243-271`). The existing secret redaction strips the password from the output.

The connection goes over TCP, not through the Unix socket. During initdb the official image's entrypoint starts a temporary server that listens only on the Unix socket, and then restarts PostgreSQL. A query through the socket could get an answer from the temporary server and declare readiness before the restart. The temporary server does not listen on TCP, so an answer over `127.0.0.1` comes only from the real one.

Rejected alternative: **`pg_isready`**. It does not check the login, and the requirement about an unreachable database names a rejected login as one of the causes to show.

### 5. The server bounds query time, not the agent's context

Cancelling an exec API call does not kill the process inside the container, so a context timeout no longer interrupts a long `ANALYZE` or statistics query. Each `psql` call gets a `statement_timeout` through `PGOPTIONS` equal to the step's previous timeout: `queryTimeout` for queries and the computed `ANALYZE` budget for the analysis (`verifier/verifier.go:19-23`, `:96-110`). The agent's context still bounds the wait for the exec answer, at the statement timeout plus a short grace period. The verification as a whole ends with the container's removal, which stops everything left in it.

Rejected alternative: **coreutils `timeout` before `psql`.** It kills the client, but the query on the server runs to the end, and it is the query that has to stop.

### 6. The database liveness probe is one readiness query

`ProbeConnAlive` is renamed to `IsRestoredDatabaseAlive`, and the runner's `connAlive` field to `isRestoredDatabaseAlive`. There is no longer a connection to check: the predicate asks whether the restored database answers. It takes the container's exec runner and runs the readiness query from decision 4 once.

An error of the exec itself (the container is gone, the engine does not answer) and a non-zero `psql` exit code both mean "the database is unreachable", and the runner treats such a step as an environment failure, as before. A live database with a query error still means a broken backup.

### 7. The network code is removed, and leftover cleanup covers only containers

`CreateNetwork`, `RemoveNetwork`, `ListManagedNetworks`, `HostPort`, `prepareAttemptNetwork`, the `NetworkID` field of `SpawnSpec`, `GetVerifierConn` and the split into two connections in `PostgresContainer` are removed. One connection from inside the container remains. Before an attempt the agent still removes the container of the earlier attempt: the container name `databasus-verif-<id>` repeats on a retry and would otherwise block creation.

The new version does not remove networks left by crashed jobs of earlier agent versions. By the root `AGENTS.md` rule on compatibility, no transition code is written. The commit message gives the command `docker network prune --filter label=databasus.verification.agent_id`, which removes them.

Rejected alternative: **keep cleanup of labeled networks at startup for one more release.** That is exactly the transition layer the rule forbids without an explicit request from the user. An abandoned network does not disturb verifications. It only takes an address pool.

### 8. The `TestVerifyBackup` scenarios run in parallel

The `tparallel` suppression is removed, and every scenario calls `t.Parallel()`. No other reason for a sequential run exists: each scenario's source lives in its own container, verification resources carry their own agent ID, and address pools are no longer used. The package is already registered in `backend/test-slow-packages.txt`, so the test runner limits its overlap with other heavy packages.

Rejected alternative: **keep the sequential run and find a new reason for it.** There is no honest reason, and a sequential run only lengthens the test run.

### 9. Documentation

- The "Verification agent" section of `docs/architecture.md` gains an isolation item: the restore container has no network, and the agent works with the database through exec, because a restore runs code from the backup with superuser rights.
- In `docs/testing.md`:
  - the item saying the agent takes networks from Docker's default address pools (line 88) is removed;
  - the concurrency item (line 296) says the `TestVerifyBackup` scenarios run in parallel;
  - the cleanup item (line 297) speaks of containers;
  - the upgrade test cleanup item (line 471) is matched with the new cleanup: the earlier agent version still leaves networks, the current one only containers.

## Risks / Trade-offs

- [Parsing `psql` text output is more fragile than pgx's typed results] → `-X` disables `psqlrc`, `-A -t` give one value without decoration, and the table list arrives as one JSON value; unit tests pin the parsing.
- [Each query costs a separate exec and a `psql` start] → there are a handful of queries per verification, and the readiness loop polls at the previous interval; the overhead is tens of milliseconds per call.
- [The container engine sees the password in the exec description] → the `pg_restore` password is already passed this way; the container is disposable, and the password is random and lives only until the container is removed.
- [Abandoned networks of earlier versions stay on hosts] → the cleanup command is in the commit message; they do not affect verifications.
- [A query that outlived the context's cancellation keeps loading the container] → the server-side `statement_timeout` and the container's removal at the end of the job.
- [Parallel scenarios start many PostgreSQL servers at once and hit timeouts on a weak machine] → if a run shows such timeouts, the cause is fixed per the root `AGENTS.md` rule on flaky tests rather than by bringing the suppression back.

## Migration Plan

The server and the `agent.yaml` contract do not change, so agents of earlier versions and the new one work with the same server. The agent updates itself at the next version check. Rolling back means the earlier agent version: it creates networks again and cleans up its own leftovers.

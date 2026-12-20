# Design

## Context

The launcher already checks ownership and holds the profile lock ([architecture](../../../docs/architecture.md#configuration)). Docker separates opening the cluster from binding the server port (`docker/start.sh`, `open_postgresql_cluster_with_recovery`).

## Goals / Non-Goals

Keep recovery in the Desktop launcher under root `AGENTS.md`. Leave fresh setup and reuse of a running server unchanged.

## Decisions

Before `pg_ctl start` on an existing stopped cluster, run the bundled `postgres --single -D postgres -c jit=off postgres` with empty stdin. Let both the probe and reset inherit the profile lock as the backend does. Append diagnostics to the private PostgreSQL log. This isolates opening failures from port conflicts without parsing the shared log.

[Single-user PostgreSQL writes a negative PID](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/backend/utils/init/miscinit.c#L1350). Under the profile lock, extend the existing ownership check to recognize this record even after launcher death. Require a safe file, matching cluster path, no process with the absolute PID and no process using the directory. Refuse live or uncertain owners. On reopen let PostgreSQL replace the stale file during ordinary recovery.

Only PostgreSQL failure (exit 1) or a panic (SIGABRT on Linux) permits a reset. This excludes loader failure (exit 127), cancellation and timeout. Confirm child exit and repeat the ownership check. Remove a stale file before reset only if it identifies that probe.

Log the data loss risk and run the bundled `pg_resetwal -f postgres` once. On success go straight to the existing server start. Docker opens the cluster again before rotating its password. Desktop keeps its password, so the normal start suffices. Use the existing startup error dialog on failure.

Stop waiting after one minute or on Quit. Leave the reset running with the lock and report uncertain completion through the existing startup dialog.

## Screens

```text
Databasus could not start
Internal database recovery may still be running. Wait before reopening Databasus.
PostgreSQL log: <path>
[Close]
```

## Risks / Trade-offs

A configuration error can also fail the probe. As in Docker, the reset can discard valid WAL. [PostgreSQL warns](https://www.postgresql.org/docs/17/app-pgresetwal.html) that data can remain inconsistent even when startup succeeds. Each new launch tries ordinary recovery first and keeps no record of earlier attempts beyond the log.

# Design

## Context

Docker checks for `databasus` on every start (docker/start.sh:523–535,559–566). Desktop publishes settings after PostgreSQL starts (desktop/postgres.js:86–91). Only the test launcher creates the database (desktop/backend-launcher.js:14).

## Goals / Non-Goals

Keep process ownership in Electron and startup wiring in `internal/app`. PostgreSQL operations belong in `internal/engines/postgresql/internaldb` (backend/AGENTS.md, docs/architecture.md:41–52). Console commands still require a running database.

## Decisions

In backend/internal/app/lifecycle.go:20–26, let recovery finish first so a failed publication stops startup before creation. Only the managed Desktop server then checks the selected cluster through its `postgres` maintenance database. Reuse the database listing and maintenance operations in backend/internal/engines/postgresql/internaldb/staging_database.go:105–139. Match the exact name, even when staging databases exist. Create only the missing database. Propagate cancellation and errors.

Using the existing Go driver keeps the password out of additional child processes. Running Docker's `psql` command from Electron would extend credential access beyond the tools allowed by `runtime-configuration`.

The database itself determines whether creation is needed. A setup marker could block a safe retry. Leave migrations and key loading in backend/internal/app/app.go:82,119 so both modes follow the same rules.

## Risks / Trade-offs

- If the database is lost, Desktop creates an empty one. A new master key cannot decrypt old credentials. Recovery requires an instance backup and its original key.
- An interruption before settings publication can leave an unusable cluster → retain the existing profile checks. For `desktop-09-wal`, published settings indicate a prior successful PostgreSQL start only. They do not prove application readiness or authorize a WAL reset on their own.

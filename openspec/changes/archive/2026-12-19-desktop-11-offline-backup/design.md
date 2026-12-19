# Design

## Context

`desktop/tests/window.test.js:58` checks hiding and reopening the window. `backend/cmd/databasus/desktop_backups_test.go:24` covers manual backups. Neither checks that scheduled work continues while the window is hidden as required by `docs/architecture.md:336`.

## Goals / Non-Goals

Exercise scheduled backup and restore in the packaged application with normal network access. Leave engine compatibility to the Go suites.

## Decisions

Reuse `withWindow` from `desktop/tests/window.test.js:17` and `withPostgres` and `sql` from `desktop/tests/backend-cluster.js`. A separate temporary profile keeps the source and target databases isolated from Desktop's internal cluster. The fixture supplies the loopback port and password, so the operator needs no database setup or Docker access.

## Risks / Trade-offs

The smoke test covers only bundled PostgreSQL 17. It does not check connections to independently installed servers.

# Design

## Context

scripts/desktop/README.md:24 describes the tool layout. docs/architecture.md:546 puts the PostgreSQL process under launcher control.

## Goals / Non-Goals

Manage the PostgreSQL process in Electron. Leave SQL to the backend.

## Decisions

Use bundled initdb with SCRAM and a private temporary password file, then pg_ctl status/start/stop with fixed local-only options and bounded waits. Serialize changes with one profile lock. Check the surviving process, executable, data directory and port before reuse or stop. Keep a separate log for each startup attempt.

If the saved port is busy and the PID file is missing, use the same OS process checks to rule out a live PostgreSQL server for this data directory before switching ports. A missing file alone cannot prove the server stopped. Avoid configuration parsing, cluster_name and redundant PID or system identifier records.

## Risks / Trade-offs

Conflicting evidence → keep settings and explain how to retry. Manual cluster replacement is unsupported and cannot be recognized by its original identifier.

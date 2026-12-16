# Design

## Context

scripts/desktop/README.md:24 describes the tool layout. docs/architecture.md:546 puts the PostgreSQL process under launcher control.

## Goals / Non-Goals

Manage the PostgreSQL process in Electron. Leave SQL to the backend.

## Decisions

Use bundled initdb with SCRAM and a private temporary password file, then pg_ctl status/start/stop with fixed local-only options and bounded waits. Serialize changes with one profile lock. Check the surviving process, executable, data directory and port before reuse or stop. On a busy port with no process record require a clean shutdown from pg_controldata before switching. Separate the current log. Avoid configuration parsing, cluster_name and redundant PID or system identifier records.

## Risks / Trade-offs

Conflicting evidence → keep settings and explain how to retry. Manual cluster replacement is unsupported and cannot be recognized by its original identifier.

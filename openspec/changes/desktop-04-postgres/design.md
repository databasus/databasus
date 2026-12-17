# Design

## Context

[Desktop runtime requirements](../../../assets/tools/README.md#desktop-runtime-requirements) describe the tool layout. docs/architecture.md:546 puts the PostgreSQL process under launcher control.

## Goals / Non-Goals

Manage the PostgreSQL process in Electron. Leave SQL to the backend.

## Decisions

Use bundled `initdb` with SCRAM and a private temporary password file. Use bounded `pg_ctl start` and `pg_ctl stop` with local-only server options. Keep a separate log for each startup attempt.

Under one profile lock, use OS process information to verify the executable, data directory and port before reuse or shutdown. Before starting a server or changing ports, confirm that no PostgreSQL process uses the directory, even if the saved port is free. A missing PID file alone cannot prove this. Avoid configuration parsing, cluster_name and redundant PID or system identifier records.

## Risks / Trade-offs

Conflicting evidence → keep settings and explain how to retry. Manual cluster replacement is unsupported and cannot be recognized by its original identifier.

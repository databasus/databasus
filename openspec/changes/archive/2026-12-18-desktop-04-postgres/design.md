# Design

## Context

[Desktop runtime requirements](../../../assets/tools/README.md#desktop-runtime-requirements) describe the tool layout. The launcher owns the private profile (docs/architecture.md:324). Step 03 already checks access, locks the profile and prepares settings (desktop/profile.js:30–103).

## Goals / Non-Goals

Manage the PostgreSQL process in Electron. Leave SQL to the backend.

## Decisions

For first setup only, run bundled `initdb --username=postgres` with SCRAM. The backend connects as `postgres` regardless of the OS account (backend/internal/lib/config/desktop.go:113). Create the temporary password file directly in the private profile. Reuse the profile directory and file checks before writing the generated password to the new empty file. Pass only the path via `--pwfile` and remove the file on every exit, including failure and cancellation.

Under the existing profile lock, verify the executable, data directory and port through the OS before reuse or shutdown. This avoids parsing configuration or storing extra process and cluster identifiers. Identify a surviving server before selecting ports so its listener keeps its port. Use step 03's port selection and atomic publication for stopped services. Before starting PostgreSQL or changing its port, confirm no PostgreSQL process uses the directory. Neither a free port nor a missing PID file proves this.

Bound initialization, startup and shutdown. Use `pg_ctl start -l` with IPv4 loopback only and append to one private `logs/postgres.log` across starts. Step 09 alone needs to isolate a failed attempt's messages. Use `pg_ctl stop` only after verifying ownership.

## Risks / Trade-offs

Keep settings and explain how to retry if ownership is uncertain. Desktop cannot detect a manual cluster replacement by its original identifier.

# Proposal

## Why

A missing WAL segment can prevent Desktop from opening its internal PostgreSQL database after a crash.

## What Changes

- Follow Docker's startup policy. If PostgreSQL cannot open the stopped cluster in single-user mode, force one WAL reset and start the server normally. Stop on failure.
- Accept possible data loss or inconsistency to resume work automatically. Record the reset in the PostgreSQL log.
- Apply after `desktop-08-restore`. The series baseline is `21bf0ccd`.

## Capabilities

### New Capabilities
- `desktop-wal-recovery` — One automatic WAL reset per Desktop launch.

### Modified Capabilities
- `runtime-configuration` — Preserve data on ordinary recovery and allow a forced reset only when opening the stopped cluster fails.

## Impact

Change baseline: 5d20ef7f3d21736279f07b154fe700b6d7aad858

Owned paths:
- desktop/build.js
- desktop/main.cjs
- desktop/postgres-recovery.js
- desktop/postgres.test.js
- desktop/postgres.js
- desktop/postgres-owner.js
- desktop/recovery.js

Desktop launcher, process ownership checks and PostgreSQL integration test under root `AGENTS.md`. Estimate 75 implementation lines and 45 test lines.

**Out of scope**
- Pre-reset copies, persistent warnings, attempt history, rebuilding the cluster or checking application data after reset.
- Changes to user databases, Docker, the Go backend or backup import.

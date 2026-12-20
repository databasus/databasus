# Proposal

## Why

A damaged write-ahead log (WAL) can leave Windows Desktop unable to open its internal database after an abrupt exit. Linux already attempts recovery automatically.

## What Changes

- Try ordinary recovery first. If PostgreSQL fails to open a confirmed idle cluster, log the risk and force one reset per launch. Committed data may be lost or inconsistent.
- Keep the existing Windows ownership checks and replace the missing-WAL refusal expectation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-wal-recovery` covers both platforms.
- `runtime-configuration` delegates the launcher's Windows failure policy to that same contract.

## Impact

Part 01 precedes background login. Rebuild the Desktop packages and verify bundled PostgreSQL 17 on Windows x64 and Linux x64. Root `AGENTS.md` applies. Estimate 55 launcher lines, 35 test lines and 5 architecture lines.

**Out of scope** — User databases, Docker, backup import, pre-reset copies, installer changes and new dependencies.

Change baseline: f7c5da66093caabfb1a98232adc65e7e0e7f7af8

Owned paths:
- desktop/tests/windows.test.js
- desktop/src/postgres-recovery.js
- desktop/src/postgres.js
- docs/architecture.md

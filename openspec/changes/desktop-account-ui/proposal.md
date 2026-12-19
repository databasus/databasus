# Proposal

## Why

Desktop still offers team controls and backup operations that do not belong in a personal installation. The existing window test prepares the account through the API and signs in as the same user after recovery.

## What Changes

- Hide workspace membership, instance access settings, physical backups, WAL monitoring and restore verification in Desktop.
- Exercise first use, logical backup and restore, then ordinary sign-in with restored accounts in packaged Electron on Ubuntu x64.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-window` defines which controls Desktop shows across workspaces, settings and databases.

## Impact

`frontend/src/pages`, `frontend/src/features/database-connection` and `desktop/tests` follow `AGENTS.md` and `frontend/AGENTS.md`. Estimate 360 handwritten lines including 80 for presentation, 60 for screen checks and 220 for Electron journeys.

Size rationale: Reuse the packaged window, PostgreSQL fixture and recovery flow. API-only setup would miss first use and downloads. A single login would miss stale workspace access after sign-out.

Out of scope:

- Backend, API, stored settings, permissions, server UI, account switching or changes to authentication.
- Physical engine and replication tests, Windows and arm64 verification.

# desktop-package-e2e Specification

## Purpose

Verify recovery after an upgrade and loss of the original computer.

## Requirements

### Requirement: Restore the same scheduled backup twice

The Debian 12 x64 E2E MUST install the pinned baseline A and candidate B through apt. Both windows MUST show the correct version and `desktop-x64-deb`. Both restores MUST match the PostgreSQL 17 source in schema, ordered rows, view, function, indexes and sequence state.

#### Scenario: Upgrade A to B

- **WHEN** the owner registers in A's window, exports the key separately, creates a workspace and configures scheduled encrypted backups to MinIO
- **THEN** the test records the ID of a completed encrypted scheduled copy in MinIO
- **AND** after quitting A and upgrading to B, the owner signs in, verifies the workspace, storage, schedule and backup ID and restores that copy to an empty database

#### Scenario: Remove and reinstall B

- **WHEN** the owner creates a Databasus backup on B, downloads that completed archive and quits
- **THEN** removal preserves the profile, key, local backup, unrelated neighboring file and remote objects
- **AND** reinstalling B restores access to the original account, catalog, same key and local archive

#### Scenario: Lose the first computer

- **WHEN** the first installation stops and a different administrator registers through the window on a clean installation of the same B
- **THEN** the administrator imports only the saved archive and key through the window
- **AND** the original owner signs in, verifies the recovered workspace, storage, schedule and backup ID and restores the same MinIO copy into a second empty database without reconfiguration

### Requirement: Isolate the installed application

The test MUST run the sandboxed window as an ordinary user without access to the checkout or system database clients. Diagnostics MUST exclude credentials, keys, archive contents and session tokens.

#### Scenario: Unsafe or unavailable window

- **WHEN** the window is missing, elevated or unsandboxed
- **THEN** the check fails

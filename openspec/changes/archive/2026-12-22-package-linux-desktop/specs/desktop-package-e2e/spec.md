# Spec Delta

## MODIFIED Requirements

### Requirement: Restore the same scheduled backup twice

Every supported Linux distribution, release and architecture MUST run the full journey with its system package manager on native hardware. Install the pinned baseline A and current candidate B. Each window MUST show the correct version and installation type. Reuse the same B file throughout. Both restores MUST match the PostgreSQL 17 source in schema, ordered rows, view, function, indexes and sequence state.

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

#### Scenario: An installation passes only the startup checks

- **WHEN** a supported system opens the correct window but either database restore is absent or differs from the original
- **THEN** the installation check fails for that system

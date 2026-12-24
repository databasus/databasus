# Spec Delta

## MODIFIED Requirements

### Requirement: Restore the same scheduled backup twice

Every supported Linux distribution, release and architecture MUST run the full journey with its system package manager on native hardware. Install the latest published release A and a strictly higher-versioned candidate B built from the checked-out commit. Each window MUST show the correct version and installation type. Reuse the same B file throughout. Candidate interactions MUST drive the interface rather than bypassing it with direct API writes. Both restores MUST match the PostgreSQL 17 source in schema, ordered rows, view, function, indexes and sequence state.

#### Scenario: Upgrade A to B

- **WHEN** the owner registers in A's window, exports the key separately, creates a workspace and configures scheduled encrypted backups to S3 storage
- **THEN** the test records the ID of a completed encrypted scheduled copy in S3 storage
- **AND** after upgrading to B while Desktop is running, the owner signs in through the window, verifies the workspace, storage, schedule and backup ID and restores that copy through the interface into an empty database

#### Scenario: Remove and reinstall B

- **WHEN** the owner creates a Databasus backup on B through the interface, downloads that completed archive and keeps Desktop running
- **THEN** removing the package stops running installation processes and preserves the profile, key, local backup, unrelated neighboring file and remote S3 objects
- **AND** reinstalling B restores access to the original account, catalog, same key and local archive

#### Scenario: Lose the first computer

- **WHEN** the first installation stops and a different administrator registers through the window on a clean installation of the same B
- **THEN** the administrator imports only the saved archive and key through the window
- **AND** the original owner signs in, verifies the recovered workspace, storage, schedule and backup ID and restores the same S3 copy through the interface into a second empty database without reconfiguration

#### Scenario: An installation passes only the startup checks

- **WHEN** a supported system opens the correct window but either database restore is absent or differs from the original
- **THEN** the installation check fails for that system

## REMOVED Requirements

### Requirement: Recover the workspace and a local PostgreSQL backup on Windows

**Reason**: Replaced by full Linux-parity Windows x64 verification that upgrades from the latest published release, stores backups in local S3 storage outside both user profiles, and recovers on a clean second ordinary Windows user.

**Migration**: Covered by `Restore the same scheduled backup twice on Windows`.

## ADDED Requirements

### Requirement: Restore the same scheduled backup twice on Windows

On a disposable Windows x64 host, an administrator MUST silently install the latest published Windows release A, upgrade it while running to candidate B, remove B while running, and reinstall B. Sandboxed windows under ordinary non-elevated Windows accounts MUST show the packaged version and `desktop-x64-windows`. Candidate actions MUST drive the interface, and both restores MUST match the full PostgreSQL 17 source snapshot.

#### Scenario: Upgrade Windows release A to candidate B with S3 storage

- **WHEN** the first ordinary Windows user registers in release A's window, exports the key, and completes an encrypted scheduled backup of a populated PostgreSQL 17 database to local S3 storage outside both user profiles
- **AND** the administrator silently upgrades to candidate B while Desktop is running
- **THEN** unrelated processes outside the installation directory remain running
- **AND** the owner signs in through B's window, verifies the workspace, storage, schedule and backup ID, and restores that S3 copy through the interface into an empty database matching the full source snapshot

#### Scenario: Remove and reinstall candidate B on Windows

- **WHEN** the owner creates and downloads a Databasus archive on B through the interface and the administrator removes B while Desktop is running
- **THEN** removal stops only installation processes and preserves the profile, key, local backup, unrelated neighboring file and S3 objects
- **AND** reinstalling B restores access to the original account, catalog, same key and local archive

#### Scenario: Recover on a second clean ordinary Windows user

- **WHEN** a second clean ordinary Windows account with an empty profile opens the reinstalled B, registers a temporary administrator, and imports only the saved archive and key through the onboarding recovery dialog
- **THEN** the original owner signs in through the window, verifies the recovered workspace, storage, schedule and backup ID, and restores the same S3 copy through the interface into a second empty database matching the full source snapshot

### Requirement: Verify installed Desktop CLI commands on default profiles

Both Linux and Windows installed Desktop checks MUST execute the installed server binary as the ordinary user against the default user profile without overriding the profile path. The check MUST verify that listing administrators prints the registered administrator email and that resetting the password through the CLI lets the owner sign in through the window with the new password and rejects the old password.

#### Scenario: Installed CLI lists the administrator and rotates the password

- **WHEN** the ordinary user invokes the installed server binary on the default profile to list administrators and then sets a new password for that administrator
- **THEN** the administrator list output contains the registered administrator email
- **AND** signing in through the Desktop window succeeds with the new password and fails with the old password

#### Scenario: Installed CLI cannot reach the default profile or fails to rotate the password

- **WHEN** the installed server binary exits nonzero, omits the registered administrator or fails to update the sign-in password
- **THEN** the Desktop installation check fails

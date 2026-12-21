# Spec Delta

## Purpose

Prove that a Desktop owner can recover encrypted data after upgrading a package or losing the original computer.

## ADDED Requirements

### Requirement: Scheduled backup survives a real package upgrade

The check SHALL install a pinned earlier application A on a clean Debian 12 x64 system, then upgrade to a newer candidate B through the system package manager. Both versions MUST use the same owner's data. The check SHALL use a separate PostgreSQL 17 source and MinIO bucket that remain available across both installations.

#### Scenario: Establish the source on A

- **WHEN** the installed A opens its first window
- **THEN** the check registers the first administrator through the interface, exports the master key separately, creates a workspace and configures storage and a database with known data
- **AND** it enables scheduled encrypted logical backups, waits for a completed scheduled copy in MinIO and saves its ID and the source comparison values

#### Scenario: Upgrade and restore

- **WHEN** A has fully exited and B replaces it on the same system
- **THEN** the original account can sign in through the window and access the same workspace, storage configuration, schedule and backup ID
- **AND** both A and B have displayed their respective versions and `desktop-x64-deb`
- **AND** B restores that encrypted backup into an empty database and passes the database comparison

### Requirement: Reinstall preserves the owner's files

After the first successful restore the check SHALL start a new Databasus backup on B, wait for that specific backup by ID and download it separately from the master key. The check MUST verify that package removal and reinstallation preserve the owner's data.

#### Scenario: Remove B and install it again

- **WHEN** the owner has fully quit B and the package manager removes it
- **THEN** the installed application is gone and the profile, key, local backup, unrelated file beside it and existing storage objects remain intact
- **AND** reinstalling the same B reopens the existing account and catalog with the same key and accessible copies
- **AND** the first installation stops before recovery on the second system

### Requirement: Recover on a fresh machine

The check SHALL install the same B directly on a second clean Debian 12 x64 system without access to the first user directory. It MUST complete first registration through the interface and recover the installation through the window using the new B archive and the key exported on A.

#### Scenario: The original machine is unavailable

- **WHEN** the replacement administrator confirms the import and the original owner signs in again
- **THEN** the original workspace, storage settings, schedule and encrypted backup ID are present
- **AND** the recovered installation uses its restored credentials and key to restore that same MinIO backup into a second empty database without reconfiguring storage

### Requirement: Compare both restored databases with the source

Both restores MUST complete and match the original schema, rows in stable order, view, function, indexes and sequence state. The check SHALL fail on any difference or missing observation.

#### Scenario: Restore reports success but an index is missing

- **WHEN** either target lacks an expected index even though all rows match
- **THEN** the result identifies the affected restore and fails

### Requirement: Exercise the actual sandboxed application

The test MUST run the installed application and window driver as an ordinary user with the Chromium sandbox active, without system database clients or access to the build tree. Package administration SHALL be separate from window execution. The check MUST isolate the two users' homes and keep credentials, keys, archive contents and session tokens out of diagnostics.

#### Scenario: The application cannot open safely

- **WHEN** the installed executable fails to show a working window, runs as root or lacks renderer sandbox isolation
- **THEN** the check fails even if the package installed successfully and the backend responds

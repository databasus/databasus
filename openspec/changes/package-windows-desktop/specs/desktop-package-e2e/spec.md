# Spec Delta

## ADDED Requirements

### Requirement: Recover the workspace and a local PostgreSQL backup on Windows

On a disposable Windows x64 host, an administrator MUST install Desktop, remove it and reinstall it silently using the same installer. Desktop MUST run in a sandboxed window under the same ordinary Windows account with its default private profile throughout. The window MUST show the packaged version and `desktop-x64-windows`.

#### Scenario: Keep both backups and the key through reinstallation

- **WHEN** the owner registers and completes an encrypted scheduled backup of a populated PostgreSQL 17 database to local storage
- **AND** the owner creates a local Databasus archive containing that backup's catalog entry
- **THEN** after removal and reinstallation the owner reopens the same workspace, downloads that archive and exports the master key from the retained profile

#### Scenario: Recover after reinstallation

- **WHEN** the owner renames the retained workspace, confirms the new name and imports the downloaded archive and exported key through the window
- **THEN** the owner can sign in and see the original workspace name and database backup ID
- **AND** restoring that specific backup to an empty database reproduces the nonempty source rows in order

# Spec Delta

## ADDED Requirements

### Requirement: Package Desktop for Debian

`mise run desktop:deb` SHALL turn a completed Linux x64 build from the current revision with a numeric `X.Y.Z` version into an amd64 DEB. The package and installed application MUST report the build version. Unpacked builds retain their development installation type.

#### Scenario: Install on clean Debian 12 x64

- **WHEN** an administrator installs the package with apt
- **THEN** an ordinary user can open Desktop without the build directory or system database clients
- **AND** the window shows the application version and `desktop-x64-deb`

### Requirement: Preserve the owner's data

Package upgrades, removal and reinstallation MUST preserve the user's profile, key and backups.

#### Scenario: Reinstall after removal

- **WHEN** the owner quits Desktop and the administrator removes and reinstalls it
- **THEN** the owner can sign in to the original workspace and access its backups

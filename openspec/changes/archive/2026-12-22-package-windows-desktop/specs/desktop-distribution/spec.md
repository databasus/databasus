# Spec Delta

## ADDED Requirements

### Requirement: Package Windows x64 Desktop

On Ubuntu, `mise run desktop:nsis` SHALL package a completed Windows x64 build for the current revision as an unsigned offline installer. The build and application MUST have the same numeric X.Y.Z version. Packaging MUST leave the unpacked build unchanged.

#### Scenario: Package and install

- **WHEN** an administrator installs a valid package on Windows x64
- **THEN** the Start menu shortcut opens the installed version showing `desktop-x64-windows` without downloads or system database clients

#### Scenario: Invalid build

- **WHEN** the build lacks a completion record, launcher, application entry point, backend or required database program, targets another platform or revision, or has invalid or inconsistent version metadata
- **THEN** packaging fails before replacing any existing installer

### Requirement: Keep the Windows installation separate from user data

Interactive and silent setup, upgrade and removal SHALL require administrator rights. Setup MUST install under 64-bit Program Files and leave launch to the ordinary user. Removal MUST delete only installed program files, the shortcut and the program registration. User profiles, keys and backups MUST survive both upgrade and removal.

#### Scenario: Replace an existing installation

- **WHEN** an administrator runs the same or a newer installer over a stopped installation
- **THEN** setup replaces the program files and leaves one shortcut and one installed program entry for the installed version
- **AND** after removal and reinstallation the owner can reopen the same private workspace

#### Scenario: Desktop is still running

- **WHEN** an administrator tries to replace or remove Desktop while it runs, even with its window closed
- **THEN** the operation fails before changing the installation
- **AND** interactive mode asks the user to quit Desktop and silent mode exits nonzero without a dialog

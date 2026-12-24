# desktop-package-e2e Specification

## Purpose

Verify recovery after an upgrade and loss of the original computer.

## Requirements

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

### Requirement: Isolate the installed application

The test MUST run the sandboxed window as an ordinary user without access to the checkout or system database clients. Diagnostics MUST exclude credentials, keys, archive contents and session tokens.

#### Scenario: Unsafe or unavailable window

- **WHEN** the window is missing, elevated or unsandboxed
- **THEN** the check fails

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

### Requirement: Verify Linux GNOME session autostart and tray lifecycle

An opt-in Linux amd64 check MUST install the packaged Debian archive in a clean Ubuntu 24.04 GNOME virtual machine, launch Databasus as an ordinary desktop user from its installed menu entry, restart the graphical login session to verify hidden autostart and a live GNOME tray indicator, reopen the window via `Open Databasus`, hide it on close, and stop all application processes via `Quit`.

#### Scenario: First menu launch registers user autostart

- **WHEN** the ordinary user launches the installed application from its system menu entry without test autostart suppression
- **THEN** the application window opens visibly
- **AND** the user session's autostart registration is created for future logins

#### Scenario: Fresh graphical login starts hidden with a live GNOME tray item

- **WHEN** the ordinary user signs out and signs back in to a fresh Ubuntu GNOME graphical session
- **THEN** the operating system starts Databasus in the background without displaying its window
- **AND** the live GNOME tray registers the Databasus indicator with menu items `Open Databasus` and `Quit`

#### Scenario: Tray menu reopens, hides and cleanly stops Databasus

- **WHEN** `Open Databasus` is activated from the live GNOME tray menu
- **THEN** the existing window becomes visible without starting a second backend process
- **AND** closing the window hides it while keeping the backend and tray indicator active
- **AND** activating `Quit` from the live tray menu cleanly exits the window, backend and internal database processes and removes the tray indicator

#### Scenario: Missing tray item or incomplete session step fails the check

- **WHEN** autostart fails to start Databasus, the GNOME tray indicator is missing or a tray action does not produce the expected window or process state
- **THEN** the check fails instead of reporting a pass

### Requirement: Enforce host AppArmor and Chromium sandbox in the GNOME session

The Ubuntu 24.04 GNOME virtual machine MUST keep Ubuntu's kernel restriction on unprivileged user namespaces enabled, load the packaged AppArmor policy during package installation and run the Desktop renderer as an ordinary user inside an active Chromium sandbox without weakening guest kernel protections.

#### Scenario: Packaged AppArmor policy allows sandboxed rendering under restricted user namespaces

- **WHEN** the Debian package is installed in the Ubuntu 24.04 virtual machine with unprivileged user namespace restriction active
- **THEN** the packaged AppArmor policy is loaded for the installed executable while the kernel restriction remains enabled
- **AND** the Desktop renderer runs as an ordinary user with seccomp isolation and a nested PID namespace

#### Scenario: Unsandboxed renderer or missing AppArmor policy fails the check

- **WHEN** the user-namespace restriction is disabled, the packaged AppArmor policy is not loaded or the renderer runs without sandbox isolation
- **THEN** the session check fails

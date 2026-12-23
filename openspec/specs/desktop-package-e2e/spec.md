# desktop-package-e2e Specification

## Purpose

Verify recovery after an upgrade and loss of the original computer.

## Requirements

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

### Requirement: Isolate the installed application

The test MUST run the sandboxed window as an ordinary user without access to the checkout or system database clients. Diagnostics MUST exclude credentials, keys, archive contents and session tokens.

#### Scenario: Unsafe or unavailable window

- **WHEN** the window is missing, elevated or unsandboxed
- **THEN** the check fails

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

# Desktop Distribution Specification

## Purpose

Defines the unpacked Desktop applications built locally and in CI.

## Requirements

### Requirement: Build Desktop from the repository root

On Ubuntu, `mise run desktop:build` SHALL build the tools, frontend and backend and package them with Electron for `linux-x64`, `linux-arm64` and `win32-x64`. Release CI SHALL run this command on Linux x64. With one of these targets as its sole argument, the command SHALL prepare only that target's tools and application with the same contents as in a full build. Other targets' outputs SHALL remain intact even on failure.

#### Scenario: Build all Desktop targets

- **WHEN** a developer or CI runs the command without arguments on Ubuntu with the pinned tools and patchelf
- **THEN** the build creates three application directories named `linux-x64`, `linux-arm64` and `win32-x64` under `desktop` in the repository’s `temp` directory
- **AND** each directory contains the matching Electron runtime, application entry, icon, frontend, backend, database tools and both remote SQLite readers
- **AND** beside its executable the backend finds the frontend in the `build` subdirectory of `ui`, the executable clients in the target subdirectory of `tools` under `assets` and both Linux readers in `sqlite-reader-binaries`

#### Scenario: Prepare a Windows application on Linux

- **WHEN** a developer runs `mise run desktop:build win32-x64`
- **THEN** the command prepares only the Windows x64 tool bundle, runtime and application
- **AND** the application includes both Linux SQLite readers for remote machines
- **AND** no Linux application runtime download is required

#### Scenario: Prepare either Linux application

- **WHEN** a developer selects `linux-x64` or `linux-arm64`
- **THEN** the application includes the requested architecture's local programs, the interface and both remote readers
- **AND** the build neither prepares nor replaces the other two applications or their tool bundles

#### Scenario: Tool preparation fails

- **WHEN** compiling or copying either remote reader fails, copying a required Linux client fails, a Windows client or PostgreSQL 17 server program is missing from the staged tools, or another staging operation fails
- **THEN** the build reports the target and failure, exits nonzero before publishing any staged bundle and preserves existing bundles and applications

#### Scenario: Invalid request

- **WHEN** a developer supplies an unknown target or more than one argument
- **THEN** the command exits nonzero before dependency setup, downloads or output changes

### Requirement: Identify a completed Desktop build

Each completed unpacked application SHALL identify the selected target and the full source revision used for the build. The identity SHALL travel with the application when copied. A partial application SHALL NOT carry a completion record.

#### Scenario: Copy one result of a full build

- **WHEN** a developer copies the Windows application alone to another machine
- **THEN** its build record identifies Windows x64 and the source commit without requiring the original build directory

#### Scenario: Packaging stops early

- **WHEN** packaging fails while writing a new application after successful tool publication
- **THEN** the build exits nonzero and no completion record identifies the partial output as ready for testing
- **AND** the newly published tool bundles remain available and unselected applications remain unchanged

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

#### Scenario: Upgrade or remove Linux package while Desktop is running

- **WHEN** an administrator upgrades or removes the DEB, RPM or Pacman package while Desktop runs, even with its window closed in the tray
- **THEN** package scripts stop processes running from `/opt/databasus/` before replacing or removing files and do not launch Desktop as root
- **AND** if a running process from `/opt/databasus/` cannot be stopped, the package operation fails before changing the installation
- **AND** on the next ordinary-user launch after upgrade or reinstallation, Desktop starts cleanly and preserves the owner's workspace, key and backups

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

- **WHEN** an administrator replaces or removes Desktop while it runs, even with its window closed in the tray
- **THEN** setup stops processes running from the installation directory before replacing or removing files and completes without leaving an elevated Desktop instance running
- **AND** if a running process from the installation directory cannot be stopped, the operation fails before changing the installation
- **AND** on the next ordinary-user launch, Desktop recovers the retained profile and internal database without losing user data

### Requirement: Limit setup and package shutdown to processes from the installation directory

When stopping Desktop during upgrade or removal on Windows or Linux, setup and package scripts MUST target only processes whose executable resides inside the Databasus installation directory (`$INSTDIR\` on Windows, `/opt/databasus/` on Linux). Unrelated processes with similar names, including other PostgreSQL servers or Electron applications, MUST remain untouched.

#### Scenario: Unrelated PostgreSQL or Electron process runs during Windows setup

- **WHEN** an administrator replaces or removes Desktop on Windows while an unrelated PostgreSQL server or Electron application runs outside the Databasus installation directory
- **THEN** setup stops only processes belonging to the Databasus installation directory and leaves unrelated processes running

#### Scenario: Unrelated process runs during Linux package upgrade or removal

- **WHEN** an administrator upgrades or removes the DEB, RPM or Pacman package while an unrelated process runs outside `/opt/databasus/`
- **THEN** package scripts stop only processes whose executable resides under `/opt/databasus/` and leave unrelated processes running

### Requirement: Install the same Linux package across compatible distributions

For each numeric X.Y.Z version, packaging on Ubuntu SHALL produce DEB and RPM for x64 and arm64, plus Pacman for x64, from completed builds of the requested revision. Each format and architecture MUST use one file across its supported systems. Packaging MUST leave unpacked builds unchanged and reject mismatched inputs and unsupported targets.

#### Scenario: Install a DEB

- **WHEN** an administrator installs the matching DEB with apt on Ubuntu 22.04, 24.04 or 26.04, or Debian 12 or 13
- **THEN** the package manager resolves the required system dependencies and reports the requested version and architecture

#### Scenario: Install an RPM

- **WHEN** an administrator installs the matching RPM with dnf on Fedora 45, Rocky Linux 10, AlmaLinux 10 or CentOS Stream 10, or zypper on openSUSE Tumbleweed
- **THEN** the same file installs with its dependencies on all five systems for that architecture

#### Scenario: Install on Arch Linux

- **WHEN** an administrator installs the x64 package with `pacman -U` on clean Arch Linux
- **THEN** it installs with its dependencies and requesting an arm64 Pacman package fails

#### Scenario: Start the installed application

- **WHEN** an ordinary user opens any supported installation without the checkout or system database clients
- **THEN** the application starts its own database, validates its bundled clients and shows the build version and matching installation type, such as `desktop-arm64-rpm` or `desktop-x64-pacman`
- **AND** the installed menu entry points to the application and its icon

### Requirement: Preserve Ubuntu sandbox protection

Desktop MUST start with its Chromium sandbox enabled under the default Ubuntu restrictions on unprivileged user namespaces. Any permission supplied by the DEB MUST be limited to the installed application. Installation and removal MUST preserve system-wide security settings.

#### Scenario: Start with AppArmor enforcement

- **WHEN** an ordinary user starts the installed application on Ubuntu with the restriction active
- **THEN** the sandboxed window opens without a manual policy change
- **AND** unrelated applications retain the restriction

#### Scenario: Preserve an existing policy

- **WHEN** an administrator's file or another symlink occupies the Desktop policy path
- **THEN** the DEB reports the conflict and leaves that policy untouched
- **AND** configuration fails, but the conflict does not block removal or rollback

#### Scenario: Manage the package policy

- **WHEN** the installed DEB owns the policy link
- **THEN** an upgrade reuses it and removal unloads the active profile and deletes only that link

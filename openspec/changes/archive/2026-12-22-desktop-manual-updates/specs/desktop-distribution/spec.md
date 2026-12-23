# Spec Delta

## ADDED Requirements

### Requirement: Limit setup and package shutdown to processes from the installation directory

When stopping Desktop during upgrade or removal on Windows or Linux, setup and package scripts MUST target only processes whose executable resides inside the Databasus installation directory (`$INSTDIR\` on Windows, `/opt/databasus/` on Linux). Unrelated processes with similar names, including other PostgreSQL servers or Electron applications, MUST remain untouched.

#### Scenario: Unrelated PostgreSQL or Electron process runs during Windows setup

- **WHEN** an administrator replaces or removes Desktop on Windows while an unrelated PostgreSQL server or Electron application runs outside the Databasus installation directory
- **THEN** setup stops only processes belonging to the Databasus installation directory and leaves unrelated processes running

#### Scenario: Unrelated process runs during Linux package upgrade or removal

- **WHEN** an administrator upgrades or removes the DEB, RPM or Pacman package while an unrelated process runs outside `/opt/databasus/`
- **THEN** package scripts stop only processes whose executable resides under `/opt/databasus/` and leave unrelated processes running

## MODIFIED Requirements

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

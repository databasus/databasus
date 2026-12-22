# Spec Delta

## ADDED Requirements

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

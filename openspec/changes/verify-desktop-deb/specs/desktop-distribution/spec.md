# Spec Delta

## ADDED Requirements

### Requirement: Keep the application version consistent across targets

Each versioned unpacked Desktop build MUST report the recorded application version in Electron, the interface and the backend without a launch-time override. Only the installed DEB SHALL supply the Debian installation marker. The default unversioned build SHALL retain development behavior.

#### Scenario: Build all targets with an explicit version

- **WHEN** a developer launches any versioned unpacked application on its native system with no installation settings
- **THEN** its displayed and backend versions match the build record and its installation type has the development suffix

#### Scenario: No version requested

- **WHEN** a developer launches an ordinary unversioned Desktop build with no installation settings
- **THEN** the interface and backend keep the development version

### Requirement: Install the Linux x64 package

Each invocation of `mise run desktop:deb` SHALL produce one amd64 DEB from the current completed, versioned Linux x64 application, independently of any test baseline. The package MUST declare its runtime dependencies, include the application icon and menu entry and start independently of the build directory. Producing the package SHALL preserve the unpacked applications.

#### Scenario: Package the current application alone

- **WHEN** a developer packages the completed Linux x64 application
- **THEN** the command creates one DEB matching that build without fetching another revision or starting a test environment

#### Scenario: Install on a minimal Debian 12 x64 system

- **WHEN** apt installs the local package with its declared dependencies and an ordinary user opens the installed executable
- **THEN** the application starts its bundled services and displays the installed version and `desktop-x64-deb` in the workspace
- **AND** the package, application, interface and backend agree on the version without the user supplying build or installation settings

#### Scenario: Invalid build input

- **WHEN** a selected build is incomplete, belongs to another platform or revision or lacks the requested version
- **THEN** packaging fails without marking a candidate ready

### Requirement: Keep application files separate from private data

Installing, upgrading or removing the DEB MUST leave the owner's profile, internal database, master key, backups, neighboring files and remote objects intact. Normal use MUST require no elevated rights or write access to installed program files.

#### Scenario: Remove and reinstall after quitting

- **WHEN** the administrator removes Desktop and installs the same package again
- **THEN** the executable and menu entry disappear on removal and return on reinstall
- **AND** the owner can reopen the same installation and use the retained data without registering again

# Spec Delta

## MODIFIED Requirements

### Requirement: The published image carries no preset settings

The image SHALL NOT include environment files or presets beyond `DATABASUS_INSTALLATION=docker`, application mode, version and the embedded database connection prepared at startup. Other settings come from the operator or application defaults. Defaults enable `info` logging, log files and database installation verification output. Instance mail, OAuth, bot protection and log export default to off.

#### Scenario: Operator sets nothing optional

- **WHEN** an operator starts the published image without any optional setting
- **THEN** the settings screen reports the mail server as not configured, the sign-in screen offers neither GitHub nor Google sign-in nor a bot check, informational messages are logged, a log file is written, and the database installation verification output appears in the startup log

#### Scenario: Image built on a developer machine

- **WHEN** a developer whose checkout contains environment files for the backend and the frontend, including local and production variants, builds the image locally
- **THEN** the resulting image contains none of those files, and the built frontend contains none of their values

#### Scenario: Image on a personal computer

- **WHEN** a user runs the published image directly or through Compose or Helm on a personal computer
- **THEN** startup, storage checks and container commands use Docker mode with all server features regardless of any Desktop profile

#### Scenario: The API reports architecture

- **WHEN** the published image starts
- **THEN** the image sets no `CONTAINER_ARCH` and browser configuration omits that key even if an operator supplies it
- **AND** the architecture in `installationType` matches the running backend

### Requirement: Server settings cannot affect Desktop

After mode and profile selection Desktop SHALL honor only `APP_VERSION`, `DATABASUS_INSTALLATION_METHOD` and the `IS_DISABLE_ANONYMOUS_TELEMETRY=true` opt-out as application settings from the process environment. It SHALL ignore server environment files, the Docker connection file and server settings including `DATABASE_DSN`, `ENV_MODE`, `RECOVERY_DUMP_PATH` and `RECOVERY_MASTER_KEY_PATH`.

#### Scenario: Unrelated server settings

- **WHEN** Desktop inherits `APP_VERSION`, invalid `SMTP_PORT` and a collector in `OPEN_TELEMETRY_URL`
- **THEN** it starts, reports the supplied version, leaves instance mail unconfigured and sends no logs to the collector.

#### Scenario: Inherited recovery paths

- **WHEN** the selected database and key are known, no recovery is pending and both paths identify valid recovery files from another installation
- **THEN** startup leaves the database and key intact without importing the archive.

#### Scenario: Another installation's settings

- **WHEN** the profile is valid but the shell and server environment file select a different database and development mode
- **THEN** only the selected installation opens, in production mode.

## ADDED Requirements

### Requirement: Installation type combines mode, architecture and method

At startup the application SHALL determine one `installationType` in the form `<mode>-<architecture>-<method>`. Docker mode uses `server` and Desktop uses `desktop`. The executable architecture maps amd64 to `x64` and ARM64 to `arm64`. Only the process environment supplies `DATABASUS_INSTALLATION_METHOD`. This includes launcher exports and excludes files the backend reads itself.

#### Scenario: Direct image, Compose or older Helm chart

- **WHEN** the method in Docker mode is missing, empty or `docker`
- **THEN** the type is `server-x64-docker` or `server-arm64-docker` according to architecture

#### Scenario: Environment source

- **WHEN** only the backend's own `.env` contains `DATABASUS_INSTALLATION_METHOD=helm` and the Docker process marker is absent or empty
- **THEN** the method remains `docker` in both cases
- **WHEN** a launcher exports the same marker from its own file before starting Docker mode
- **THEN** the method is `helm`

#### Scenario: Updated Helm chart

- **WHEN** an operator installs the same image through the updated Databasus Helm chart
- **THEN** the chart sets `DATABASUS_INSTALLATION_METHOD=helm` and preserves the image's `DATABASUS_INSTALLATION=docker`
- **AND** the installation reports `server-x64-helm` or `server-arm64-helm` with all server features available

#### Scenario: Installed Desktop

- **WHEN** the launcher supplies `windows` on Windows x64
- **THEN** the type is `desktop-x64-windows`
- **WHEN** it supplies `deb`, `rpm` or `pacman` on Linux x64 or ARM64
- **THEN** the type includes the matching architecture and package format, such as `desktop-arm64-deb` or `desktop-x64-pacman`

#### Scenario: Desktop without a package marker

- **WHEN** the method is missing or empty, including when set only in the profile's `.env`
- **THEN** Desktop reports `desktop-x64-dev` or `desktop-arm64-dev` according to architecture

### Requirement: Installation markers cannot grant access or disclose arbitrary text

The application SHALL accept only methods valid for the selected mode and platform. Unknown or incompatible markers SHALL behave as absent, without changing mode, profile, permissions or allowed operations. Responses, reports and diagnostics SHALL NOT include the original invalid string.

#### Scenario: Incompatible format

- **WHEN** Docker receives `deb`, Linux Desktop receives `windows` and Windows Desktop receives `helm`
- **THEN** the methods are `docker`, `dev` and `dev` respectively and the modes stay unchanged

#### Scenario: Unexpected text in the marker

- **WHEN** the marker contains an unrecognized string with a server address
- **THEN** startup proceeds as for an empty marker and the address is absent from API responses, telemetry and startup messages

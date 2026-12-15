## MODIFIED Requirements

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
- **WHEN** it supplies `deb` or `rpm` on Linux x64 or ARM64
- **THEN** the type includes the matching architecture and package format, such as `desktop-arm64-deb` or `desktop-x64-rpm`

#### Scenario: The pacman marker is valid only on Linux x64

- **WHEN** the launcher supplies `pacman` on Linux x64
- **THEN** the type is `desktop-x64-pacman`
- **WHEN** the launcher supplies `pacman` on Linux ARM64
- **THEN** the type is `desktop-arm64-dev`

#### Scenario: Desktop without a package marker

- **WHEN** the method is missing or empty, including when set only in the profile's `.env`
- **THEN** Desktop reports `desktop-x64-dev` or `desktop-arm64-dev` according to architecture

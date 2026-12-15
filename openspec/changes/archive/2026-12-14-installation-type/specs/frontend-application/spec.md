# Spec Delta

## ADDED Requirements

### Requirement: Installation type is available before and after sign-in

The application SHALL read the required `installationType` from `GET /sign-in-options` before sign-in and `GET /instance-settings` during an active session. Both responses SHALL identify the running installation according to runtime configuration regardless of telemetry. The interface recognizes Desktop by `desktop-` and server by `server-` without an extra request.

#### Scenario: First registration and ordinary sign-in

- **WHEN** a visitor without a session opens sign-in on `desktop-x64-windows`
- **THEN** the public response includes `desktop-x64-windows` with the account existence and registration flags
- **AND** the interface recognizes Desktop and preserves the choice between first registration and sign-in

#### Scenario: Reload after sign-in

- **WHEN** a user with an active session opens `server-arm64-helm` with reporting disabled
- **THEN** settings contain `server-arm64-helm` and the interface recognizes the server without requesting sign-in options

#### Scenario: Transfer to a different installation

- **WHEN** the user reloads after restoring Desktop data on a server
- **THEN** the interface receives the running server type regardless of where the backup was made

### Requirement: The full installation type appears below the version

At widths where the main interface displays the version, it SHALL show the full `installationType` from current settings on the next line in the lower left corner. The type SHALL fit on one line without clipping or overlapping navigation or content. When an update is available, a green dot linking to the release occupies a third row. All rows align left.

#### Scenario: Desktop without container configuration

- **WHEN** the interface receives `desktop-x64-windows` or `desktop-arm64-deb` without container configuration
- **THEN** it displays the corresponding string in full below the version

#### Scenario: Installation type tooltip

- **WHEN** a user hovers over `desktop-arm64-pacman` or focuses it with the keyboard
- **THEN** a localized tooltip explains the mode, processor architecture and installation method in order
- **AND** changing language translates the open tooltip while preserving `desktop-arm64-pacman`

#### Scenario: Server on a different architecture

- **WHEN** an x64 browser opens `server-arm64-helm` with reporting disabled
- **THEN** the label reads `server-arm64-helm`
- **AND** after switching to `server-x64-docker` and reloading, the same position shows `server-x64-docker`

#### Scenario: Settings pending or unavailable

- **WHEN** the initial settings response is delayed or fails
- **THEN** the application leaves the second row empty without showing a default, a previous session value or `unknown`
- **AND** a successful retry displays the full type without an additional request

#### Scenario: Update available

- **WHEN** an update is available on `server-x64-docker` in a wide window
- **THEN** the version appears above `server-x64-docker` with a green release link below it on the left, an accessible name and a tooltip on hover and focus
- **AND** reducing the label font to fit preserves the version font size and dot diameter
- **AND** without an update only the version and full type appear

#### Scenario: Narrow window

- **WHEN** the viewport is 320 CSS pixels wide and an update is available
- **THEN** the version, installation type and update link are hidden

### Requirement: Installation type is read-only

The server SHALL preserve access rules for instance settings. Successful `PUT /instance-settings` responses SHALL include the same `installationType` as reads. Clients cannot change it through settings. Public sign-in options SHALL NOT expose Databasus backup flags, mail settings or database information. The `GET /system/version` contract stays unchanged.

#### Scenario: Administrator saves settings

- **WHEN** an administrator changes registration permissions on `desktop-arm64-rpm`
- **THEN** the request requires no installation type and both the response and subsequent read contain `desktop-arm64-rpm`
- **AND** saving preserves the running mode

#### Scenario: Administrator supplies a different type

- **GIVEN** external registration is closed on `server-x64-docker`
- **WHEN** an administrator sends an otherwise valid `PUT /instance-settings` opening registration with an extra field `installationType=desktop-x64-windows`
- **THEN** the server ignores the extra field and returns 200 with registration open and `installationType=server-x64-docker`
- **AND** the next `GET /instance-settings` confirms both values

#### Scenario: Request without a session

- **WHEN** a visitor requests sign-in options and instance settings
- **THEN** only `installationType` among the new fields is public and the settings request returns 401

#### Scenario: Agent version check

- **WHEN** an agent requests the server version
- **THEN** the response keeps its original format without `installationType`

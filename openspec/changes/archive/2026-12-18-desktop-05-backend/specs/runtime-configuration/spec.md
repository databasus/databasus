## MODIFIED Requirements

### Requirement: Desktop reads ports and password supplied by Electron

The Desktop server SHALL require the internal launcher mode and an open control pipe. After argument validation, managed Desktop startup and database-opening commands SHALL read the selected profile's `desktop.json`. `backendPort` and `postgresPort` SHALL be distinct integers from 1 through 65535. `postgresPassword` SHALL be a nonempty string without NUL. The backend builds its connection string and runs in production mode. The storage probe needs only the directory.

#### Scenario: Electron starts the backend without arguments

- **WHEN** a backend integration fixture supplies `backendPort=4105` and `postgresPort=5438` in the default profile and launches the installed backend in Electron mode with a control pipe and no arguments or `DATABASE_DSN`
- **THEN** the backend uses the profile password for `databasus` at `127.0.0.1:5438` and serves the UI and API at `127.0.0.1:4105`.

#### Scenario: Electron has not created settings

- **WHEN** the default profile lacks `desktop.json` but valid Docker database settings exist
- **THEN** startup reports a profile error before listening or connecting and creates no settings file.

#### Scenario: Invalid settings

- **WHEN** startup or a database command encounters unreadable or malformed `desktop.json`, a missing field or an invalid value
- **THEN** it reports a profile error and exits nonzero before connecting or listening.
- **AND** The file remains unchanged and server settings are ignored.

#### Scenario: Standalone invocation
- **WHEN** someone starts the Desktop server without the internal mode or without its control pipe
- **THEN** refuse before database access and explain how to open Desktop through the launcher

## ADDED Requirements

### Requirement: Desktop reports service lifetime to its launcher

The managed server SHALL signal readiness only for its own bound loopback address after checking logical clients and starting the application. The launcher MUST bound startup and shutdown waits and keep credentials out of diagnostics.

#### Scenario: Startup fails
- **WHEN** a required logical client fails or another application takes the selected HTTP port
- **THEN** identify the failed stage and affected tool or port without declaring readiness or contacting the other application

#### Scenario: Control is lost
- **WHEN** the launcher exits or closes the channel during startup or ordinary service
- **THEN** cancel remaining startup, stop accepting work and drain active operations within the shutdown deadline
- **AND** keep competing launches excluded through shutdown and exit within the deadline, releasing the profile on exit

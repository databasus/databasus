# Spec Delta

## MODIFIED Requirements

### Requirement: Refuse uncertain process ownership

Desktop MUST restrict shutdown to the verified process for its data directory. Before every new server start or database port change, it MUST confirm that no PostgreSQL process is using that directory.

#### Scenario: Conflicting ownership evidence

- **WHEN** a process has a mismatched executable, data directory or port
- **THEN** report the conflict, preserve settings and neither reuse nor stop that process or start a second writer

#### Scenario: The PID file is missing and the saved port is free or occupied

- **WHEN** a PostgreSQL process still uses the data directory or its status is uncertain
- **THEN** leave the settings unchanged, start no second writer and report how to retry

#### Scenario: Quit or startup failure

- **WHEN** the Desktop backend has exited or never started and the OS has not accepted a request to open the update installer
- **THEN** stop the verified PostgreSQL process within a bounded wait or report uncertain shutdown and exit unsuccessfully

#### Scenario: The OS accepts the request to open the update installer

- **WHEN** the OS accepts the update request, even if installation is later cancelled
- **THEN** the launcher exits immediately without waiting for the backend or stopping PostgreSQL
- **AND** the backend keeps the profile locked until it exits under the existing shutdown deadline
- **AND** the next launch must verify ownership before reusing a surviving server or starting another one

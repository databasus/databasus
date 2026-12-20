## ADDED Requirements

### Requirement: The launcher manages one private PostgreSQL server

Desktop SHALL initialize PostgreSQL 17 only in a fresh profile with a random password, password authentication and IPv4 loopback access only. Desktop MUST disable JIT on every managed start. It MUST protect and remove temporary credentials even on failure or cancellation.

#### Scenario: Start after an interruption
- **WHEN** a completed installation reopens
- **THEN** reuse its verified surviving process or start the stopped cluster with ordinary crash recovery, keeping the data and password

### Requirement: Refuse uncertain process ownership

Desktop MUST restrict shutdown to the verified process for its data directory. Before every new server start or database port change, it MUST confirm that no PostgreSQL process is using that directory.

#### Scenario: Conflicting ownership evidence
- **WHEN** a process has a mismatched executable, data directory or port
- **THEN** report the conflict, preserve settings and neither reuse nor stop that process or start a second writer

#### Scenario: The PID file is missing and the saved port is free or occupied
- **WHEN** a PostgreSQL process still uses the data directory or its status is uncertain
- **THEN** leave the settings unchanged, start no second writer and report how to retry

#### Scenario: Quit or startup failure
- **WHEN** the Desktop backend has exited or never started
- **THEN** stop the verified PostgreSQL process within a bounded wait or report uncertain shutdown and exit unsuccessfully

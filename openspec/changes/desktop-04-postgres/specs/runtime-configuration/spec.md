## ADDED Requirements

### Requirement: The launcher manages one private PostgreSQL server

Desktop SHALL initialize PostgreSQL 17 only in a fresh profile with a random password, password authentication and IPv4 loopback access only. It MUST protect and remove temporary credentials even on failure or cancellation.

#### Scenario: Start after an interruption
- **WHEN** a completed installation reopens
- **THEN** reuse its verified surviving process or start the stopped cluster with ordinary crash recovery, keeping the data and password

### Requirement: Refuse uncertain process ownership

Desktop MUST restrict shutdown to the verified process for its data directory. It MUST refuse a database port change unless shutdown is confirmed.

#### Scenario: Conflicting ownership evidence
- **WHEN** a process has a mismatched executable, data directory or port
- **THEN** report the conflict, preserve settings and neither reuse nor stop that process or start a second writer

#### Scenario: The saved port is busy and the process record is missing
- **WHEN** the cluster cannot be confirmed cleanly stopped
- **THEN** leave the settings unchanged, start no second writer and report how to retry

#### Scenario: Quit or startup failure
- **WHEN** the Desktop backend has exited or never started
- **THEN** stop the verified PostgreSQL process within a bounded wait or report uncertain shutdown and exit unsuccessfully

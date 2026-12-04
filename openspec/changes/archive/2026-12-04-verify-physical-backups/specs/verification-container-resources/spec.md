# Spec Delta

## MODIFIED Requirements

### Requirement: An unreachable restored database is reported with its cause

If the database in the restore container has not answered the readiness query the agent runs inside the container before the readiness timeout expires, the verification SHALL fail. The failure message SHALL contain the error output of the last readiness query that finished before the timeout, for example about a refused connection or a rejected login. The failure message SHALL NOT contain the database password.

The restored cluster of a physical verification answers the readiness query only after recovery ends, and recovery lasts as long as WAL replay: the WAL after the backups of the restore set and the WAL inside the backups themselves. Therefore the readiness timeout SHALL NOT apply to it while the server process is alive. The wait SHALL end when the server answers, when the server process exits, or when the verification is cancelled. If the server process exits before it answers the readiness query, the verification SHALL fail. The failure message SHALL say that the server process exited during recovery, and the last lines of the server log SHALL go into the verification's diagnostic under its sanitizing and size-limit rules (spec `backup-verification`). If the verification is cancelled, the agent SHALL stop waiting and remove the container.

#### Scenario: The database never accepts connections

- **WHEN** the database in the restore container stays unreachable because it refuses every connection inside the container
- **THEN** the agent reports a failed verification
- **AND** the failure message says the readiness timeout expired and contains the error output of the last readiness query about the refused connection
- **AND** the failure message does not contain the database password

#### Scenario: Long WAL replay

- **WHEN** the WAL replay of a physical verification lasts longer than the readiness timeout, and the server process stays alive the whole time
- **THEN** after the readiness timeout expires, the agent does not report a timeout failure and keeps waiting
- **AND** when the server answers, the agent runs its post-restore queries, and the verification of a valid restore set is reported completed

#### Scenario: The server exits during recovery

- **WHEN** the server process of a physical verification exits during WAL replay
- **THEN** the agent reports a failed verification, and the failure message says that the server process exited during recovery
- **AND** the verification's diagnostic contains the last lines of the server log

#### Scenario: Cancellation during long WAL replay

- **WHEN** a member cancels a physical verification while its cluster replays WAL
- **THEN** the agent stops waiting and removes the verification container

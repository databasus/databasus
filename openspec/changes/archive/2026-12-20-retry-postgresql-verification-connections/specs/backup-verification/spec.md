# Spec Delta

## ADDED Requirements

### Requirement: Required PostgreSQL reads retry connection timeouts after restore

For each required read after physical or logical restore the agent SHALL allow 30 seconds per connection attempt and at most three attempts including the first. Only a confirmed timeout establishing the connection SHALL trigger another attempt, after two seconds. The agent SHALL retain the restored data, prior results and the full query time limit. Cancellation or an earlier job deadline SHALL stop the wait or attempt and prevent further attempts.

#### Scenario: A connection succeeds on the third attempt

- **WHEN** the first two connections for a required read time out and the third succeeds
- **THEN** the agent waits two seconds after each timeout and runs the read once with its full query time limit
- **AND** verification continues in the same job without another download or restore

#### Scenario: Another failure follows a timeout

- **WHEN** the first connection times out and the second fails authentication
- **THEN** the agent handles the authentication error without a third attempt

#### Scenario: A failure gives no evidence of a connection timeout

- **WHEN** the database is missing, denies access, refuses the connection, reports a statement timeout or returns an ambiguous error
- **THEN** the agent does not repeat the read

#### Scenario: The job stops during a connection or a wait

- **WHEN** the agent receives cancellation or reaches the job deadline during an attempt or between attempts
- **THEN** the agent stops waiting immediately and starts no further attempt

### Requirement: Logical verification retries only the required database size read

Logical verification SHALL apply the required read policy to the restored database size check. After a final failure it SHALL use the existing health probe to classify the failure when the job is active and within its disk budget. The policy SHALL exclude startup checks, restore operations, optional statistics and the health probe.

#### Scenario: The size check recovers

- **WHEN** the first size check connection times out and the next succeeds
- **THEN** the agent uses the returned size and proceeds to optional statistics without a failure probe

#### Scenario: Three timeouts exhaust the size check

- **WHEN** all three connections for the size check time out while the job remains active and within budget
- **THEN** the agent probes the database once without another size check
- **AND** a responsive database leads to backup rejection and an unresponsive database leads to an agent failure subject to the server's retry limit

#### Scenario: An optional connection times out

- **WHEN** the schema count connection times out after a successful size check
- **THEN** the agent skips that statistic without retrying it and continues verification

### Requirement: Connection retry logs protect verification credentials

For each logical or physical retry the agent SHALL log the job ID, job name, verification ID, database, attempt number, connection timeout reason and elapsed time of the failed attempt. Retry records SHALL exclude credentials, SQL and raw command output.

#### Scenario: A retry leaves a safe diagnostic

- **WHEN** a required connection times out once and the second attempt succeeds
- **THEN** one retry record identifies the database, attempt 2, the connection timeout and the duration of attempt 1
- **AND** its job ID, job name and verification ID match the job that issued the read
- **AND** the record contains no password, statement or raw error output

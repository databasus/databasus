# Spec Delta

## MODIFIED Requirements

### Requirement: A physical verification reports a summary of the restored cluster

After restore, the agent SHALL connect to each non-template database that allows connections and report their count, total size, schema and table counts. All summary reads SHALL follow the required read policy in `backup-verification`. A final connection failure SHALL fail verification. The reported restore time SHALL be the set's latest restorable moment for automatic runs, backup completion for backup checks or the fixed target for WAL checks.

#### Scenario: A cluster with three databases

- **WHEN** the source cluster contains three databases with schemas and tables
- **THEN** a successful verification reports three databases, their total size, the total number of schemas and tables and the moment the cluster was restored to

#### Scenario: A database of the cluster refuses a connection

- **WHEN** one of the databases of the restored cluster refuses a connection because its catalog is corrupted
- **THEN** the verification fails with an error about connecting to that database

#### Scenario: The connection for the initial cluster read times out

- **WHEN** the connection to identify the restored cluster's superuser times out once and then succeeds
- **THEN** the agent continues checking recovery, the WAL position and the database list in the same cluster

#### Scenario: One database needs a second attempt

- **WHEN** the agent has checked the first database and the connection to the second times out once before succeeding
- **THEN** it keeps the first result and counts each eligible database exactly once
- **AND** it still checks page checksums after clean shutdown when enabled

### Requirement: A physical verification separates broken backups from agent-side failures

The verification SHALL report a manifest mismatch, chain assembly error, restore error, early end of WAL, final database connection failure or checksum mismatch as a backup failure. It SHALL report an unavailable verification image, an image without `zstd`, an interrupted restore set stream, a vanished container or a reached disk budget as an agent-side failure, which the server retries. Running out of space in the recovery script SHALL count as a reached disk budget.

#### Scenario: The restore set changed while being read

- **WHEN** retention removes an artifact of the restore set while the agent reads it
- **THEN** the attempt ends with an agent-side failure, and the verification is retried with a fresh restore set

#### Scenario: A database connection times out three times

- **WHEN** all three connection attempts for one database time out in an active verification within its disk budget
- **THEN** the verification fails with a connection error naming that database
- **AND** the server does not automatically repeat the restore

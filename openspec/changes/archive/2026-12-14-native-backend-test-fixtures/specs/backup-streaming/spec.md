# Spec Delta

## MODIFIED Requirements

### Requirement: Backup data does not land on the Databasus host's disk

Databasus SHALL stream user database backups directly to storage and restore them from storage to the database without staging data on the host disk. The database may exceed free disk space during backup and any restore that does not require a file.

Three exceptions apply.

1. Streamed WAL segments wait in a local queue for upload.
2. PostgreSQL restores require a file when the request specifies more than one core, excludes extensions or skips user mappings. The requested core count applies even if the tool runs a single job. On Windows, PostgreSQL clients 12 and 13 also require a file because they cannot stream the archive reliably. Before starting, Databasus SHALL check space for the entire archive and clearly explain any refusal due to insufficient space. It removes the temporary archive on success, failure or cancellation.
3. Databasus may stage its own state backup only in encrypted form for independent delivery to multiple destinations and retries. Memory use stays bounded. If space runs out, Databasus reports the failure without publishing a partial backup. It removes temporary archives after delivery or when the bounded retry period ends.

#### Scenario: Database larger than the free disk

- **WHEN** a backup of a 2 TB user database starts on a host with 100 GB free
- **THEN** the backup completes successfully

#### Scenario: Parallel restore without disk space

- **WHEN** a PostgreSQL restore requests more than one core and the backup exceeds available space
- **THEN** Databasus refuses to start
- **AND** the message states how much space is required

#### Scenario: TimescaleDB limits the job count

- **WHEN** a TimescaleDB restore requests four cores without filters, a compatible client will run one job and the archive exceeds available space
- **THEN** Databasus requires a file based on the request and refuses to start the restore

#### Scenario: A restore that skips user mappings without disk space

- **WHEN** a PostgreSQL restore requests one core, skips user mappings and the backup exceeds available space
- **THEN** Databasus refuses to start
- **AND** the message states how much space is required

#### Scenario: Databasus backup delivery is retried

- **WHEN** a completed encrypted Databasus backup needs another delivery attempt
- **THEN** the system can reuse the staged encrypted file without dumping again or storing plaintext

#### Scenario: Databasus backup staging runs out of disk

- **WHEN** space runs out before Databasus finishes staging its own backup
- **THEN** the operation reports failure, publishes no partial archive and removes the temporary file

#### Scenario: Incompatible Windows client

- **WHEN** an unfiltered restore requests one core on Windows with client 12 or 13 and enough disk space
- **THEN** Databasus supplies a fully downloaded temporary archive and removes it when the operation ends

#### Scenario: Interrupted download

- **WHEN** the user cancels the archive download or storage fails during transfer
- **THEN** Databasus removes the partial file and the restore tool never starts or writes backup data to the target database

#### Scenario: Compatible client

- **WHEN** an unfiltered restore requests one core with a Linux client or Windows client 14 or later
- **THEN** the archive streams even when it exceeds free disk space on the host

# Backup Streaming Specification

## Purpose

Defines how backup and restore data moves between a database and a storage, so that the memory and disk Databasus needs do not grow with the size of the database or with the speed difference between the two ends.

## Requirements

### Requirement: Memory per operation does not depend on the backup size

Backup and restore data SHALL move as a stream of bounded chunks, and the producer SHALL NOT run ahead of the consumer by more than a small fixed window. The memory one backup or restore uses SHALL be the same for a 500 MB and a 500 GB database. A slow, throttled or stalled storage SHALL slow the backup down instead of exhausting the host's memory.

#### Scenario: Storage slower than the dump

- **WHEN** a database dumps faster than the storage accepts data
- **THEN** the dump is slowed to the storage's pace
- **AND** the memory used by the backup stays within the fixed window

#### Scenario: Several backups at once

- **WHEN** ten backups run at the same time
- **THEN** their memory together is about ten windows, regardless of the databases' sizes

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

### Requirement: A backup waits for the storage after the dump tool exits

After the tool that produces a backup exits, the backup SHALL keep delivering the tool's remaining output to the storage until the storage has accepted it. A limit of 10 seconds SHALL apply only to waiting for more output from the tool, and the time the storage spends accepting data SHALL NOT count against it. A storage that takes longer than those 10 seconds SHALL NOT by itself fail the backup.

The other limits on a backup stay as they are. A storage error and the 23-hour limit of a logical backup SHALL still fail it. A full or incremental physical backup SHALL keep the limits of "A physical backup tells a stalled source from a slow storage" whether or not its tool has exited. The 10-minute limit on one write covers the delivery of all the backup's data, including what an encrypted backup still buffers when its tool exits. Once all the data is delivered, waiting for the storage to finish the upload has no such limit and ends with the storage's own result or a cancellation.

A process the tool left behind can keep the output open with no data arriving. The backup SHALL fail 10 seconds after the output goes quiet in that case, and Databasus SHALL apply the host's termination guarantees from `external-tool-lifecycle` to the remaining processes.

#### Scenario: Storage finishes long after a successful dump

- **WHEN** a logical dump tool exits successfully and the storage needs longer than 10 seconds to accept the remaining data
- **THEN** the backup waits for the storage
- **AND** the backup completes with all of the tool's output stored

#### Scenario: Physical backup on a slow storage

- **WHEN** the tool of a full or incremental physical backup exits successfully, the storage has already accepted data, and it needs longer than 60 seconds but less than 10 minutes to accept the rest
- **THEN** the backup waits for the storage and completes

#### Scenario: Physical backup on a storage that accepts nothing

- **WHEN** the tool of a full or incremental physical backup has exited, the storage has already accepted data, and it then accepts no data for 10 minutes
- **THEN** the backup fails as a storage upload failure that names the storage

#### Scenario: Dump tool fails while the storage is slow

- **WHEN** a logical dump tool exits with a failure and the storage is still accepting its output
- **THEN** the backup fails with the tool's failure, not with a timeout

#### Scenario: A process left behind holds the output open

- **WHEN** the dump tool exits successfully and a process it started keeps the output open without writing to it
- **THEN** the backup fails about 10 seconds after the output goes quiet
- **AND** on Linux Databasus signals the group before reporting failure and the worker exits without further user action
- **AND** on Windows the worker has exited when Databasus reports failure

#### Scenario: Backup cancelled while waiting for the storage

- **WHEN** a backup is cancelled after its dump tool exited and the storage is not accepting data
- **THEN** the backup ends as cancelled within 10 seconds, without waiting for the storage

### Requirement: A physical backup tells a stalled source from a slow storage

A full or incremental physical backup SHALL fail as a stalled stream only when its tool sends no data for 10 minutes from the start or, after its first data, for 60 seconds. Time the storage spends accepting a write SHALL NOT count against these limits. A storage that does not accept one write within 10 minutes SHALL fail the backup as a storage upload failure. Its fail message SHALL say how long the storage accepted no data, and its notification SHALL name the storage.

#### Scenario: Storage holds one write for minutes in the middle of a backup

- **WHEN** a full physical backup has already stored data and the storage then takes several minutes, but less than 10, to accept the next write
- **THEN** the backup waits for the storage
- **AND** the backup completes with all of the tool's output stored

#### Scenario: Storage accepts nothing for 10 minutes

- **WHEN** the storage of a full or incremental physical backup takes 10 minutes without accepting a write
- **THEN** the backup fails as a storage upload failure, not as a stalled stream
- **AND** the fail message says that the storage accepted no data for 10 minutes
- **AND** the failed-backup notification names the storage

#### Scenario: Tool goes quiet after its first data

- **WHEN** the tool of a full or incremental physical backup has sent data, the storage has accepted all of it, and the tool then sends nothing for 60 seconds
- **THEN** the backup fails as a stalled stream

#### Scenario: Tool sends nothing from the start

- **WHEN** the tool of a full or incremental physical backup sends no data for 10 minutes from the start of the backup
- **THEN** the backup fails as a stalled stream

#### Scenario: A slow write does not shorten the tool's limit

- **WHEN** the storage takes 50 seconds to accept a write, and after that the tool sends nothing for 30 seconds before it sends more data
- **THEN** the backup continues

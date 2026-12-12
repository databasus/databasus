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

A user-database backup SHALL stream from the database to the storage, and a restore from the storage to the database, without writing the backup data to the Databasus host's disk. A user database larger than the host's free disk SHALL be backed up, and restored by every restore except the file-based ones below.

Three cases are exempt. First, WAL segments received through a WAL stream SHALL wait in a local queue until they are uploaded. Second, a PostgreSQL restore needs the archive as a file when it runs with parallel jobs, excludes extensions or skips user mappings, because the tool reads such an archive more than once. Before such a restore, Databasus SHALL check that the disk has room for the whole archive, and SHALL refuse the restore with a clear message when it does not. Third, a backup of Databasus's own internal state SHALL be allowed to stage an encrypted archive for independent multi-destination delivery and retries. This third exception SHALL never stage plaintext, SHALL retain bounded memory use and SHALL report insufficient disk space without publishing a partial backup; temporary archives SHALL be cleaned after delivery or their bounded retry lifetime.

#### Scenario: Database larger than the free disk

- **WHEN** a 2 TB user database is backed up from a host with 100 GB of free disk
- **THEN** the backup completes

#### Scenario: Parallel restore without disk space

- **WHEN** a user starts a parallel restore of a backup larger than the free disk
- **THEN** the restore is refused before it starts
- **AND** the message says how much space the restore needs

#### Scenario: A restore that skips user mappings without disk space

- **WHEN** a user starts a single-job restore of a PostgreSQL backup whose database skips user mappings, and the backup is larger than the free disk
- **THEN** the restore is refused before it starts
- **AND** the message says how much space the restore needs

#### Scenario: Databasus backup delivery is retried

- **WHEN** a completed encrypted Databasus backup file needs another delivery attempt
- **THEN** the system can reuse its encrypted temporary file without rerunning the dump or staging plaintext

#### Scenario: Databasus backup staging runs out of disk

- **WHEN** the host cannot finish the temporary Databasus backup file
- **THEN** the run reports failure, publishes no partial archive and releases its temporary file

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

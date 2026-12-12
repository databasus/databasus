# Spec Delta

## MODIFIED Requirements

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

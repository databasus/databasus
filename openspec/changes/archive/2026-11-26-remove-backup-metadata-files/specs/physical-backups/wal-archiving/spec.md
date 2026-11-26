## MODIFIED Requirements

### Requirement: Storage accepts overlapping segment writes

For a storage of type S3-compatible, Azure Blob, SFTP, FTP, SMB or local, four writers SHALL be able to consume independent upload streams while all four writes remain unfinished. Each writer SHALL store a 16 MiB segment-sized file without mixing, truncating or overwriting another writer's content. Completion SHALL NOT depend on meeting an elapsed-time or transfer-rate threshold.

#### Scenario: Four uploads overlap

- **WHEN** four writers start independent segment uploads and each upload source is held before providing its content
- **THEN** all four writes request content before any source is released
- **AND** after the sources are released, every segment file can be read back with its original content

### Requirement: The periodic archiving log reports upload timing

For each streaming database, the periodic archiving log entry SHALL report the following for the interval since the previous entry:

- the number of segments archived and their size;
- the average and the longest time of each upload step: claiming the segment, writing the segment and committing;
- the highest number of uploads that ran at the same time.

It SHALL keep reporting how many bytes the archive is behind the source.

#### Scenario: Busy interval

- **WHEN** segments were archived since the previous entry
- **THEN** the entry states how many were archived and their size
- **AND** it states the average and the longest time of each upload step
- **AND** it states the highest number of uploads that ran at once

#### Scenario: Quiet interval

- **WHEN** no segment was archived since the previous entry
- **THEN** the entry reports no step timings
- **AND** it still states how many bytes the archive is behind the source

### Requirement: Timeline history is verified against its source cluster

Before publishing new timeline history, Databasus SHALL verify that it was obtained from the configured PostgreSQL cluster and belongs to the requested timeline. A matching file name alone SHALL NOT establish cluster identity. Missing cluster identity, an identity mismatch, a mismatched response name, empty or malformed history, and a timeline that is invalid for the source SHALL prevent publication.

#### Scenario: Another cluster uses the same timeline number

- **WHEN** the source address reaches another cluster with a history file bearing the requested name
- **THEN** Databasus rejects the history
- **AND** no artifact or catalog entry is published for it

#### Scenario: Invalid history response

- **WHEN** the returned history has the wrong name, empty content or invalid ancestor timeline or WAL positions
- **THEN** Databasus rejects the response before writing it to backup storage

#### Scenario: Earlier history is still pending

- **WHEN** history for an earlier timeline remains pending and the configured cluster has since advanced to a later timeline
- **THEN** Databasus can publish the earlier history after verifying its cluster and requested timeline
- **AND** it does not require the requested timeline to equal the cluster's current timeline

### Requirement: Timeline history publication is atomic and repeatable

Databasus SHALL publish a timeline history artifact and its catalog entry as one recoverable result. Repeated or concurrent processing of one database's timeline SHALL retain one published history entry and one matching artifact. Unpublished attempts SHALL remain eligible for cleanup. History publication SHALL obey the current backup storage selection and its generation, including when reusing an existing entry.

#### Scenario: The receiver and a FULL process the same history

- **WHEN** WAL reception and FULL completion concurrently process the same timeline
- **THEN** both resolve to the same published history entry
- **AND** any losing attempt's file is scheduled for cleanup without deleting the winning artifact

#### Scenario: Storage changes during a history upload

- **WHEN** the selected backup storage changes before an in-flight history upload publishes
- **THEN** the old upload cannot publish into the replaced storage
- **AND** its artifact remains covered by the existing cleanup rules
- **AND** the current generation can acquire and publish the required history again

#### Scenario: Acquisition or storage write fails

- **WHEN** acquiring history or writing its artifact fails
- **THEN** no successful history entry is published
- **AND** a locally pending history notification remains available for a later attempt
- **AND** cancellation stops the acquisition without an unbounded wait

## ADDED Requirements

### Requirement: Storage connections are reused across consecutive writes

For a storage of type S3-compatible, Azure Blob, SFTP, FTP or SMB, consecutive successful writes using unchanged settings SHALL reuse healthy connections. FTP data connections are separate from its reusable control connection.

#### Scenario: Small files follow a successful write

- **WHEN** a write establishes a healthy connection and ten 1 KiB files are then written sequentially with unchanged settings
- **THEN** no additional storage session or HTTP connection is opened for those writes

## REMOVED Requirements

### Requirement: Consecutive writes reuse storage connections

**Reason**: The scenario of this requirement is named after metadata files, which no longer exist. A MODIFIED block cannot rename a scenario, so the same rule moves to the requirement "Storage connections are reused across consecutive writes".

**Migration**: The behavior does not change. The connection reuse test checks the new requirement and writes small files without "metadata" in their names.

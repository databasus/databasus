# WAL Archiving Specification

## Purpose

Defines how finalized WAL segments of a streaming PostgreSQL database reach storage, how uploads overlap and respond to cancellation, and when Databasus reports archiving as broken or fallen behind.

## Requirements

### Requirement: Up to four segments of one database upload at the same time

For a database in WAL streaming mode, Databasus SHALL upload up to four finalized WAL segments at the same time. It SHALL NOT upload more than four segments of one database at once. Segments waiting in the local queue SHALL start uploading in ascending order of timeline first and WAL position second. Segments recovered after a restart and segments set aside from the receiver's resume path SHALL go through the same limit.

#### Scenario: Slow storage with a queued backlog

- **WHEN** eight finalized segments wait in the local queue and the first four uploads are held in progress
- **THEN** four segments are uploading at once
- **AND** the remaining four wait until an upload slot becomes available

#### Scenario: Limit is never exceeded

- **WHEN** fifty finalized segments wait in the local queue
- **THEN** at no moment are more than four of that database's segments uploading

#### Scenario: Start order follows WAL position

- **WHEN** segments 10, 11, 12, 13 and 15 wait in the local queue, segment 14 waits among the segments set aside from the receiver's resume path, and one upload slot frees up after 10 to 13 have started
- **THEN** segment 14 starts next
- **AND** segment 15 starts only after segment 14

### Requirement: A segment is uploaded by at most one upload at a time

Databasus SHALL NOT start a second upload of a segment while an upload of that segment is still running. A segment whose upload failed SHALL stay in the local queue and SHALL be retried on a later pass.

#### Scenario: Queue is scanned while a slow upload runs

- **WHEN** a segment's upload is still running and the next scan of the local queue finds that segment's file
- **THEN** no second upload of that segment starts
- **AND** no "held by another in-flight claim" warning is logged for it

#### Scenario: Failed upload is retried

- **WHEN** a segment's storage write fails
- **THEN** the segment's file stays in the local queue
- **AND** a later pass uploads it again under a new object name

### Requirement: Storage accepts overlapping segment writes

For a storage of type S3-compatible, Azure Blob, SFTP, FTP, SMB or local, four writers SHALL be able to consume independent upload streams while all four writes remain unfinished. Each writer SHALL store a 16 MiB segment-sized file without mixing, truncating or overwriting another writer's content. Completion SHALL NOT depend on meeting an elapsed-time or transfer-rate threshold.

#### Scenario: Four uploads overlap

- **WHEN** four writers start independent segment uploads and each upload source is held before providing its content
- **THEN** all four writes request content before any source is released
- **AND** after the sources are released, every segment file can be read back with its original content

### Requirement: SFTP streams keep blocks in flight

An SFTP upload from a source whose length is unknown SHALL continue consuming source blocks while an earlier write acknowledgement is pending. The resulting file SHALL retain the complete original content.

#### Scenario: Acknowledgement is withheld

- **WHEN** an SFTP upload has opened its remote file and the response to its first data block is withheld
- **THEN** the upload consumes another source block before that response is released
- **AND** after responses resume, the uploaded file can be read back with its original content

### Requirement: Storage connections opened with old settings are never used again

A write SHALL use only a connection opened with the storage's current settings, and it SHALL authenticate with the storage's current credentials. After a storage's connection settings or credentials change, the next write SHALL use the new ones. A connection that has been idle for five minutes SHALL be closed. A deleted storage SHALL receive no further writes.

#### Scenario: Credentials are changed to wrong ones

- **WHEN** a write to a storage succeeds, the storage's password is then changed to a wrong one, and another write follows
- **THEN** the second write fails with an authentication error

#### Scenario: Credentials are corrected

- **WHEN** a write fails because of wrong credentials and the credentials are then corrected
- **THEN** the next write succeeds

#### Scenario: Idle connection

- **WHEN** no write reaches a storage for five minutes
- **THEN** every connection Databasus kept open to that storage is closed

#### Scenario: Storage is deleted

- **WHEN** a write to a storage succeeds and the storage is then deleted
- **THEN** a further write for that storage fails
- **AND** no connection to that storage stays open five minutes after the last write

### Requirement: A storage that stops answering does not hold an upload

For a storage of type S3-compatible, Azure Blob, SFTP, FTP or SMB, cancellation of an upload whose storage has stopped answering SHALL make the write fail without waiting for the storage response. The connection it used SHALL be closed. A later write SHALL NOT reuse that connection. Cancellation checks SHALL observe operation completion rather than enforce a machine-dependent elapsed-time threshold.

#### Scenario: Storage goes silent mid-write

- **WHEN** a storage response is withheld while a segment is being written and the upload is cancelled
- **THEN** the write fails while the response remains withheld
- **AND** the upload slot is free for the next segment
- **AND** the next write to that storage opens a new connection

### Requirement: A WAL gap is reported only for a segment that will not arrive

When a segment is archived and the archived segment just before it on the same timeline does not end where it starts, Databasus SHALL check the segment that ends where the archived segment starts. It SHALL report a WAL gap only if that segment is neither waiting as a full-size file in the local queue or among the segments set aside from the receiver's resume path, including while it uploads, nor recorded in the catalog as claimed or archived. A file shorter than a full segment does not count as waiting, because the receiver never streams a segment below its resume point again. When the hole spans several segments, only that one segment decides. The reported gap SHALL end at the start of the archived segment and SHALL start at the end of the nearest earlier segment on the same timeline that is archived or still waiting as a full-size file in either place. A gap SHALL be reported at most once per streaming session, even when segments around it finish out of order.

#### Scenario: Later segment finishes first

- **WHEN** segment 11 finishes uploading while segment 10 is still uploading
- **THEN** no WAL gap is reported
- **AND** no gap is reported after segment 10 finishes either

#### Scenario: Earlier segment failed and waits for a retry

- **WHEN** segment 11 is archived while segment 10's last upload attempt failed and its file still waits in the local queue
- **THEN** no WAL gap is reported

#### Scenario: Segment that was never received

- **WHEN** segment 20 is archived, segment 19 was never received, and segment 18 is the newest archived segment before it
- **THEN** one WAL gap notification is sent for the range between the end of segment 18 and the start of segment 20

#### Scenario: Segment before the hole is still uploading

- **WHEN** segment 20 is archived, segment 19 was never received, segment 18 is still uploading, and segment 17 is the newest archived segment before segment 20
- **THEN** one WAL gap notification is sent for the range between the end of segment 18 and the start of segment 20

#### Scenario: Segment before the gap left only a short file

- **WHEN** segment 21 is archived, segment 20 exists in the local queue only as a file shorter than a full segment, and segment 19 is the newest archived segment before it
- **THEN** one WAL gap notification is sent for the range between the end of segment 19 and the start of segment 21

#### Scenario: Hole spanning several segments

- **WHEN** segment 30 is archived, segment 27 is the newest archived segment before it, and neither segment 28 nor segment 29 is queued or in the catalog
- **THEN** one WAL gap notification is sent for the range between the end of segment 27 and the start of segment 30

#### Scenario: Two gaps finish out of order

- **WHEN** a gap before segment 40 is reported first and a gap before segment 30 is found afterwards
- **THEN** the gap before segment 30 is reported as well

### Requirement: Archiving counts as fallen behind when the gap-free archive stops advancing

Databasus SHALL track the archive progress point: the WAL position up to which every received segment is archived. It is the start of the oldest segment still uploading, waiting in the local queue or set aside from the receiver's resume path, or the end of the newest archived segment when no older segment is pending. A segment on an older timeline than the newest archived segment counts as older. A segment file counts as pending even when it is shorter than a full segment, because restore cannot pass that position until the segment is archived. Such a file is reported through this alert, not through a WAL gap notification. The "archiving fell behind" alert SHALL fire when the source keeps writing while the archive progress point does not advance for longer than the staleness threshold, even if newer segments keep being archived.

#### Scenario: One segment keeps failing while others succeed

- **WHEN** segment 50's upload fails on every attempt for longer than the staleness threshold, the source keeps writing, and segments 51 to 90 are archived in that time
- **THEN** the "archiving fell behind" alert fires

#### Scenario: Short segment file stays in the queue

- **WHEN** a segment file shorter than a full segment stays in the local queue for longer than the staleness threshold while the source keeps writing and later segments are archived
- **THEN** the "archiving fell behind" alert fires

#### Scenario: Out-of-order finishing within the threshold

- **WHEN** segments finish out of order but every pending segment is archived within a few seconds
- **THEN** the "archiving fell behind" alert does not fire

#### Scenario: Idle source

- **WHEN** the source writes nothing and no segment is pending
- **THEN** the "archiving fell behind" alert does not fire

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

Databasus SHALL publish a timeline history artifact and its catalog entry as one recoverable result. Repeated or concurrent processing of one database's timeline in one source cluster SHALL retain one published history entry and one matching artifact. Unpublished attempts SHALL remain eligible for cleanup. A new history publication attempt SHALL write to the current primary storage. An attempt SHALL publish into the storage that was primary when it started, under that storage's list row. It SHALL publish only while that list row exists and no physical history reset has happened since the attempt started. The same check SHALL apply when an attempt reuses an existing entry. An existing entry SHALL be reused wherever its stored copies lie.

#### Scenario: The receiver and a FULL process the same history

- **WHEN** WAL reception and FULL completion concurrently process the same timeline
- **THEN** both resolve to the same published history entry
- **AND** any losing attempt's file is scheduled for cleanup without deleting the winning artifact

#### Scenario: Storage changes during a history upload

- **WHEN** the storage an in-flight history upload writes to is removed from the list before the upload publishes
- **THEN** the old upload cannot publish into the removed storage
- **AND** its artifact remains covered by the existing cleanup rules
- **AND** while the WAL stream runs, the history of that timeline is published in the current primary storage within a minute, as "Lost timeline history is published again from the source database" in `physical-backup-copies` requires

#### Scenario: The list is reordered during a history upload

- **WHEN** the list A, B becomes B, A before an in-flight history upload to A publishes
- **THEN** the upload publishes into A, and the history entry has a `STORED` copy in A and a `PENDING` copy in B

#### Scenario: An existing entry in a secondary storage

- **WHEN** the history of timeline 2 is stored only in B, and a FULL on timeline 2 processes that history while the primary storage is A
- **THEN** the FULL reuses the existing entry and publishes no second history for timeline 2

#### Scenario: The physical history resets during a history upload

- **WHEN** a history upload to A is in flight, and a list change leaves no available chain, so the physical history resets
- **THEN** the old upload publishes no history entry, and its artifact is scheduled for cleanup
- **AND** an old attempt that finds an existing entry for its timeline gets the same refusal and does not reuse it

#### Scenario: Acquisition or storage write fails

- **WHEN** acquiring history or writing its artifact fails
- **THEN** no successful history entry is published
- **AND** a locally pending history notification remains available for a later attempt
- **AND** cancellation stops the acquisition without an unbounded wait

### Requirement: Every WAL session belongs to the configured cluster

Before accepting WAL from a new source connection, Databasus SHALL compare the system identifier reported on that connection with the saved system identifier of the configured database's current source cluster. The connection that supplies WAL SHALL be the connection whose identity was verified. This applies to initial reception, reception after a Databasus restart, and every reconnect, including any reconnect performed inside a receiver. Missing saved identity SHALL prevent reception rather than cause Databasus to learn an identity from the current address.

An identity mismatch SHALL prevent foreign WAL from entering the configured database's local queue, backup storage or catalog. Matching credentials, slot names, timeline numbers, WAL positions or WAL filenames SHALL NOT substitute for identity verification. A failed identity check SHALL NOT update the saved identifier. A connection to a cluster of another PostgreSQL major that physical backups support SHALL NOT supply WAL on that connection either; Databasus SHALL adopt that cluster as a new source cluster, as the `physical-backups/source-clusters` spec defines, and SHALL accept its WAL only on a later connection verified against the adopted identity.

#### Scenario: First reception reaches an unrelated cluster

- **WHEN** the configured address accepts a replication connection to another cluster of the same PostgreSQL major with working credentials, a matching timeline, overlapping WAL positions and the configured slot
- **THEN** Databasus rejects reception because the system identifier differs
- **AND** no WAL from that cluster enters the configured database's queue, storage or catalog

#### Scenario: Running reception reconnects to another cluster

- **WHEN** reception from the expected cluster loses its connection and a subsequent connection reaches an unrelated cluster of the same PostgreSQL major with otherwise compatible replication settings
- **THEN** the new connection is verified and refused before its WAL is accepted

#### Scenario: Preliminary checks and WAL reception reach different clusters

- **WHEN** preliminary SQL checks reach the expected cluster but a new WAL connection reaches an unrelated cluster of the same PostgreSQL major
- **THEN** the actual WAL connection is refused because of its system identifier
- **AND** this applies both to initial reception and to a reconnect of an already running receiver

#### Scenario: Saved identity is missing

- **WHEN** a database configured for WAL reception has no saved system identifier
- **THEN** Databasus refuses reception until the configuration has a valid saved identity
- **AND** it does not accept the identity supplied by the current endpoint as a replacement

#### Scenario: The address reaches an upgraded cluster

- **WHEN** a WAL connection reaches a cluster with another system identifier and a PostgreSQL major one above the current source cluster's
- **THEN** no WAL of that connection enters the previous source cluster's queue, storage or catalog
- **AND** WAL of the next verified connection to the adopted cluster belongs to the new source cluster

### Requirement: WAL receiver setup has a bounded lifetime

Each receiver attempt SHALL bound setup until the verified upstream session first enters replication. This bound SHALL include native receiver commands after local connection startup. A setup timeout SHALL stop the child, close the attempt's connections and release its private socket before retrying through normal supervision. The timeout SHALL NOT limit ongoing streaming after setup succeeds.

#### Scenario: Native setup stalls after successful identity verification

- **WHEN** the actual WAL session passes identity verification but the source stops answering a subsequent native setup command before entering replication
- **THEN** the setup deadline ends the attempt with a retryable outcome without reporting streaming
- **AND** the attempt releases its child, connections and private socket before another attempt starts
- **AND** a later attempt can stream when the source responds again

### Requirement: Identity refusal preserves the original recoverable archive

Rejecting a foreign source SHALL leave the expected cluster's existing backups and legitimate completed queued WAL available. Queued segments SHALL either remain available for the existing upload mechanism or be archived normally; refusal SHALL NOT discard them to reset reception. An ordinary Databasus restart with completed queued WAL SHALL obey the same rule. Normal retention and explicit user deletion remain governed by their existing requirements. When the foreign source is adopted as a new source cluster instead, the `physical-backups/source-clusters` spec keeps the previous cluster's archive restorable.

#### Scenario: Restart with original WAL queued and a foreign source

- **WHEN** Databasus stops normally with completed WAL of cluster A still queued and starts with its saved address now reaching cluster B of the same PostgreSQL major
- **THEN** reception from B is refused
- **AND** completed queued WAL of A remains available locally or through its normal archived representation
- **AND** existing backups of A remain downloadable

#### Scenario: Original copy remains recoverable after refusal

- **WHEN** a foreign source has been refused and the expected source returns
- **THEN** an existing valid recovery point from before the refusal can be downloaded and restored with the original cluster's data
- **AND** retaining catalog rows alone does not establish successful recovery

### Requirement: WAL reception resumes only against the saved identity

While WAL streaming remains enabled, Databasus SHALL retry a refused source through its normal receiver supervision without changing the saved identifier. Once the expected source returns and a verified WAL session begins streaming, reception SHALL resume with the retained queue and existing resume rules. An identity refusal alone SHALL NOT request a slot rebuild or a replacement FULL. Adopting a new source cluster is not a refusal; its slot and its FULL follow the `physical-backups/source-clusters` spec. Existing backup-scheduler rules for an unresolved backup identity mismatch remain unchanged.

#### Scenario: Wrong source remains behind the address

- **WHEN** later receiver attempts still reach an unrelated cluster of the same PostgreSQL major
- **THEN** each attempt is refused without receiving foreign WAL or adopting its identity

#### Scenario: Expected source returns

- **WHEN** the address again reaches the configured cluster after an identity refusal
- **THEN** a later supervised attempt verifies that cluster and resumes WAL reception without requiring the operator to change the saved identifier or erase the queue

#### Scenario: Backups were independently paused by their identity check

- **WHEN** reception has resumed against the expected cluster but automatic backups were paused by an unresolved backup identity mismatch
- **THEN** WAL resumption does not clear that backup failure
- **AND** automatic backups resume only after the existing successful operator-requested FULL recovery condition is met

### Requirement: Conflicting timeline history blocks its fork point

When Databasus publishes verified history for a database and timeline, it SHALL record the history's parent timeline and its fork point's LSN with the published entry. When the database already has a published entry for that timeline, Databasus SHALL compare the parent timeline and fork point's LSN of the fresh history with those of the entry:

- If they match, the entry SHALL be reused unchanged.
- If they differ, for example because a cluster restored from a backup reused a timeline number with another fork point, the entry's artifact, parent timeline and fork point SHALL be kept, the entry SHALL be marked conflicting, and nothing new SHALL be published. The mark SHALL be permanent: a later report that matches the entry SHALL NOT make the fork point usable again. No restore set SHALL cross a conflicting fork point, and no incremental backup SHALL extend a chain across it. The conflict SHALL be logged with the database and timeline, without the history contents.
- If the entry was published by a Databasus version that did not record fork points, the entry SHALL be reused unchanged and SHALL NOT be marked conflicting. Its fork point stays unknown and therefore unusable.

Matching cluster identity SHALL NOT establish that two histories describe the same branch.

#### Scenario: Same timeline number, different fork point

- **WHEN** history for timeline 2 is published with a fork point at one LSN and the source later reports a valid history for timeline 2 with another fork point
- **THEN** the published artifact, parent timeline and fork point are kept, the entry is marked conflicting, and nothing new is published
- **AND** a warning names the database and timeline and contains no history contents
- **AND** a restore target that would require crossing into timeline 2 from an earlier timeline is refused with `409` and code `target_time_unreachable`
- **AND** an incremental backup that would extend an earlier-timeline chain onto timeline 2 ends as `CHAIN_BROKEN` with reason `TIMELINE_SWITCH_DETECTED`

#### Scenario: The same history arrives again

- **WHEN** the source reports history for a timeline whose parent timeline and fork point match a published entry that was never marked conflicting
- **THEN** the published entry is reused and the fork point remains usable

#### Scenario: A conflict mark persists

- **WHEN** an entry was marked conflicting and the source later reports history whose parent timeline and fork point match the entry
- **THEN** the entry stays marked conflicting and its fork point stays unusable

#### Scenario: History arrives for an entry published without a fork point

- **WHEN** an entry for timeline 2 was published by an earlier Databasus version without a fork point and the source reports history for timeline 2
- **THEN** the entry is reused unchanged, no new entry is published and the entry is not marked conflicting
- **AND** a restore target that would require crossing into timeline 2 from an earlier timeline is refused with `409` and code `target_time_unreachable`

### Requirement: Storage connections are reused across consecutive writes

For a storage of type S3-compatible, Azure Blob, SFTP, FTP or SMB, consecutive successful writes using unchanged settings SHALL reuse healthy connections. FTP data connections are separate from its reusable control connection.

#### Scenario: Small files follow a successful write

- **WHEN** a write establishes a healthy connection and ten 1 KiB files are then written sequentially with unchanged settings
- **THEN** no additional storage session or HTTP connection is opened for those writes

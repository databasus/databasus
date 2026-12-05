# Spec Delta

## MODIFIED Requirements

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

## MODIFIED Requirements

### Requirement: Timeline history publication is atomic and repeatable

Databasus SHALL publish a timeline history artifact and its catalog entry as one recoverable result. Repeated or concurrent processing of one database's timeline SHALL retain one published history entry and one matching artifact. Unpublished attempts SHALL remain eligible for cleanup. A new history publication attempt SHALL write to the current primary storage. An attempt SHALL publish into the storage that was primary when it started, under that storage's list row. It SHALL publish only while that list row exists and no physical history reset has happened since the attempt started. The same check SHALL apply when an attempt reuses an existing entry. An existing entry SHALL be reused wherever its stored copies lie.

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

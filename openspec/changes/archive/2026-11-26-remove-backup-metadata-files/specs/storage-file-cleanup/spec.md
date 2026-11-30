## MODIFIED Requirements

### Requirement: Catalog removal and deletion requests are atomic

The system SHALL commit the removal or terminal failure of catalog records together with durable deletion requests for all files those records own. It SHALL NOT perform remote storage deletion while holding that catalog transaction open.

The explicit lost-server recovery procedure in `databasus-recovery` is an exception for copied source-instance obligations and interrupted-operation normalization. It SHALL not replay those stale obligations against surviving storages and SHALL explain the resulting manual-cleanup limitation. This exception SHALL NOT apply to an ordinary restart, upgrade or failed live operation; their cleanup obligations remain durable and retryable.

#### Scenario: Backup is removed while storage is unavailable

- **WHEN** retention or a user removes a backup while its storage provider is unavailable
- **THEN** the catalog removal and its deletion requests commit together
- **AND** the system retries the remote deletion after storage becomes available

#### Scenario: Deletion request cannot be persisted

- **WHEN** the system cannot persist every required deletion request
- **THEN** the related catalog removal or terminal state change rolls back
- **AND** the catalog continues to identify the files that still exist

#### Scenario: A cascade rolls back after part of it succeeded

- **WHEN** a cascading removal fails partway and its transaction rolls back
- **THEN** every catalog record it touched is restored
- **AND** none of the files those records name have been removed from storage

#### Scenario: A database with physical backups is deleted

- **WHEN** database deletion cascades FULL, INCR, WAL, history or manifest catalog rows
- **THEN** exact deletion requests for every referenced artifact are committed before the cascade removes the rows that name them
- **AND** a failure to persist them stops the database removal

#### Scenario: Deletion is requested more than once

- **WHEN** deletion of a file with the same storage identifier and file name is requested repeatedly
- **THEN** the system retains one cleanup obligation
- **AND** each request succeeds without creating competing deletions

## ADDED Requirements

### Requirement: Every failed backup attempt discards its files

The system SHALL leave the pending deletion in place for every file produced by an unsuccessful logical or physical backup operation, even when storage accepted the file before another stage failed. The owning backup flow SHALL identify the base file and each manifest, WAL segment or history file that belongs to that operation.

`databasus-recovery` describes the exception for lost-server recovery.

#### Scenario: Logical dump fails after producing output

- **WHEN** a logical backup tool produces bytes and then exits with an error
- **THEN** the backup is marked failed
- **AND** the partial or completed storage file is eventually absent

#### Scenario: Physical backup stream fails after producing output

- **WHEN** a physical FULL or INCR stream writes bytes and then ends unsuccessfully
- **THEN** the backup is not published as completed
- **AND** its base file and manifest are eventually absent

#### Scenario: Manifest creation fails

- **WHEN** the base archive of a physical FULL or INCR is stored but its required manifest cannot be produced or published
- **THEN** every file produced for that attempt is eventually absent

#### Scenario: WAL or history catalog commit fails

- **WHEN** a WAL segment or timeline history file reaches storage but its catalog transaction does not commit
- **THEN** that file is eventually absent
- **AND** a later retry uses a different per-attempt object name

#### Scenario: Active backup is canceled

- **WHEN** a user or scheduler cancels a backup that may still be writing
- **THEN** every file from the canceled attempt is eventually absent
- **AND** no file is removed while its write is still running

## REMOVED Requirements

### Requirement: Every failed backup path discards its files

**Reason**: The manifest failure scenario of this requirement is named "Sidecar creation fails", although `.metadata` files no longer exist, and a MODIFIED block cannot rename a scenario. The same rule moves to the requirement "Every failed backup attempt discards its files", where the manifest scenario is named "Manifest creation fails".

**Migration**: The behavior does not change, except that a failed attempt no longer produces `.metadata`. The tests of failed-attempt cleanup check the new requirement.

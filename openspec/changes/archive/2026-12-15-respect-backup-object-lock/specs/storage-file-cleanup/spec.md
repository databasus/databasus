# Spec Delta

## MODIFIED Requirements

### Requirement: Catalog removal and deletion requests are atomic

The system SHALL commit the removal or terminal failure of catalog records together with durable deletion requests for all files those records own. For local storage this includes every stored file and every registered unfinished file. A planned name without a stored file or registration SHALL NOT create a deletion request. The system SHALL NOT perform remote storage deletion while holding that catalog transaction open.

The explicit lost-server recovery procedure in `databasus-recovery` is an exception for copied source-instance obligations and interrupted-operation normalization. It SHALL not replay those stale obligations against surviving storages and SHALL explain the resulting manual-cleanup limitation. This exception SHALL NOT apply to an ordinary restart, upgrade or failed live operation; their cleanup obligations remain durable and retryable.

For retention and manual backup deletion, `backup-deletion-protection` SHALL apply before removal. An outage after this check SHALL NOT cancel the cleanup obligation.

#### Scenario: Backup is removed while storage is unavailable

- **WHEN** retention or a user removes a backup while a non-S3 storage provider is unavailable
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
- **THEN** the cascade commits exact deletion requests for every stored artifact, every registered unfinished local file and every referenced remote artifact together with removal of the catalog rows
- **AND** a planned local manifest that was never registered creates no obligation
- **AND** a failure to persist them stops the database removal

#### Scenario: Deletion is requested more than once

- **WHEN** deletion of a file with the same storage identifier and file name is requested repeatedly
- **THEN** the system retains one cleanup obligation
- **AND** each request succeeds without creating competing deletions

#### Scenario: S3 cannot confirm protection

- **WHEN** the original S3 destination cannot be reached during a backup deletion check
- **THEN** the backup stays listed and no deletion request is created

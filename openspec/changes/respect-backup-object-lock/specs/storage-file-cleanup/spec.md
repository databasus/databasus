# Spec Delta

## MODIFIED Requirements

### Requirement: Catalog removal and deletion requests are atomic

The system SHALL commit the removal or terminal failure of catalog records together with durable deletion requests for all files those records own. For local storage this includes every stored file and every registered unfinished file. A planned name without a stored file or registration SHALL NOT create a deletion request. The system SHALL NOT perform remote storage deletion while holding that catalog transaction open.

The explicit lost-server recovery procedure in `databasus-recovery` is an exception for copied source-instance obligations and interrupted-operation normalization. It SHALL not replay those stale obligations against surviving storages and SHALL explain the resulting manual-cleanup limitation. This exception SHALL NOT apply to an ordinary restart, upgrade or failed live operation; their cleanup obligations remain durable and retryable.

The manual and automatic backup decisions in `backup-deletion-protection` SHALL precede catalog removal. For administrative removal and unpublished files, the durable request SHALL survive a lock, outage or restart. Deferred files SHALL count as pending. The overdue count SHALL use the later of the scheduled attempt time and the verified minimum deadline. Normal waiting SHALL NOT count as a failure. Unknown protection and indefinite holds SHALL be rechecked with bounded backoff. Before deleting any committed object for any cleanup origin, including accepted manual deletion and retention, cleanup SHALL verify every owned version at the original destination and defer the entire file while any check is unresolved, any hold remains or a deadline is still active.

#### Scenario: Backup is removed while storage is unavailable

- **WHEN** an allowed administrative change or a deletion needing no further protection check removes a backup while its storage provider is unavailable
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

#### Scenario: A second request arrives before expiry

- **WHEN** another removal requests cleanup of a file already deferred until a confirmed deadline
- **THEN** the durable request cannot run earlier and remains included in pending cleanup counts

#### Scenario: Protection changes after catalog removal

- **WHEN** a provider extends protection after the eligibility check but before physical removal
- **THEN** the system retains the obligation, refreshes the deadline and never reports physical completion from a marker

#### Scenario: One version cannot be inspected

- **WHEN** the worker finds unprotected chunks but cannot confirm protection on another version of the same file
- **THEN** it makes zero deletion calls for that file and retains the obligation
- **AND** cleanup resumes after every check succeeds and every protection ends

#### Scenario: The storage address changed

- **WHEN** a deferred request names a destination different from the current storage address
- **THEN** the worker leaves the request pending without inspecting or deleting files at the replacement destination

#### Scenario: Late protection before the first worker pass

- **WHEN** a version becomes protected after manual deletion or retention commits and before the worker runs
- **THEN** the worker issues no committed-object deletion calls for any chunk of the file
- **AND** before the new deadline the file is pending but not overdue even if its ordinary retry time has passed

#### Scenario: Inventory outlives a claim

- **WHEN** an inspection spans several claims and a restart
- **THEN** new owners resume complete pages, stale owners cannot update progress and only a fully verified inventory permits removal

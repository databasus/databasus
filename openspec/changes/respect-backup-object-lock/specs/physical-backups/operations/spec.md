# Spec Delta

## MODIFIED Requirements

### Requirement: Deleting removes a backup and the backups built on it

Deleting an eligible full backup SHALL remove it and every incremental backup built on it. Deleting an eligible incremental backup SHALL remove it and only its descendants. An eligible backup that is running SHALL be removed before the response, and its process SHALL stop afterwards. Both SHALL answer `204`. An ID that names no full or incremental backup, the ID of a WAL segment included, SHALL get `404` with `code` `not_found` and SHALL delete nothing. The `physical-backup-wal-ranges` spec holds the scenario for a WAL segment.

Before removing anything, the service SHALL apply `backup-deletion-protection` to the exact cascade, including all WAL deleted with orphaned timeline history, even before the full backup starts. An unrelated chain or a shared segment that survives the deletion SHALL NOT block it. After inspection and revalidation, manual deletion SHALL commit the complete catalog change and its cleanup requests in one transaction. Only retention MAY commit across multiple passes.

#### Scenario: Deleting a full backup with incrementals

- **WHEN** a member deletes a completed full backup that has two incremental backups
- **THEN** the response is `204`, and neither the full backup nor its incremental backups are listed

#### Scenario: Deleting a running backup

- **WHEN** a member deletes a full backup that is running
- **THEN** the response is `204`, the list read right after it no longer shows the backup, and its `pg_basebackup` process ends

#### Scenario: A large cascade needs background inspection

- **WHEN** the affected files exceed the manual request budget and protection is unresolved without a confirmed hold
- **THEN** the request returns 409 `backup_protection_unknown` and the entire cascade stays available while inspection continues without queuing deletion
- **AND** completion alone removes nothing and a fresh authorized request returns 204 after clearance and revalidation of the unchanged eligible cascade

#### Scenario: A hold appears after manual catalog removal

- **WHEN** a cleared manual cascade exceeds the retention batch budget and a hold appears after its single catalog commit but before physical cleanup
- **THEN** the response is 204, the entire affected cascade is absent from the catalog and cleanup defers the held file

#### Scenario: A late protection check blocks a manual cascade

- **WHEN** a hold is discovered during inspection before manual removal of a cascade larger than the retention batch budget
- **THEN** the response is 409 `backup_protected` and no catalog or queued removal changes commit

#### Scenario: A protected descendant

- **WHEN** a member deletes a full backup whose last incremental is still protected
- **THEN** the request returns 409 and the entire chain and its recovery data remain available

#### Scenario: An independent branch is protected

- **WHEN** an incremental deletion affects no protected file but an unrelated chain has a lock
- **THEN** only the requested incremental and its descendants are removed

#### Scenario: A protected sibling is outside the subtree

- **WHEN** a later incremental under the same full is a protected sibling of the selected incremental
- **THEN** the eligible selected subtree is deleted and the sibling survives

#### Scenario: Removing history reaches older WAL

- **WHEN** removing orphaned history would delete protected WAL from before the full backup's start
- **THEN** no first WAL batch commits and the entire cascade waits

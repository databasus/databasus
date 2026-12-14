# Spec Delta

## MODIFIED Requirements

### Requirement: Deleting a backup deletes all its copies

Retention, manual backup deletion and database deletion SHALL delete a backup together with all its copies and queue the file of each copy for deletion in its storage in one transaction. Deleting an eligible backup that is being copied SHALL be allowed: the copying SHALL stop, and its partly written file SHALL remain queued until confirmed absent or until explicit cleanup abandonment under `storage-file-cleanup`.

Manual and policy removals SHALL first satisfy `backup-deletion-protection` across all stored copies. Database deletion SHALL instead preserve deferred cleanup for the removed files.

#### Scenario: Retention deletes a backup with three copies

- **WHEN** retention deletes a backup stored in A, B and C
- **THEN** the backup disappears from the list, and the files in A, B and C are queued for deletion

#### Scenario: Deletion during copying

- **WHEN** the user deletes an eligible backup while an unprotected copy is being written to B
- **THEN** the response is 204, the backup disappears, and successful cleanup removes all files

#### Scenario: One locked destination

- **WHEN** retention selects a backup with a protected secondary copy
- **THEN** the primary and secondary copies remain in the catalog and no deletion request is made

#### Scenario: The primary is protected while copying

- **WHEN** a member requests deletion while the stored primary is protected
- **THEN** the response is 409 and the copy in progress continues

#### Scenario: Only the unpublished copy is locked

- **WHEN** the stored copies permit manual deletion and deletion commits before a protected secondary upload publishes
- **THEN** deletion returns 204, publication is refused and cleanup of the unfinished upload waits until protection ends unless explicitly abandoned

#### Scenario: Protected publication wins the race

- **WHEN** the protected secondary commits after initial inspection but before manual or automatic removal
- **THEN** manual deletion returns 409 and retention skips removal
- **AND** both copies remain available without new deletion requests

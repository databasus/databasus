# Spec Delta

## MODIFIED Requirements

### Requirement: Deleting a backup deletes all its copies

Manual deletion and retention SHALL first satisfy `backup-deletion-protection`. Database deletion remains independent of that check. Successful removal SHALL delete the backup and its copy records and queue cleanup of their files in one transaction. It SHALL stop active copying. Any registered unfinished file SHALL remain queued until confirmed absent or cleanup is explicitly abandoned under `storage-file-cleanup`.

#### Scenario: Retention deletes a backup with three copies

- **WHEN** retention clears a backup stored in A, B and C for removal
- **THEN** the backup disappears from the list, and the files in A, B and C are queued for deletion

#### Scenario: Deletion during copying

- **WHEN** a user deletes a backup whose stored copies pass the check while another copy is being written to B
- **THEN** the response is 204, the backup disappears and copying stops
- **AND** cleanup removes the unfinished file once protection permits deletion

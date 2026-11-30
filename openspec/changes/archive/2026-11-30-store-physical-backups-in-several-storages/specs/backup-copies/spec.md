## ADDED Requirements

### Requirement: A logical config keeps working when a storage fails

A failure of one storage of a logical config's list SHALL NOT prevent work with the others. While the primary storage is unavailable, dumps SHALL fail with a failed-backup notification, and copies to it SHALL wait. The user SHALL be able to put another storage first or remove the unavailable one, and the following dumps SHALL be written to the new primary storage. After the storage returns, every waiting copy SHALL be stored without any user action.

#### Scenario: The primary storage is down, and the user puts B first

- **WHEN** the primary storage A of the list A, B is unavailable, and the user saves the list B, A
- **THEN** the next dump is written to B and completes, and its copy in A is `FAILING` after the first attempt
- **AND** after A returns, every copy in A becomes `STORED`, including the copies of backups taken during the failure

#### Scenario: The user removes the unavailable primary storage

- **WHEN** the primary storage A is unavailable, a dump to A is still running, and the user removes A from the list A, B
- **THEN** the save gets 409 with code `in_use` while the dump to A is running
- **AND** after that dump fails, removing A succeeds, the backups that were only in A leave the list, and the next dump is written to B

#### Scenario: The primary storage returns after a long failure

- **WHEN** the primary storage A stays unavailable over three scheduled runs, the three scheduled dumps fail, the config has the `BACKUP_FAILED` trigger enabled and the database has a notifier, and then A is available again
- **THEN** each failed dump produced a failed-backup notification that names A, as "A failed backup names the storage" in `storage-write-incidents` requires
- **AND** the next dump is written to A and completes, and its copy in B becomes `STORED`

#### Scenario: Both storages are unavailable

- **WHEN** the list A, B has a backup stored only in A with a `PENDING` copy in B, then A and B become unavailable, B returns first, and A returns later
- **THEN** while A is unavailable, dumps fail, and this backup's copy in B stays `FAILING` even after B returns, because there is nothing to read it from
- **AND** after A returns, this backup's copy in B becomes `STORED`, the next dump completes in A, and its copy in B also becomes `STORED`

#### Scenario: The copy's source fails mid-copy

- **WHEN** a backup is stored in A and B, its copy to C is read from A, and A fails mid-transfer and stays unavailable
- **THEN** the copy attempt to C fails, and the partially written file in C is deleted
- **AND** the next attempt opens the sources in list order, reads the backup from B because A does not open, and stores the copy in C

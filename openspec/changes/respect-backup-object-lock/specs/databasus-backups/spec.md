# Spec Delta

## MODIFIED Requirements

### Requirement: Retention and restart preserve usable copies and truthful history

History SHALL show the source version, the snapshot time, the overall result and, for each destination, the last successful copy and the sanitized error. After a restart, interrupted operations stop appearing to be running. Retention SHALL delete only expired Databasus backup objects of this installation, separately in each current destination. In each destination it keeps the newest successful copy until a newer one appears there. Retention SHALL NOT delete backups of user databases. When a storage stops being a destination, the archives in it SHALL remain untouched, including when the storage itself is deleted. Copies in an existing storage that stopped being a destination remain available for download. After a storage is deleted, its history entries SHALL be shown as unavailable rather than as available copies.

Each destination SHALL also preserve the entries and download actions of expired protected or unverified copies until `backup-deletion-protection` permits cleanup. Downloads require a readable destination. Eligibility SHALL be independent for every archive in the destination and across destinations.

#### Scenario: A failed run follows an older successful copy

- **WHEN** the newest successful copy in a destination is older than the retention period, and newer deliveries fail
- **THEN** retention keeps this copy, and the interface continues to show the failure and the age of the copy

#### Scenario: Databasus stops during an upload

- **WHEN** the application restarts after an unfinished upload
- **THEN** this upload is not shown as successful, and its unfinished objects remain in managed cleanup

#### Scenario: An excluded storage keeps its archives

- **WHEN** root admin excludes a storage that holds Databasus backup copies
- **THEN** retention no longer touches these copies, and they stay in the storage and available for download

#### Scenario: A destination storage is deleted

- **WHEN** a user deletes one of several destination storages
- **THEN** the Databasus archives stay in its bucket or folder, and the history entries about copies in it are shown as unavailable

#### Scenario: A protected archive has a newer replacement

- **WHEN** an expired archive has a newer successful replacement in two destinations but remains locked in one
- **THEN** only the unlocked expired copy is removed and both newest copies stay available

#### Scenario: The destination is offline

- **WHEN** inspection of an expired archive with a newer replacement fails
- **THEN** the archive and download action remain listed even though downloading can fail
- **AND** a later successful check confirming no protection permits cleanup

#### Scenario: Three archives in one destination

- **WHEN** one expired archive is held, another expired archive is unprotected and a newer successful copy exists
- **THEN** only the unprotected expired archive is removed and both remaining archives retain their download actions
- **AND** both downloads succeed when their current archive objects are readable

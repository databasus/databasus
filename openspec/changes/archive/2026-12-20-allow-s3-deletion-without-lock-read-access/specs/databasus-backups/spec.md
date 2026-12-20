# Spec Delta

## MODIFIED Requirements

### Requirement: Retention and restart preserve usable copies and truthful history

History SHALL show the source version, the snapshot time, the overall result and, for each destination, the last successful copy and the sanitized error. After a restart, interrupted operations stop appearing to be running. Retention SHALL delete only expired Databasus backup objects of this installation, separately in each current destination. In each destination it keeps the newest successful copy until a newer one appears there. Retention SHALL NOT delete backups of user databases. When a storage stops being a destination, the archives in it SHALL remain untouched, including when the storage itself is deleted. Copies in an existing storage that stopped being a destination remain available for download. After a storage is deleted, its history entries SHALL be shown as unavailable rather than as available copies.

Each destination SHALL also preserve the entries and download actions of expired copies whose protection is confirmed or unresolved under `backup-deletion-protection`. Downloads require a readable destination. Eligibility SHALL be independent for every archive in the destination and across destinations.

#### Scenario: A failed run follows an older successful copy

- **WHEN** the newest successful copy in a destination is older than the retention period, and newer deliveries fail
- **THEN** retention keeps this copy, and the interface continues to show the failure and the age of the copy

#### Scenario: Databasus stops during an upload

- **WHEN** the application restarts after an unfinished upload
- **THEN** this upload is not shown as successful, and its unfinished objects remain in managed cleanup

#### Scenario: An excluded storage keeps its archives

- **WHEN** root admin excludes a storage that holds Databasus backup copies
- **THEN** retention no longer touches these copies, and they stay in the storage and available for download

#### Scenario: A destination changes during inspection

- **WHEN** root admin excludes a destination while retention checks an expired archive, even if the destination is added again before the check finishes
- **THEN** that pass leaves the archive available for download and queues no deletion

#### Scenario: The administrator extends retention during inspection

- **WHEN** an archive expires under a one-day policy and the administrator extends retention to 30 days during inspection
- **THEN** a three-day-old copy stays downloadable and no deletion is queued for it

#### Scenario: A destination storage is deleted

- **WHEN** a user deletes one of several destination storages
- **THEN** the Databasus archives stay in its bucket or folder, and the history entries about copies in it are shown as unavailable

#### Scenario: Storage deletion wins a race with retention

- **WHEN** storage deletion locks one of two destinations before retention can remove expired copies there
- **THEN** both operations finish, the removed storage keeps its archives and retention can expire eligible copies in the other storage

#### Scenario: A protected archive has a newer replacement

- **WHEN** an expired archive has a newer successful replacement in two destinations and inspection confirms a lock in one and clears the other
- **THEN** only the unlocked expired copy is removed and both newest copies stay available

#### Scenario: The destination is offline

- **WHEN** inspection of an expired archive with a newer replacement remains unresolved because the destination is offline
- **THEN** the archive and download action remain listed even though downloading can fail
- **AND** a later successful check confirming no protection permits cleanup

#### Scenario: Three archives in one destination

- **WHEN** inspection confirms a hold on one expired archive, clears another expired archive and finds a newer successful copy
- **THEN** only the unprotected expired archive is removed and both remaining archives retain their download actions
- **AND** both downloads succeed when their current archive objects are readable

#### Scenario: An expired ordinary archive has restricted policy reads

- **WHEN** a destination has a newer successful copy and only the restricted policy reads permitted by `storage-file-cleanup` fail for an otherwise eligible expired copy
- **THEN** retention removes the expired copy's download action and queues its file for cleanup even if an external hold is hidden
- **AND** the newest copy remains downloadable and other destinations retain their independent eligibility checks

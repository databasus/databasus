# Spec Delta

## MODIFIED Requirements

### Requirement: A storage switch warns about deletion and exposes its cleanup outcome

Before confirming a workspace transfer that switches storage, the interface SHALL explain that backups kept only in the previous storages become unavailable, old files are queued for deletion, the new storage becomes active immediately and cleanup runs in the background. It SHALL NOT describe this as copying or migrating the old backups. It SHALL warn that unreachable storage delays cleanup and explicitly deleting that storage abandons remaining cleanup. The interface SHALL confirm removing a storage from a logical config's list under the rules of `backup-copies`, and from a physical config's list under the rules of `physical-backup-copies`.

After the change, the selected database's Storage section SHALL show only its currently visible outstanding cleanup, with remaining-file counts and a retry warning while files cannot yet be removed. The notice SHALL disappear when there are no outstanding files in that authorized scope. There SHALL be no empty history, completed-switch history or workspace-level cleanup banner. Missing files SHALL count as removed only after confirmed absence; explicit abandonment SHALL NOT be presented as a saved successful cleanup result.

A reload SHALL recover current cleanup. A failed status read SHALL preserve the last known notice, provide a read retry and SHALL NOT resubmit the configuration change or transfer. Further switches SHALL NOT make earlier queued files address a newer storage, and an old writer's later file SHALL still be queued even if it increases the outstanding count. No fixed total or per-switch percentage SHALL be promised.

When a switch, list change or workspace transfer drops potentially protected copies, the confirmation SHALL explain that removed copies immediately leave Databasus, retained completed backups remain available, and protected files can continue to incur charges until cleanup succeeds. Object Lock alone SHALL NOT block the change. The confirmation SHALL name affected destinations the member may see. The removal estimate SHALL derive `affectedStorageIds` and `hasCopiesToRemove` from the complete removal plan. IDs SHALL include every authorized destination losing stored copies, including retained destinations losing descendants of a removed physical backup. Confirmation SHALL distinguish these losses from completed backups that survive. The estimate SHALL set `hasCopiesToRemove` when the assignment drops stored copies even if it loses no whole backup or WAL segment. For a physical database the interface SHALL determine dropped destinations and request the removal estimate for potential removals even when the completed backup count is zero. Stored WAL and timeline history copies SHALL count. The estimate SHALL identify authorized destinations retaining completed backup copies after all cascades in `retainedBackupStorageIds`. Deferred work SHALL count as outstanding under existing access rules.

#### Scenario: User confirms a switch

- **WHEN** a user transfers a database with a storage change
- **THEN** the deletion warning appears before submission, and the new storage becomes active after commit
- **AND** any visible outstanding cleanup appears beside Storage when that database's settings are shown

#### Scenario: A logical storage is removed from the list

- **WHEN** a user removes a storage from a logical config's list
- **THEN** the interface shows the removal confirmation from `backup-copies`, and after commit the cleanup of that storage's files is visible beside Storage

#### Scenario: A physical storage is removed from the list

- **WHEN** a user removes storage B from a physical config's list while every artifact is also kept in A
- **THEN** the interface shows the removal confirmation without losses, and after commit the cleanup of B's files is visible beside Storage

#### Scenario: Cleanup completes

- **WHEN** the worker confirms absence for every outstanding file in the visible scope
- **THEN** its current count becomes zero and the notice disappears without creating a completed-history entry

#### Scenario: Cleanup gives up

- **WHEN** old storage remains unavailable through five failures or longer than 24 hours
- **THEN** outstanding files remain queued, the notice identifies delayed cleanup and retries continue with backoff

#### Scenario: Page is reloaded

- **WHEN** a user reloads database settings during cleanup
- **THEN** the current outstanding count is read again and the notice resumes beside Storage

#### Scenario: A status request fails

- **WHEN** a background status read fails while the cleanup notice is visible
- **THEN** the last known count remains with a read-retry action, without claiming completion or resubmitting a change

#### Scenario: Switch with no old artifacts

- **WHEN** a storage change creates no outstanding file work and no earlier files remain outstanding in the authorized database/workspace scope
- **THEN** its acknowledgement contains no switch resource and the Storage section shows no cleanup notice

#### Scenario: A later switch adds no files while earlier cleanup is pending

- **WHEN** A-to-B cleanup remains outstanding in the authorized database/workspace scope and a later B-to-C change adds no file work
- **THEN** the acknowledgement includes the aggregate outstanding count and the earlier cleanup notice remains visible beside Storage
- **AND** the notice disappears only after that authorized scope has no outstanding files

#### Scenario: Two changes overlap

- **WHEN** a database changes from A to B and then to C while files remain queued in A
- **THEN** each file is still deleted only from its actual original storage, and the interface exposes current outstanding work rather than separate switch histories

#### Scenario: A database is deleted during cleanup

- **WHEN** a database is deleted with files still queued against a surviving storage
- **THEN** their cleanup continues independently of the deleted database and there is no database switch history to retain

#### Scenario: A protected secondary copy leaves the list

- **WHEN** a member removes one destination and a stored copy survives elsewhere
- **THEN** the warning identifies the lost copy without claiming loss of the backup
- **AND** saving does not wait for the provider and queues cleanup at the removed destination

#### Scenario: An assignment preserves all copies

- **WHEN** a configuration change leaves every copy in place
- **THEN** it adds no protection-related removal warning or cleanup request

#### Scenario: Assign only B after clearing A and B

- **WHEN** clearing the list preserved copies at A and B and assigning only B drops a protected copy at A
- **THEN** the estimate reports `hasCopiesToRemove=true` despite zero lost backups and segments
- **AND** the interface warns of lost access to A and continuing charges before saving

#### Scenario: A retained destination loses a dependent incremental

- **WHEN** A contains a full and incrementals 1, 2 and 3, B contains all except 2, both are visible and the member removes A
- **THEN** the estimate reports `hasCopiesToRemove=true` and both A and B in `affectedStorageIds`
- **AND** only B is in `retainedBackupStorageIds`. The warning distinguishes lost dependent copies in B from the backups kept there
- **AND** after saving, B loses incremental 3 and keeps the full and incremental 1

#### Scenario: Only one candidate loses copies

- **WHEN** A and B have copies after clearing the list, C is unused, all three are visible and the member assigns B alone
- **THEN** the estimate reports `hasCopiesToRemove=true` and `affectedStorageIds` contains only A
- **AND** the warning names A as losing copies and omits C

#### Scenario: Reassign both destinations

- **WHEN** A and B are the only workspace storages and both are reassigned
- **THEN** no candidate remains and the editor saves without requesting an estimate or showing a warning

#### Scenario: The unused destination has no copies

- **WHEN** a third workspace storage C holds no copies and the user reassigns only A and B
- **THEN** the estimate for C reports `hasCopiesToRemove=false` and the interface adds no removal warning

#### Scenario: Removal estimate fails

- **WHEN** the estimate fails during reassignment
- **THEN** the editor reports the error and sends no save request
- **AND** the copies and cleanup queue remain unchanged

#### Scenario: Only WAL or timeline history remains

- **WHEN** a physical database has zero completed backups, clearing A and B kept protected WAL or timeline history copies at both destinations, and the member assigns B alone
- **THEN** the interface obtains the estimate despite the zero count and warns before losing A's copies even with no lost segments
- **AND** the warning explains possible continuing charges without claiming that a completed backup remains available
- **AND** cancellation preserves both destinations' copies and creates no cleanup request

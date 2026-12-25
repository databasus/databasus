# backup-storage-assignment Specification

## Purpose
Defines which storage a restore reads a backup from, what happens to existing backups when a backup configuration moves to another storage, and that saving a backup configuration never changes the storages themselves.

## Requirements

### Requirement: A restore reads the first stored copy of a backup

A restore of a logical backup SHALL read it from the copy that the read rule of `backup-copies` selects: the first stored copy in the order of the current list, then the other stored copies. A restore of a physical backup SHALL read each artifact by the read rule of `physical-backup-copies`, which has the same order. In both cases the copy's storage SHALL NOT need to remain in the current configuration.

#### Scenario: The configuration names another storage

- **WHEN** a user restores a logical backup stored in storages A and B, and the database's config list has been reordered to B, A
- **THEN** the restore reads the backup from B and completes

#### Scenario: The configuration names no storage

- **WHEN** a user restores a logical backup, and the storage list of the database's config is empty
- **THEN** the restore reads the backup from its stored copy and completes

#### Scenario: A physical restore reads the next copy

- **WHEN** a user downloads the restore set of a physical database whose FULL and WAL are kept in A and B, and A does not respond
- **THEN** the restore set is assembled from the copies in B and restores the database to the target

### Requirement: Removing a storage from a physical backup configuration deletes the artifacts only it holds

When a user removes storages from a physical config's list or replaces the list, including through a transfer to another workspace, four things SHALL commit together. They are the new list, the removal of the copies in the removed storages, the removal of the artifacts left without a stored copy together with the incremental backups built on a removed backup, and durable requests to delete their files. Every other artifact that still has a stored copy SHALL stay, and the chains built from them SHALL continue without a new FULL. The removal SHALL follow the chain rules:

- a FULL without a stored copy SHALL leave the backup list together with every incremental backup built on it;
- an incremental backup without a stored copy SHALL leave together with every incremental backup built on it, while the FULL and the earlier incremental backups stay, and the next incremental backup SHALL continue the chain from the newest remaining backup;
- a WAL segment without a stored copy SHALL leave and become a WAL gap;
- a timeline history without a stored copy SHALL leave and be published again, as `physical-backup-copies` describes;
- a WAL segment or timeline history that still has a stored copy SHALL stay, even when only the removed chain needed it. Retention SHALL later delete it under the rules of `physical-backups/wal-retention`, when no kept backup needs it.

Clearing the list SHALL preserve every artifact and every copy. Assigning a non-empty list when the config names no storage but retains history SHALL follow the same atomic rules, and it SHALL treat as removed every storage that holds copies but is not in the new list. It SHALL NOT make retained full or incremental backups, WAL or timeline history eligible to continue a chain. The next backup SHALL be a new FULL, while the retained backups stay restorable. Deletion requests SHALL identify each copy's actual storage, even when the config no longer names it. An initial assignment with no retained history SHALL remain an ordinary config save without new cleanup work.

The change SHALL NOT contact the removed storages or wait for remote deletion. A database error before commit SHALL leave the previous config, catalog and deletion obligations unchanged. After commit the new list SHALL stay active, even if remote cleanup fails. A configuration save SHALL return 200 with the saved configuration and current cleanup counts; a workspace transfer SHALL return 204 after commit.

A removal that deletes copies SHALL get 409 with code `in_use` and change nothing while a restore set of the database is being downloaded. A download SHALL count as running from the start of its stream, when the restore set is selected, until the end of the stream: success, error or client disconnect. An issued restore token whose stream has not started yet SHALL NOT count, and its stream SHALL select the restore set from the catalog as it is when the stream starts. A physical backup or WAL streamer that writes to a removed storage SHALL stop after commit and SHALL NOT publish its result. Adding storages and changing their order SHALL NOT stop running FULL and INCR backups. Adding a storage, and a reordering that keeps the primary storage, SHALL NOT stop the WAL streamer either. When the primary storage changes, expected WAL streaming SHALL restart for the new primary storage without losing the local queue, as "Changing the primary storage continues the chain" in `physical-backup-copies` requires. When backups are enabled and the change leaves no chain that can be continued, or the list is assigned after being cleared, the next physical backup SHALL be a new FULL in the primary storage, without waiting for the previous FULL schedule or for cleanup. A disabled backup configuration SHALL stay disabled. Its first backup after being enabled SHALL be a new FULL in the primary storage if such a change happened while it was disabled. Such a change SHALL reset the physical backup history whether or not backups are enabled.

#### Scenario: Chain on the old storage

- **WHEN** a database has full and incremental backups and WAL kept only in storage A, and the user replaces its physical configuration's list with storage B
- **THEN** the configuration save response is 200 with the saved configuration, the config names B, and the old backups are absent from the list
- **AND** old files are queued for deletion from A, and the next enabled backup is a new FULL in B

#### Scenario: Old storage is unreachable

- **WHEN** the user replaces unreachable storage A with reachable storage B
- **THEN** the change is accepted without waiting for A, and backups can start in B
- **AND** the old files stay queued and retry until confirmed absent or the source storage is explicitly deleted with abandonment

#### Scenario: Physical storage is reassigned after being cleared

- **WHEN** a physical configuration used A, now names no storage, retains full and incremental backups and WAL in A, and is assigned B
- **THEN** B, removal of the history kept only in A and durable deletion requests against A commit together, and the configuration save response is 200 with the saved configuration
- **AND** the next enabled backup is a new FULL in B, and expected WAL streaming restarts for B without waiting for cleanup of A

#### Scenario: The same storage is assigned again after being cleared

- **WHEN** a physical configuration used A, the user cleared its list, and later assigned A again
- **THEN** the backups kept in A stay in the backup list and stay restorable
- **AND** the next enabled backup is a new FULL in A, and no incremental backup continues the old chain

#### Scenario: One of two storages is assigned after the list is cleared

- **WHEN** a physical configuration used A and B, the user cleared its list, and later assigned B
- **THEN** the copies in A are removed and queued for deletion, the artifacts kept in B stay, and the next enabled backup is a new FULL in B

#### Scenario: Physical reassignment cannot persist cleanup

- **WHEN** a physical configuration names no storage but retains history in A, and assigning B fails to persist the required cleanup
- **THEN** the configuration still names no storage and the old history remains, without creating deletion obligations or canceling old work

#### Scenario: Initial physical assignment has no history

- **WHEN** a physical configuration names no storage, has no retained history and is first assigned B through a config save
- **THEN** the response is 200 with the config, B is assigned and no new cleanup work is created

#### Scenario: Retry after a failed removal

- **WHEN** persisting the change or any required deletion obligation fails
- **THEN** the request fails and the previous config, backup catalog and cleanup state are unchanged
- **AND** submitting the change again retries the atomic change rather than repairing a partially committed config

#### Scenario: Full backup running during the change

- **WHEN** a full backup writes into the primary storage A while the list is replaced with B
- **THEN** the old backup stops after commit and cannot reappear as a completed backup
- **AND** the new FULL waits only for old execution to drain, not for deleting A's files

#### Scenario: WAL streaming continues on the new storage

- **WHEN** the configuration expects WAL streaming, and the list is replaced from A to B
- **THEN** the old streamer stops, and subsequent accepted WAL uploads are committed in B
- **AND** a late upload by the old streamer cannot bring entries in A back into the catalog

#### Scenario: A running old FULL is removed while a target FULL survives

- **WHEN** the list is A, B. An older completed FULL F1, and the WAL and timeline history up to the completed FULL F2, are kept only in A. F2 is kept in B, and its copy in A is still pending. The WAL boundary segment of F2, the WAL after it and its timeline history are kept in A and B. A new FULL writes to A, and the list is replaced with B
- **THEN** F1, and the WAL and timeline history kept only in A, leave the catalog, and the files of every copy in A, including the pending copy of F2, are queued for deletion
- **AND** the running FULL stops after commit and never appears as completed
- **AND** F2, its WAL boundary segment, the WAL after it and its timeline history stay with their copies in B

#### Scenario: The storage does not change

- **WHEN** a user saves a physical backup configuration with the same list it already had
- **THEN** no backup is removed and no new cleanup work is created

#### Scenario: Backups remain disabled

- **WHEN** the storage list of a disabled physical backup configuration changes
- **THEN** the new list is saved and cleanup is accepted without enabling or starting backups

#### Scenario: Backups are enabled after a switch

- **WHEN** a physical backup configuration was disabled when its list was replaced with a storage without an available chain, and it is later enabled
- **THEN** its first backup is a new FULL in the primary storage, regardless of the old chain or its previous schedule

#### Scenario: A switch rolls back during an active physical backup

- **WHEN** a physical backup or WAL stream is running and persisting its list change fails
- **THEN** the old configuration and catalog remain, and the failed change does not cancel the active work

#### Scenario: A synced secondary storage is removed

- **WHEN** every artifact is kept in the primary storage A and in the secondary storage B, and the user removes B from the list
- **THEN** the backup catalog does not change except for the copies in B, the running backup and the WAL streamer keep working, and the files of the copies in B are queued for deletion

#### Scenario: The primary storage is removed while the chain is synced

- **WHEN** FULL, incremental backups and WAL are kept in A and B, and the user removes the primary storage A
- **THEN** B becomes the primary storage, and the chain stays in the backup list
- **AND** the next scheduled incremental backup continues this chain and is committed in B

#### Scenario: A middle incremental backup loses its only copy

- **WHEN** the FULL and incremental backups 1, 2 and 3 are kept in A, B holds all of them except incremental backup 2, and the user removes A from the list
- **THEN** the backup list shows the FULL and incremental backup 1, incremental backups 2 and 3 leave it, and their files in A are queued for deletion
- **AND** the next scheduled incremental backup continues the chain from incremental backup 1 and is committed in B

#### Scenario: WAL is kept only in the removed storage

- **WHEN** the primary storage A is removed while its last ten WAL segments are not yet stored in B
- **THEN** these segments leave the catalog and form a WAL gap, and restore targets after the gap are unreachable until the next FULL or incremental backup covers it

#### Scenario: A restore set is being downloaded

- **WHEN** a restore set of the database is being downloaded, and the user removes B, which holds copies
- **THEN** the response is 409 with code `in_use`, and the list does not change

#### Scenario: A download starts while a removal is being saved

- **WHEN** a restore set stream of the database starts at the same moment as a save that removes B with copies
- **THEN** either the save answers 409 with code `in_use` and the stream completes with the set it selected, or the save answers 200 and the stream's restore set holds no artifact whose last stored copy was in B

#### Scenario: An issued token does not block the removal

- **WHEN** a restore token of the database has been issued but its stream has not started yet, and the user removes B, which holds copies
- **THEN** the save answers 200, and the stream that starts later selects the restore set from the catalog after the removal

#### Scenario: A removal leaves no chain while backups are disabled

- **WHEN** a physical configuration with disabled backups has the list A, B, its only chain is kept only in B, the user removes B, and later enables backups
- **THEN** the first backup after enabling is a new FULL in A, and no incremental backup continues the removed chain

### Requirement: Saving a backup configuration never creates or changes a storage

Saving a logical or physical backup configuration SHALL NOT create a storage or change any field of an existing storage. A configuration SHALL refer only to identifiers of existing storages in the database's workspace, given as an ordered list that may be empty. A storage SHALL appear in a physical config's list at most once; a repeat SHALL get 400 with code invalid_request and leave the config unchanged. Storage fields beside an identifier SHALL be ignored. A storage SHALL change only through its own endpoints and access checks. This is a security rule: changing a backup configuration SHALL NOT bypass permission checks for editing storage settings or credentials.

If any identifier does not exist or belongs to another workspace, saving SHALL get 400 with code invalid_request and SHALL leave the configuration unchanged. This check SHALL hold against a concurrent transfer: either saving succeeds and the storage transfer gets 409 with code in_use, or transfer succeeds and saving gets 400 with code invalid_request without a config change.

Every successful save, including a list change or reassignment with retained history, SHALL answer 200 with the saved config and its current cleanup counts. Clearing the list SHALL preserve the retained catalog and SHALL NOT itself enqueue that catalog for deletion. Initial assignment without retained history SHALL create no new cleanup work. These acknowledgements SHALL NOT change storage ownership, secret preservation or concurrent-transfer guarantees.

#### Scenario: The request names an existing storage

- **WHEN** a user saves a config whose list contains a storage of the database's workspace
- **THEN** the config names that storage and its settings, name and credentials stay unchanged
- **AND** the response is 200 with the acknowledged config, including for a list change or reassignment with retained history

#### Scenario: The request carries changed storage fields

- **WHEN** a user saves a config with an existing storage identifier and extra fields changing that storage's name or credentials
- **THEN** the extra fields are ignored and the storage retains its name and credentials
- **AND** the response is 200 with the config, including for a list change or reassignment with retained history

#### Scenario: The request carries a storage without an identifier

- **WHEN** a user saves a config where an element of the storage list is a storage object without an identifier
- **THEN** the response is 400 with code invalid_request, and no storage is created

#### Scenario: Clearing storage preserves history until reassignment

- **WHEN** a user clears the storage list while the database has backups in A
- **THEN** the response is 200 with a config with an empty list, the backup history remains and no new cleanup work is created
- **AND** if A is later assigned again, the backups stored in A stay in the list; if another list is assigned, copies outside it are removed under the rules of `backup-copies` for a logical config and under the rules of "Removing a storage from a physical backup configuration deletes the artifacts only it holds" for a physical config

#### Scenario: The request carries an unknown storage

- **WHEN** a user saves a config with an identifier that no storage has
- **THEN** the response is 400 with code invalid_request, the config is unchanged and no storage is created

#### Scenario: The request names a storage of another workspace

- **WHEN** a user saves a config whose list contains a storage of another workspace
- **THEN** the response is 400 with code invalid_request and the config retains its previous list

#### Scenario: A physical configuration names two storages

- **WHEN** a user saves a physical config with storages A and B
- **THEN** the response is 200 with a config whose list is A, B, and A is the primary storage

#### Scenario: A physical configuration repeats a storage

- **WHEN** a user saves a physical config that names storage A twice
- **THEN** the response is 400 with code invalid_request, and the config is unchanged

#### Scenario: A save races a transfer of its storage

- **WHEN** a user saves a config with storage S in its list while another request transfers S to another workspace
- **THEN** exactly one succeeds: either the save answers 200, the transfer answers 409 with code in_use and S stays in the database's workspace; or transfer answers 204 and saving answers 400 with code invalid_request, leaving the previous config

#### Scenario: A database transfer commits before a configuration save

- **WHEN** a database transfer commits while a config save waits for its database and config locks
- **THEN** the save checks access and the ownership of its storages against the database's workspace read under those locks
- **AND** a former-workspace storage or a caller without access to the current workspace is refused without changing deletion obligations
- **AND** new cleanup is attributed to the database and the workspace authorized for that committed change

### Requirement: A storage switch warns about deletion and exposes its cleanup outcome

Before confirming a workspace transfer that switches storage, the interface SHALL explain that backups kept only in the previous storages become unavailable, old files are queued for deletion, the new storage becomes active immediately and cleanup runs in the background. It SHALL NOT describe this as copying or migrating the old backups. It SHALL warn that unreachable storage delays cleanup and explicitly deleting that storage abandons remaining cleanup. The interface SHALL confirm removing a storage from a logical config's list under the rules of `backup-copies`, and from a physical config's list under the rules of `physical-backup-copies`.

After the change, the selected database's Storage section SHALL show only its currently visible outstanding cleanup, with remaining-file counts and a retry warning while files cannot yet be removed. The notice SHALL disappear when there are no outstanding files in that authorized scope. There SHALL be no empty history, completed-switch history or workspace-level cleanup banner. Missing files SHALL count as removed only after confirmed absence; explicit abandonment SHALL NOT be presented as a saved successful cleanup result.

A reload SHALL recover current cleanup. A failed status read SHALL preserve the last known notice, provide a read retry and SHALL NOT resubmit the configuration change or transfer. Further switches SHALL NOT make earlier queued files address a newer storage, and an old writer's later file SHALL still be queued even if it increases the outstanding count. No fixed total or per-switch percentage SHALL be promised.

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

### Requirement: A finished physical backup that lost its storage is not published

A physical backup whose execution succeeds after its storage left the config's list, after the list was cleared or after the physical backup history was reset SHALL NOT be recorded as completed, and its database's last backup time SHALL NOT move. Its files SHALL be handed to the deletion of stored files, and it SHALL NOT send a success or a failure notification, whatever state its record is in. A record the list change has already removed SHALL stay removed, and a record it has already ended SHALL keep its status and fail message. A record still running SHALL end as cancelled when the list change's stop reaches it, as for a backup the change stopped earlier. A running incremental backup whose parent a storage removal deletes SHALL leave the backup list together with its parent, because its record cannot outlive the parent's, and SHALL NOT be published. Adding or reordering other storages of the list SHALL NOT affect publication. Removing other storages SHALL NOT affect it unless the removal deletes the backup's parent or resets the physical backup history.

#### Scenario: Execution finishes just before the stop reaches the backup

- **WHEN** a physical backup still recorded as running finishes its execution after the database's storage list was cleared and before the stop is recorded
- **THEN** the backup is not recorded as completed, its files are requested for deletion, the last backup time does not move and no notification is sent
- **AND** once the stop is recorded the backup is listed as cancelled

#### Scenario: The storage change already removed the backup

- **WHEN** a physical backup finishes its execution after a list change removed its record
- **THEN** no record of the backup returns to the list, its files are requested for deletion and no notification is sent

#### Scenario: The storage change already ended the backup

- **WHEN** a physical backup finishes its execution after the list change recorded it as cancelled
- **THEN** it stays cancelled with its fail message unchanged, its files are requested for deletion and no notification is sent

#### Scenario: A removal takes the parent of a running incremental backup

- **WHEN** the list is A, B, an incremental backup writes to A, its parent incremental backup is kept only in B, and the user removes B
- **THEN** the save answers 200, the parent and every incremental backup built on it, the running one included, leave the backup list, and the running incremental backup is never shown as completed
- **AND** its files are requested for deletion, no notification is sent, and the next incremental backup continues the chain from the newest remaining backup

#### Scenario: The history is reset during a backup

- **WHEN** the list is A, B, a FULL writes to A, the only chain is kept only in B, and the user removes B
- **THEN** the FULL is shown as cancelled and never as completed, its files are requested for deletion, and the next enabled backup is a new FULL in A

#### Scenario: The list is reordered during a backup

- **WHEN** a physical backup writes to A, and the list A, B becomes B, A
- **THEN** the backup is published as completed in A, and its copy in B is queued

### Requirement: Current cleanup counts obey database and workspace access

Reading current cleanup SHALL require user authentication under `api-http-server` and permission to view the database's current workspace. An instance administrator SHALL retain existing workspace-access privileges. A non-admin outside the workspace SHALL receive 404 with code `not_found`; an unauthenticated request SHALL receive 401 with code `unauthenticated`.

Counts SHALL include only that database's obligations attributed to its current workspace. Later transfer SHALL NOT move earlier cleanup attribution or reveal previous-workspace cleanup to new viewers. Responses SHALL contain aggregate pending and failed-file counts only, without provider errors, file names, credentials, signed addresses or inaccessible storage identities. Duplicate deletion requests SHALL NOT move a file's original attribution to a later workspace. Source-storage deletion SHALL continue to follow that storage's own editing permissions.

#### Scenario: Member of another workspace

- **WHEN** a non-admin with no membership in the database's current workspace requests its cleanup counts
- **THEN** the response is 404 with code `not_found` and no counts are exposed

#### Scenario: Listing by storage does not grant database access

- **WHEN** a non-admin can view a storage but cannot view the current workspace of a listed database
- **THEN** listing configurations by that storage returns 404 with code `not_found` without exposing cleanup counts

#### Scenario: Instance admin without workspace membership

- **WHEN** an instance admin reads a database's configuration without workspace membership
- **THEN** its safe current cleanup counts are available under the existing administrator privileges

#### Scenario: No session

- **WHEN** a caller with neither a valid session nor a valid personal token reads cleanup counts
- **THEN** the response is 401 with code `unauthenticated`

#### Scenario: A database is transferred again

- **WHEN** a database with work attributed to workspace B moves later to workspace C
- **THEN** that earlier work continues without being exposed through C's configuration summary

#### Scenario: A later request repeats an earlier file

- **WHEN** a new workspace's change requests deletion of a file already attributed to an earlier workspace
- **THEN** the same obligation is retained without moving its original attribution or revealing it to the new scope

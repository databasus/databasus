# Spec Delta

## MODIFIED Requirements

### Requirement: A restore reads the backup from the storage it was written to

A restore of a logical backup SHALL read it from the copy that the read rule of `backup-copies` selects: the first stored copy in the order of the current list, then the other stored copies. A restore of a physical backup SHALL read it from the storage recorded with that backup. In both cases the backup's storage SHALL NOT need to remain in the current configuration.

#### Scenario: The configuration names another storage

- **WHEN** a user restores a logical backup stored in storages A and B, and the database's config list has been reordered to B, A
- **THEN** the restore reads the backup from B and completes

#### Scenario: The configuration names no storage

- **WHEN** a user restores a logical backup, and the storage list of the database's config is empty
- **THEN** the restore reads the backup from its stored copy and completes

### Requirement: Saving a backup configuration never creates or changes a storage

Saving a logical or physical backup configuration SHALL NOT create a storage or change any field of an existing storage. A configuration SHALL refer only to identifiers of existing storages in the database's workspace, given as a list that may be empty. A physical configuration SHALL accept at most one storage; a longer list SHALL get 400 with code invalid_request without a config change. Storage fields beside an identifier SHALL be ignored. A storage SHALL change only through its own endpoints and access checks. This is a security rule: changing a backup configuration SHALL NOT bypass permission checks for editing storage settings or credentials.

If any identifier does not exist or belongs to another workspace, saving SHALL get 400 with code invalid_request and SHALL leave the configuration unchanged. This check SHALL hold against a concurrent transfer: either saving succeeds and the storage transfer gets 409 with code in_use, or transfer succeeds and saving gets 400 with code invalid_request without a config change.

Every successful save, including a switch or reassignment with retained history, SHALL answer 200 with the saved config and its current cleanup counts. Clearing the list SHALL preserve the retained catalog and SHALL NOT itself enqueue that catalog for deletion. Initial assignment without retained history SHALL create no new cleanup work. These acknowledgements SHALL NOT change storage ownership, secret preservation or concurrent-transfer guarantees.

#### Scenario: The request names an existing storage

- **WHEN** a user saves a config whose list contains a storage of the database's workspace
- **THEN** the config names that storage and its settings, name and credentials stay unchanged
- **AND** the response is 200 with the acknowledged config, including for a switch or reassignment with retained history

#### Scenario: The request carries changed storage fields

- **WHEN** a user saves a config with an existing storage identifier and extra fields changing that storage's name or credentials
- **THEN** the extra fields are ignored and the storage retains its name and credentials
- **AND** the response is 200 with the config, including for a switch or reassignment with retained history

#### Scenario: The request carries a storage without an identifier

- **WHEN** a user saves a config where an element of the storage list is a storage object without an identifier
- **THEN** the response is 400 with code invalid_request, and no storage is created

#### Scenario: Clearing storage preserves history until reassignment

- **WHEN** a user clears the storage list while the database has backups in A
- **THEN** the response is 200 with a config with an empty list, the backup history remains and no new cleanup work is created
- **AND** if A is later assigned again, the backups stored in A stay in the list; if another list is assigned, copies outside it are removed under the rules of `backup-copies`, and a physical config follows the physical storage reassignment rules

#### Scenario: The request carries an unknown storage

- **WHEN** a user saves a config with an identifier that no storage has
- **THEN** the response is 400 with code invalid_request, the config is unchanged and no storage is created

#### Scenario: The request names a storage of another workspace

- **WHEN** a user saves a config whose list contains a storage of another workspace
- **THEN** the response is 400 with code invalid_request and the config retains its previous list

#### Scenario: A physical configuration names two storages

- **WHEN** a user saves a physical config with storages A and B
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

Before confirming a storage change in physical backup settings or a workspace transfer that switches storage, the interface SHALL explain that existing backups become unavailable, old files are queued for deletion, the new storage becomes active immediately and cleanup runs in the background. It SHALL NOT describe this as copying or migrating the old backups. It SHALL warn that unreachable storage delays cleanup and explicitly deleting that storage abandons remaining cleanup. The interface SHALL confirm removing a storage from a logical config's list under the rules of `backup-copies`.

After the change, the selected database's Storage section SHALL show only its currently visible outstanding cleanup, with remaining-file counts and a retry warning while files cannot yet be removed. The notice SHALL disappear when there are no outstanding files in that authorized scope. There SHALL be no empty history, completed-switch history or workspace-level cleanup banner. Missing files SHALL count as removed only after confirmed absence; explicit abandonment SHALL NOT be presented as a saved successful cleanup result.

A reload SHALL recover current cleanup. A failed status read SHALL preserve the last known notice, provide a read retry and SHALL NOT resubmit the configuration change or transfer. Further switches SHALL NOT make earlier queued files address a newer storage, and an old writer's later file SHALL still be queued even if it increases the outstanding count. No fixed total or per-switch percentage SHALL be promised.

#### Scenario: User confirms a switch

- **WHEN** a user chooses another storage in physical backup settings or a transfer
- **THEN** the deletion warning appears before submission, and the new storage becomes active after commit
- **AND** any visible outstanding cleanup appears beside Storage when that database's settings are shown

#### Scenario: A logical storage is removed from the list

- **WHEN** a user removes a storage from a logical config's list
- **THEN** the interface shows the removal confirmation from `backup-copies`, and after commit the cleanup of that storage's files is visible beside Storage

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

## REMOVED Requirements

### Requirement: Moving a logical backup configuration to another storage deletes its logical backups

**Reason**: A logical config now holds a list of storages. Changing the storage is a special case of changing the list: the previous storage is removed and the new one is added. What happens to copies, backups and running work is described by the `backup-copies` requirements "A storage removed from the list loses its copies", "Removing a storage from the list does not interrupt work that uses it" and "Clearing the list keeps the copies until the next assignment". The other guarantees of the removed requirement are described by the `backup-copies` requirement "Removing a storage does not wait for it and changes nothing when the write fails": the removal does not contact the old storage, a failure of remote cleanup after commit does not undo the save, and a failure to record the deletion obligations gives 500 with code `internal` and no changes. Initial assignment without history is described by the requirement "Saving a backup configuration never creates or changes a storage".

**Migration**: To move backups to a new storage without losing them, a user adds it to the list, waits until the existing backups are copied into it and only then removes the old storage. Replacing A with B in one save deletes the backups stored only in A, as before.

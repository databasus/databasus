## MODIFIED Requirements

### Requirement: A storage that backups use cannot be deleted

After the ordinary permission check, deletion SHALL first check whether it removes the last Databasus backup destination, and only then database-backup references and unfinished cleanup. For a workspace, `workspace_not_empty` comes before this check, as `workspace-deletion` describes. A deletion removes the last destination when there were destinations before it and the storage or workspace being deleted holds all of them. Such a deletion SHALL get 409 with code `databasus_backup_in_use` and change nothing, even if database backups also use the storage. If there are no destinations at all, this check does not stop the deletion.

After a refusal, the interface SHALL explain the reason. For a storage this means: a Databasus backup goes to it, there are no other destinations, and first another destination is needed or root admin must turn off Databasus backups to this storage. In every-storage mode, any new storage becomes another destination. For a workspace this means: its storages hold all Databasus backup destinations, and first root admin must turn off backups to them or add a destination outside this workspace. In both cases root admin gets a direct route to the Databasus backups section.

If the storage being deleted is one of several destinations, the deletion SHALL succeed under the ordinary permissions and with the ordinary deletion confirmation, without a separate confirmation about the Databasus backup and without root admin. The storage leaves the manual selection and the exclusions in the same transaction as the deletion. If the deletion is refused for another reason, the destinations and settings SHALL remain unchanged. When the deletion does not remove the last destination, references from a database backup config or a retained database backup SHALL give 409 with code `in_use`.

A deletion SHALL NOT remove the last destination that an already committed settings change or another deletion left. Root admin can still save settings that leave zero destinations: that stops protection under the rules of `databasus-backup-alerts`. Databasus archives in the deleted storage are not erased, and its entries in the Databasus backup history become unavailable. Deleting a storage without other references SHALL follow the cleanup confirmation rules of `storage-file-cleanup`: queued files require explicit abandonment of cleanup, and a successful deletion answers 204. Abandoning cleanup SHALL NOT override either the remaining references or the protection of the last destination.

#### Scenario: Storage used by a backup config

- **WHEN** a member deletes a storage that the backup config of a database of this workspace uses, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 409 with code `in_use`, the storage stays in the list and remains a destination if it was one

#### Scenario: Unused storage

- **WHEN** a member deletes a storage that nothing references, that has no files in the deletion queue, and this deletion does not remove the last Databasus backup destination
- **THEN** the response is 204, and the storage is no longer in the list

#### Scenario: Storage is deleted while Databasus backup has no destinations

- **WHEN** every-storage mode is off, the manual selection is empty, and a member deletes a storage that nothing references
- **THEN** the response is 204

#### Scenario: One of several Databasus backup destinations is deleted

- **WHEN** a workspace editor who is not root admin deletes a storage that is one of three Databasus backup destinations and is used by nothing else
- **THEN** the interface shows only the ordinary storage deletion confirmation, without a separate confirmation about the Databasus backup, the API answers 204, and the two other storages remain destinations
- **AND** the Databasus archives in the deleted storage are not erased

#### Scenario: Selected Databasus backup destination

- **WHEN** a user with edit permission deletes a storage that is the only Databasus backup destination
- **THEN** the response is 409 with code `databasus_backup_in_use`, nothing changes, and the interface explains that root admin must first turn off Databasus backups to this storage

#### Scenario: Databasus backup history remains after deselection

- **WHEN** root admin turned off Databasus backups to a storage, and later an editor deletes it with no other references and no cleanup queue
- **THEN** the deletion succeeds, Databasus backup objects are not erased automatically, and the Databasus backup history no longer offers this storage as accessible

#### Scenario: Excluded storage is deleted

- **WHEN** every-storage mode is on, and a user deletes an excluded storage that is used by nothing else
- **THEN** the response is 204, and the storage disappears from the exclusions

#### Scenario: Workspace holds every destination

- **WHEN** a user deletes a workspace whose storages hold all Databasus backup destinations
- **THEN** the response is 409 with code `databasus_backup_in_use`, and nothing changes
- **AND** the interface explains that this workspace's storages hold all Databasus backup destinations, and root admin gets a route to the Databasus backups section

#### Scenario: Storage has both database and Databasus backup uses

- **WHEN** an editor deletes the only Databasus backup destination, which has a database backup config, retained database backups and a cleanup queue
- **THEN** the response is 409 with code `databasus_backup_in_use` regardless of cleanup abandonment, and nothing changes
- **AND** after root admin turns off Databasus backups to this storage, another attempt gets `in_use` while the database-backup references remain

#### Scenario: Two last destinations are deleted at once

- **WHEN** the Databasus backup has two destinations, and two users delete both at the same time
- **THEN** one deletion succeeds, the other gets 409 with code `databasus_backup_in_use`, and one destination remains

#### Scenario: Deletion races destination selection

- **WHEN** there are two destinations, A and B, root admin saves an exclusion of A, and another user deletes B at the same time
- **THEN** if the save is committed first, the deletion of B gets 409 with code `databasus_backup_in_use`, and B remains the only destination
- **AND** if the deletion of B is committed first, the save of the exclusion of A succeeds, no destinations remain, and a stopped-protection incident opens immediately

### Requirement: Databasus backup selection does not elevate storage edit or transfer restrictions

Being a Databasus backup destination SHALL NOT change the ordinary permissions and checks for changing a storage's name, address or keys, or for transferring it between workspaces. A destination remains a reference to the same storage and follows a permitted transfer. Only root admin SHALL change the mode, the manual selection and the exclusions. An ordinary user affects the destinations only by creating and deleting storages under the ordinary permissions. A workspace editor SHALL NOT get access through the Databasus API to the full Databasus backup file or to the key. Choosing the membership of a shared workspace and the external storage account remains the owner's responsibility.

#### Scenario: Workspace editor changes a selected storage

- **WHEN** an ordinary workspace editor with the required permissions sends a valid change of a destination storage's settings
- **THEN** the change succeeds, and the next Databasus backup uses the current settings

#### Scenario: Workspace editor tries to change exclusions

- **WHEN** a workspace editor or an instance administrator who is not root admin sends a change of the Databasus backup mode, manual selection or exclusions
- **THEN** the response is 403 with code `permission_denied`, and the settings do not change

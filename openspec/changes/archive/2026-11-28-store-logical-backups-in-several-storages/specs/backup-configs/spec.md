# Spec Delta

## MODIFIED Requirements

### Requirement: Configs are listed per workspace or per storage

Listing configs SHALL take exactly one filter, a workspace or a storage, and SHALL return the saved configs of that workspace's databases or of the databases whose storage list contains that storage, ordered by database ID, in pages with a continuation cursor. A storage filter SHALL be answered as the storage's workspace is: 404 with code `not_found` for a user who is not a member of it. A request with both filters or neither SHALL get 400 with code `invalid_request`.

#### Scenario: The database list reads its configs once

- **WHEN** a member lists the configs of a workspace with three databases whose configs are saved
- **THEN** one response holds the three configs, each with its database ID and storage list

#### Scenario: Is a storage in use

- **WHEN** a member lists the configs that use a storage, with a limit of one, and that storage is second in one database's list
- **THEN** the response holds that database's config

### Requirement: A copy of a database gets the copy of its logical config

Copying a logical database whose config was saved SHALL save a copy of that config for the copy, in the copy's step, with the same values and the same storage list in the same order. Backups and their copies SHALL NOT be copied. A copy of a physical database SHALL start without a saved config and read as the default.

#### Scenario: Copying a database with enabled backups

- **WHEN** a member copies a MySQL database whose saved config runs backups hourly into storages A and B
- **THEN** the copy's config runs backups hourly into A and B, and the copy has no backups

### Requirement: A database moves to another workspace in one step

A member SHALL be able to move a database to another workspace. The request SHALL name the target workspace and choose one of two options: move the database's storages with it, or switch the database to one storage of the target workspace. It MAY also ask to move the database's notifiers with it, and MAY name notifiers of the target workspace that replace the database's notifiers. The workspace move, config change, notifier changes, removal of old backups and copies when switching, and recording the deletion obligations for their files SHALL commit completely or not at all. Failure before commit SHALL leave the database, config, storages, notifiers and backups unchanged.

- Moving the storages with the database SHALL move each storage of its list. It SHALL be refused with 409 and code in_use when another database uses any of them: the storage is in that database's storage list or holds a copy of its logical backup in any status. It SHALL be refused with 400 and code invalid_request when the database's list is empty. A successful move SHALL answer 204 and preserve the backups, their copies and the list.
- A target storage or replacing notifier outside the target workspace SHALL be refused with 400 and code invalid_request.
- Moving the notifiers SHALL move each notifier that no other database uses. A notifier another database uses SHALL stay in its workspace.
- Switching to a target storage SHALL replace the logical config's storage list with that one storage under the storage removal rules of `backup-copies`, and SHALL reset the physical backup history as specified by `backup-storage-assignment`. It SHALL answer 204 after commit. Deletion in the storages SHALL NOT delay or undo the workspace move.
- The same reset and cleanup SHALL apply when the source config's list is empty but the database retains backups from an earlier assignment; their actual storages SHALL determine where files are deleted.
- A database whose config was never saved SHALL get the default config of its method with the target storage in its list.

#### Scenario: Moving with the storage

- **WHEN** a member of both workspaces moves a database with its storages A and B, which no other database uses
- **THEN** the response is 204 and the database and both storages are listed in the target workspace
- **AND** the config still lists A and B, and the backups and their copies are unchanged

#### Scenario: A later step fails

- **WHEN** a member moves a database with its storages and names a replacing notifier that does not exist
- **THEN** the response is 400 with code invalid_request and the database and its storages remain in the source workspace

#### Scenario: The storage is shared

- **WHEN** a member moves a database with its storages and another database uses the second storage of its list
- **THEN** the response is 409 with code in_use and nothing moves

#### Scenario: The storage holds only another database's copies

- **WHEN** a member moves a database with its storages, and the second storage of its list holds a backup copy of another database whose storage list was cleared
- **THEN** the response is 409 with code in_use, and neither the database nor the storages move

#### Scenario: Switching an unsaved config to a target storage

- **WHEN** a member moves a database whose config was never saved and switches it to storage T of the target workspace
- **THEN** the response is 204 and the database appears in the target workspace with its default config listing only T
- **AND** the target workspace's config list includes it

#### Scenario: Switching removes the old backup history

- **WHEN** a member transfers a database with the list A, B to another workspace with target storage T
- **THEN** the response is 204, the database and config belong to the target workspace, the list holds only T, and its old backups are absent from the list
- **AND** the old files are queued for deletion from A and B, even when A is unavailable

#### Scenario: Transfer assigns storage after the previous storage was cleared

- **WHEN** a database with an empty storage list still has backups in A and is transferred with target storage B
- **THEN** the workspace move, assignment of B, removal of the old history and deletion requests against A commit together, and the response is 204
- **AND** enabled physical backups start a new FULL in B and expected WAL streaming restarts for B

#### Scenario: Notifier replacement fails during a storage switch

- **WHEN** a transfer that switches storage names a replacing notifier that does not exist
- **THEN** the response is 400 with code invalid_request
- **AND** the original workspace, config, backup catalog and deletion obligations are unchanged

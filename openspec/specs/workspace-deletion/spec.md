# Workspace Deletion Specification

## Purpose

Defines what happens when a workspace is deleted: what goes away with it, when the deletion is refused, and that it never leaves a workspace half deleted.

## Requirements

### Requirement: A workspace with databases cannot be deleted

Deleting a workspace that still has databases SHALL get `409` with `code` `workspace_not_empty` and SHALL delete nothing: the workspace, its members, notifiers and storages SHALL remain.

#### Scenario: Workspace with a database

- **WHEN** the owner of a workspace with one database, one notifier and one storage deletes the workspace
- **THEN** the response is `409` with `code` `workspace_not_empty`, and the workspace, its members, the database, the notifier and the storage are all still listed

### Requirement: Deleting a workspace removes its notifiers, storages and members

Deleting a workspace without databases SHALL delete the workspace itself, its notifiers, storages and members, unless retained backup references, the protection of the last Databasus backup destination or unfinished storage cleanup refuse it. After the permission check, the order of refusals is:

1. databases in the workspace give `workspace_not_empty`;
2. otherwise `databasus_backup_in_use`, if the deletion would remove the last destination: there were destinations before the deletion, and the workspace's storages hold all of them;
3. otherwise retained database-backup references give `in_use`;
4. otherwise unfinished cleanup gives `cleanup_pending`.

Each refusal SHALL answer 409 and leave the whole workspace unchanged. The last-destination check covers all storages of the workspace before other storage obstacles, even if those are in another storage of this workspace. After such a refusal, the interface explains that the workspace's storages hold all Databasus backup destinations, and root admin must first turn off backups to them or add a destination outside the workspace. If the workspace holds only some of the destinations or there are no destinations at all, they do not stop the deletion. Storages deleted together with the workspace SHALL leave the manual selection and the exclusions in the same transaction, even if these lists are not in effect at the moment. Deleting a workspace SHALL NOT implicitly confirm abandonment of its storages' cleanup. Users who were its members keep their accounts and remain members of their other workspaces.

#### Scenario: Workspace with a notifier and a storage

- **WHEN** the owner of a workspace without databases, with one notifier and one storage without other references, deletes the workspace, and this does not remove the last Databasus backup destination
- **THEN** the workspace is no longer in the list, and its notifier and storages no longer exist

#### Scenario: Workspace whose storage has pending cleanup

- **WHEN** the owner deletes a workspace without databases while its storage has a file in the deletion queue, the deletion does not remove the last Databasus backup destination, and there are no retained database-backup references
- **THEN** the response is 409 with code `cleanup_pending`, the whole deletion is refused, and the request deletes no file

#### Scenario: Members of a deleted workspace

- **WHEN** a workspace is deleted whose members also belong to another workspace
- **THEN** each of them can still sign in and sees the other workspace

#### Scenario: Workspace contains a selected Databasus backup destination

- **WHEN** an owner with the required permissions deletes an empty workspace whose storages hold all Databasus backup destinations
- **THEN** the response is 409 with code `databasus_backup_in_use`, the interface explains that root admin must first turn off backups to these storages or add a destination outside the workspace, and the workspace, members, notifiers and all storages remain

#### Scenario: Workspace holds one of several destinations

- **WHEN** the owner deletes an empty workspace whose storage holds one of three Databasus backup destinations, and there are no other obstacles
- **THEN** the workspace is deleted, its storage leaves the manual selection and the exclusions, and the two other storages remain destinations

#### Scenario: Databasus backup has no destinations

- **WHEN** the manual selection is empty while the mode is off, or root admin excluded all storages, and the owner deletes an empty workspace without other obstacles
- **THEN** the workspace is deleted without `databasus_backup_in_use`

#### Scenario: A deleted storage was in an inactive list

- **WHEN** every-storage mode is on, a storage of an empty workspace is recorded in the manual selection and another of its storages in the exclusions, and the owner deletes the workspace without other obstacles
- **THEN** the workspace is deleted, and the Databasus backup settings no longer contain these storages in either the manual selection or the exclusions

#### Scenario: Workspace has Databasus and cross-workspace database backup blockers

- **WHEN** a workspace without databases holds all Databasus backup destinations and a storage that backups of a database in another workspace reference
- **THEN** the response is 409 with code `databasus_backup_in_use`, and the whole workspace stays unchanged
- **AND** after root admin adds a destination outside this workspace, the deletion still gets `in_use` while references from database backups of the other workspace remain

### Requirement: A workspace whose storage holds another workspace's backups cannot be deleted

Deleting a workspace without databases SHALL get 409 with code `in_use` and delete nothing when one of its storages is still referenced by backup records of a database from another workspace. Such records include logical backup copies and physical backup artifact copies in any status (`PENDING`, `STORED` or `FAILING`), including a copy that is being copied right now. The exception is when the protection of the last Databasus backup destination triggers first with `databasus_backup_in_use`. A workspace that still has databases gets `workspace_not_empty` before both storage checks. The workspace, members, notifiers, storages and referenced backups remain. The response SHALL NOT reveal the internal cause beyond the defined refusal code and the explanation about the last Databasus backup destination.

Old files whose backup or copy records were removed by a completed storage switch or by removing a storage from the list SHALL be cleanup obligations, not retained backups. These obligations give `cleanup_pending` on workspace deletion only if neither the last-destination protection nor database-backup references trigger. This continues until cleanup finishes or a user with permissions deletes the affected storage separately, explicitly abandoning cleanup. This way the user has a way out, and workspace deletion does not silently discard work.

#### Scenario: Storage with backups of a database in another workspace

- **WHEN** the owner deletes a workspace without databases, the deletion does not remove the last Databasus backup destination, and a backup of a database from another workspace still references its storage
- **THEN** the response is 409 with code `in_use`, and the workspace, members, notifiers and storages remain
- **AND** a member of the other workspace still sees this backup in the database's backup list

#### Scenario: Storage holds a copy of another workspace's backup

- **WHEN** the owner deletes a workspace without databases, the deletion does not remove the last Databasus backup destination, and its storage holds a copy of a logical backup of a database from another workspace
- **THEN** the response is 409 with code `in_use`, and the workspace, members, notifiers and storages remain
- **AND** a member of the other workspace still sees this copy among the backup's copies in the database's backup list

#### Scenario: Storage holds a copy of another workspace's physical backup

- **WHEN** the owner deletes a workspace without databases, the deletion does not remove the last Databasus backup destination, and its storage holds a pending copy of a WAL segment of a physical database from another workspace
- **THEN** the response is 409 with code `in_use`, and the workspace, members, notifiers and storages remain
- **AND** the copy record survives, and the WAL range stays listed in the database's physical backup list for a member of the other workspace

#### Scenario: Storage holds a stored copy of another workspace's physical FULL

- **WHEN** the owner deletes a workspace without databases, the deletion does not remove the last Databasus backup destination, and its storage holds a stored copy of a completed FULL of a physical database from another workspace
- **THEN** the response is 409 with code `in_use`, and the workspace, members, notifiers and storages remain
- **AND** a member of the other workspace still sees this FULL in the database's physical backup list, with a `STORED` dot for this storage

#### Scenario: Only old switch cleanup remains

- **WHEN** the owner deletes a workspace without databases and without referenced database backups, the deletion does not remove the last Databasus backup destination, but files of unfinished cleanup after a switch or after removing a storage from the list remain
- **THEN** the response is 409 with code `cleanup_pending`, and all workspace resources and obligations remain
- **AND** the interface offers to wait or to explicitly delete the affected storages one by one

#### Scenario: Both storage guards apply

- **WHEN** the owner deletes a workspace without databases whose storages hold all Databasus backup destinations, and database backups of another workspace reference one of the storages
- **THEN** the response is 409 with code `databasus_backup_in_use`, and no part of the workspace is deleted

### Requirement: A workspace is deleted completely or not at all

When any part of a workspace deletion fails, the deletion SHALL be undone as a whole: the workspace, its members, notifiers and storages SHALL remain as they were before the request. The response SHALL NOT reveal the internal cause of the failure.

#### Scenario: Deletion fails after the notifiers and storages were removed

- **WHEN** a workspace deletion removes the workspace's notifiers and storages and then fails in a later step with an internal error
- **THEN** the response is `500` with `code` `internal` and a `detail` that does not contain the text of the internal error, and the workspace, its members, its notifiers and its storages are all still listed

#### Scenario: Content added while the workspace is deleted

- **WHEN** a database is added to a workspace after its deletion checked for databases and before the workspace itself is removed
- **THEN** the deletion answers `409` with `code` `workspace_not_empty`, and the workspace, its members, notifiers, storages and the new database are all still listed

### Requirement: Resolving storage cleanup permits workspace deletion

When a workspace's storages have finished file cleanup or were deleted one by one with explicit abandonment of cleanup, a workspace that is otherwise deletable SHALL be deleted by an ordinary request. The order of refusals stays `workspace_not_empty`, then `databasus_backup_in_use`, then `in_use`, then `cleanup_pending`. Cleanup completion or abandonment SHALL NOT override databases, the protection of the last Databasus backup destination or retained database-backup references. An obligation against a storage outside the workspace SHALL NOT be deleted just because its cleanup was attributed to a database or a former acceptance scope inside the deleted workspace.

#### Scenario: A user removes an unreachable storage explicitly

- **WHEN** the owner explicitly deletes the last storage with cleanup and then deletes their empty workspace, and this does not remove the last Databasus backup destination and does not affect retained database-backup references
- **THEN** the workspace deletion succeeds without a bulk cleanup-abandonment parameter

#### Scenario: A workspace has databases and pending cleanup

- **WHEN** a workspace deletion encounters both databases and unfinished file cleanup
- **THEN** it returns `workspace_not_empty` without changing either

#### Scenario: Cleanup also encounters retained backup references

- **WHEN** an empty workspace has a storage with retained database-backup references and unfinished cleanup, and the deletion does not remove the last Databasus backup destination
- **THEN** the deletion returns `in_use` and keeps all resources

#### Scenario: Cleanup encounters a selected destination and retained references

- **WHEN** the storages of an empty workspace hold all Databasus backup destinations, and there are retained database-backup references and unfinished cleanup, including in different storages
- **THEN** the deletion returns `databasus_backup_in_use` and keeps all resources
- **AND** after root admin adds a destination outside the workspace or turns off backups to these storages, the deletion returns `in_use` while the references remain
- **AND** after these references are deleted, the deletion returns `cleanup_pending` until cleanup finishes or the affected storages are deleted one by one with explicit abandonment of cleanup

#### Scenario: Attribution names a removed workspace

- **WHEN** a workspace is deleted, but a file obligation attributed to it points to a storage in another, remaining workspace
- **THEN** this obligation remains and is still retried

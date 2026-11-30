## MODIFIED Requirements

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

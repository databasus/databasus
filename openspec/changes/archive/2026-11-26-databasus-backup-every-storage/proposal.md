# Proposal

## Why

Today the Databasus backup stays off until root admin opens the global settings and selects storages by hand. On first launch people rarely get that far, so the installation runs without a copy of its internal database. In addition, only root admin can delete a storage selected for the Databasus backup, and root admin gets an email on every failure of every storage. The goal of this change is a backup that is on by default and protects as much as possible. At the same time it must not get in the way of working with storages or flood root admin with emails.

## What Changes

- The Databasus backup settings get a "Back up to every storage" switch. The backup destination (destination in the glossary) is now computed from the mode, the exclusions and the manual selection. While the switch is on, Databasus backs up on every run to every storage of every workspace, except the excluded ones. Root admin sets the exclusions in the edit dialog (the pencil). While the switch is off, Databasus backs up only to the storages of the manual selection, as it does now.
- A storage that any user creates while the switch is on receives a copy on the next run, without root admin taking part. If there were no destinations before, the backup starts at once.
- The migration turns the switch on if the whole installation has no more than 5 storages. A new installation has zero storages, so the switch is always on there. If there are more than 5 storages, the switch is turned off and the manual selection stays as it was.
- **BREAKING:** a storage that the Databasus backup goes to is deleted under the usual permissions and with the usual delete confirmation, if it is not the last one. There is no separate confirmation about the Databasus backup. The deletion excludes the storage from the backup in the same transaction. The 409 response `databasus_backup_in_use` remains only for a deletion that would remove the last destination. That means there were destinations before the deletion and none would remain after it. This applies both to a single storage and to a whole workspace. The rule "a selected storage cannot be deleted until root admin clears the selection" is removed. The old hint in the delete interface is replaced with a hint about the last storage.
- Databasus archives in a deleted or excluded storage stay in the bucket. Copies in an excluded storage remain available for download while the storage exists. History records of copies in a deleted storage become unavailable, as happens now when a storage is deleted after its selection is cleared.
- A Databasus backup incident opens only if no more than a third of the destinations hold a fresh copy. For example, 2 failures out of 3. The incident consists of the email to root admin and the floating notification. Only healthy and overdue storages are counted. A storage whose last attempt failed is not counted until its due time arrives. The status block in the section still shows partial protection and the error of each storage.
- The public status `GET /api/v1/system/health` gets a `DATABASUS_BACKUPS` check and answers 503 while a Databasus backup incident under this threshold is open. The Docker healthcheck, which checks only that the server is alive, does not change.
- The "Recent backups" row under the status gets one circle per copy. Blue means "queued or uploading", green means "stored" and red means "failed". An empty gray circle marks a copy that no longer exists.
- **BREAKING (API):** the Databasus backup settings get fields for the mode and the exclusions, and the manual selection field `storageIds` is renamed to `selectedStorageIds`. A storage choice in the API carries an exclusion flag. The frontend is updated together with the contract, and the old request shape does not remain.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `databasus-backups`: every-storage mode with exclusions, computing destinations on every run, the migration by the number of storages, a security requirement about the snapshot in storages of any member, the first copy when the first destination appears, and what happens to archives when a storage is deleted.
- `databasus-backup-alerts`: the "no more than a third" threshold for opening an incident, and protection stopping when no destinations remain because of exclusions or because the mode is off.
- `databasus-backup-ui`: the switch and the exclusions in the settings dialog, the mode in the settings view, the copy circles in the backup row, and the reminder and the empty state based on destinations.
- `storages`: deleting a destination storage without a separate confirmation about the Databasus backup, with a refusal only for the last one.
- `storage-file-cleanup`: a new order of checks when a storage is deleted.
- `instance-health`: the public installation status gets the `DATABASUS_BACKUPS` check.
- `workspace-deletion`: a workspace deletion is refused only if it would remove the last destination, and the storages of a deleted workspace leave the manual selection and the exclusions.

## Out of scope

- The archive format, encryption, schedule, retention and recovery of Databasus.
- Backups of user databases and their backup table.
- Erasing Databasus archives from a storage when it is deleted or excluded. They stay in the bucket.
- A separate schedule or retention for each storage.
- Configuring the notification threshold. The threshold is fixed at no more than a third.
- Notifications through workspace notifiers. The notification channel stays the same: system mail and in-app notifications.

## Impact

- Backend, the `instancebackups` module: settings, computing destinations, delivery tracking per storage, health and incidents, retention, the check on storage deletion, the migration.
- Backend, `internal/app/systemhttpapi`: a new check in the public installation status, which asks the `instancebackups` module through its `module.go`.
- Backend, the `storages` module: nothing, except that the delete handler can now let a destination storage be deleted.
- The `backend/api/openapi.yaml` contract: the `InstanceBackupSettings` and `InstanceBackupDestinationChoice` schemas, the descriptions of the settings and storage deletion operations, and the generated servers, clients and frontend types.
- Frontend: the Databasus backups section in the global settings, the storage and workspace delete dialog, and the dictionaries of all interface languages.
- `docs/architecture.md`: the rule "A selected storage cannot be deleted" in the section about Databasus backups.
- `docs/glossary.md`: the term "Databasus backup destination" and the new terms every-storage mode, excluded storage and manual selection.
- The change answers to `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.

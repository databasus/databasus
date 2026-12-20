# databasus-backups Specification

## Purpose
Lets the instance owner preserve Databasus state in existing workspace storages and see whether each destination has a usable encrypted copy.

## Requirements

### Requirement: Databasus backups preserve an internally consistent instance snapshot

Databasus SHALL back up its complete internal database, including users, workspace membership, encrypted credentials, settings, schedules and the database-backup catalog. The archive SHALL exclude the master key, database-backup payloads, local WAL queues, logs and other host files. Each archive SHALL identify its source release, snapshot time and format, contain everything needed to interpret its encryption, and be recoverable using that file and the separately saved key without the original instance.

The Databasus backup file SHALL contain an authenticated terminal record identifying the completed dump's byte length and digest. Recovery SHALL require that record, matching dump bytes and end of file with no additional records or bytes. A missing terminal record, including a file truncated exactly between encrypted chunks, SHALL be refused before import. This requirement SHALL apply to the new Databasus backup container without changing existing user-database backup formats.

#### Scenario: Server is lost after a completed backup

- **WHEN** the original server is unavailable and the owner retains a completed archive and its key
- **THEN** those inputs suffice to recover the instance snapshot on the exact source release
- **AND** database-backup files remain in their original storages rather than inside the archive

#### Scenario: Databasus backup file is cut between encrypted chunks

- **WHEN** a Databasus backup file is truncated on an encrypted-chunk boundary before its authenticated terminal record
- **THEN** recovery refuses it as incomplete before importing data or replacing the target key

#### Scenario: Data follows the authenticated terminal record

- **WHEN** bytes or additional records follow the terminal record of a Databasus backup file
- **THEN** recovery refuses the file before importing it

### Requirement: Archives and their access are protected

Every archive SHALL be encrypted with the instance's existing master key before it reaches persistent temporary storage or a destination. Archive configuration, history, start and download operations SHALL require the recorded root administrator; another instance administrator SHALL NOT inherit this access. Responses, diagnostics and messages SHALL exclude key material and credentials. A downloaded archive SHALL have the same encryption and recovery information as its stored copy.

#### Scenario: Another administrator requests an archive

- **WHEN** an authenticated instance administrator who is not root admin requests a Databasus backup archive or its history
- **THEN** the request is refused with 403 and no archive or instance-backup details are returned

#### Scenario: Archive is downloaded for recovery

- **WHEN** root admin downloads a successfully stored copy
- **THEN** the downloaded file remains encrypted and contains the information required for recovery without a separate metadata file

### Requirement: Destinations are live references to existing workspace storages

A Databasus backup destination is a storage that receives a copy on the next run. A destination SHALL be a reference to an existing storage of any workspace, not a copy of its settings or keys. Root admin chooses one of two modes. In every-storage mode, the destinations SHALL be all storages of the installation at the time of the run, except the ones root admin excluded. In manual mode, the destinations SHALL be the storages of the manual selection, zero or more. The manual selection and the exclusions are stored independently, and switching the mode erases neither of them. The ordinary permissions to edit and transfer a storage SHALL remain unchanged. The next backup uses the storage's current settings. The interface SHALL explain that editing a shared storage affects these backups and that an owner can restrict workspace membership with existing controls. An unknown or duplicate storage identifier in the manual selection or in the exclusions SHALL be refused without a partial change of the settings.

#### Scenario: Workspace editor changes a selected destination

- **WHEN** a workspace editor with the required permissions changes the connection of a storage that is currently a destination
- **THEN** the change succeeds under the ordinary rules, and the next Databasus backup uses the new connection

#### Scenario: Selected storage moves between workspaces

- **WHEN** a permitted transfer moves a destination storage to another workspace
- **THEN** the storage remains a destination under the same identifier, and root admin sees its current workspace

#### Scenario: Root admin switches the mode off and on

- **WHEN** root admin keeps storage A in the manual selection and storage B in the exclusions, then turns every-storage mode off and turns it on again
- **THEN** while the mode is off, A becomes the only destination
- **AND** after the mode is turned on again, every storage except B becomes a destination again, and the manual selection still contains A

#### Scenario: An exclusion names an unknown storage

- **WHEN** root admin saves settings with an exclusion that refers to a storage that does not exist
- **THEN** the response is 400 with code `invalid_request`, and neither the mode, the selection nor the exclusions change

### Requirement: Scheduling and delivery have independent outcomes per destination

The default shared schedule SHALL be hourly, and the default retention 30 days. Root admin can change both. When there were no destinations and the first one appears, Databasus SHALL request a backup without waiting for the schedule. A destination can appear because settings are saved, an exclusion is removed, the mode is turned on, or a storage is created while the mode is on. After settings are saved, the backup is requested in the same request. After a storage is created, it is requested no later than one minute later. A manual start SHALL return an in-progress operation and not wait for it to finish. Concurrent starts SHALL NOT create overlapping dumps. A repeated manual start gets 409 with code `already_running`. A manual start without destinations gets 400 with code `invalid_request`.

One finished encrypted dump SHALL be delivered independently to every destination of that run. The destinations of a run are determined at the moment the dump is ready for delivery. A failure in one destination SHALL NOT cancel a copy already saved in another. Temporary delivery failures are retried with a bounded pause. When a storage stops being a destination, new delivery attempts to it SHALL stop, and archives already saved there SHALL NOT be deleted. A storage can stop being a destination because it is deselected, excluded, the mode is turned off or the storage is deleted. If a storage stopped being a destination and then became one again, it SHALL NOT accept a late publication from the earlier period.

#### Scenario: One of two destinations is unavailable

- **WHEN** the dump succeeded, delivery to one destination storage succeeded and delivery to the other did not
- **THEN** history shows one successful copy out of two, the successful copy stays available, and the failed delivery is retried independently

#### Scenario: No destination was selected and one is added

- **WHEN** root admin saves the first storage in manual mode
- **THEN** a backup is requested immediately, and the state stays initializing until a copy is saved
- **AND** a failed delivery or a first copy that missed its 15-minute deadline is shown as failed or overdue rather than initializing, so a first backup that never started still opens an incident

#### Scenario: A member creates the first storage

- **WHEN** every-storage mode is on, the installation has no storages, and an ordinary workspace member creates a storage
- **THEN** right after creation, the status shows this storage as a destination waiting for its first copy
- **AND** no later than one minute later a Databasus backup is requested, and then a copy goes to this storage without waiting for the schedule

#### Scenario: A member creates another storage

- **WHEN** every-storage mode is on, there is one destination, and a member creates a second storage
- **THEN** the second storage receives a copy on the next scheduled run
- **AND** until that run and for 15 minutes after it, the storage is shown as waiting for its first copy rather than as overdue

#### Scenario: A destination storage is deleted during publication

- **WHEN** delivery of a copy to one of several destinations finishes at the same time as that storage is deleted
- **THEN** either the copy is published and then the deletion succeeds and makes its record unavailable, or the deletion succeeds first and the late publication is refused
- **AND** neither operation hangs or fails because of a deadlock

#### Scenario: A destination is removed during delivery

- **WHEN** root admin excludes a storage or deselects it while a delivery to it is in progress
- **THEN** the late completion does not return the storage to the destinations and does not show it as protected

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

### Requirement: An upgrade chooses the mode by the number of storages

On an upgrade to this version, every-storage mode SHALL be turned on without exclusions if the whole installation has no more than 5 storages. If there are more than 5 storages, the mode SHALL stay off. In both cases the manual selection is kept. For storages that were destinations before the upgrade, the time of the last successful copy, the last error and the deadline of the earliest uncovered run are kept. A new installation SHALL start with the mode on.

#### Scenario: Small installation is upgraded

- **WHEN** the installation has 3 storages, root admin selected one of them, and the installation is upgraded
- **THEN** every-storage mode is on, all 3 storages are destinations, and there are no exclusions
- **AND** the previously selected storage keeps the time of its last successful copy

#### Scenario: An unconfigured small installation is upgraded

- **WHEN** the installation has 2 storages, the Databasus backup was never configured, and the installation is upgraded
- **THEN** right after startup, the status shows both storages as destinations waiting for their first copy
- **AND** no later than one minute later, protection moves to initializing, and a backup is requested without waiting for the schedule

#### Scenario: A stopped small installation is upgraded

- **WHEN** the installation has 2 storages, root admin earlier removed all destinations, and protection is stopped
- **THEN** after the upgrade both storages become destinations, protection resumes, and a backup is requested no later than one minute later

#### Scenario: Large installation is upgraded

- **WHEN** the installation has 6 storages, 2 of them are selected, and the installation is upgraded
- **THEN** every-storage mode is off, and the same 2 storages remain the destinations

#### Scenario: New installation starts

- **WHEN** a new installation without storages starts
- **THEN** every-storage mode is on, there are no exclusions, and the protection state is not configured

### Requirement: The snapshot reaches any member's storages only encrypted

In every-storage mode, the snapshot of the whole installation SHALL also reach the storages of ordinary members of any workspace, but only encrypted with the master key before it leaves the server. Creating or changing a storage SHALL NOT expose the history, the archive, the download or the master key through the API: these remain available only to root admin. The settings dialog explains this risk to root admin.

#### Scenario: A member reads their own bucket

- **WHEN** a workspace member created a storage, it received a Databasus backup copy, and the member downloaded the file directly from the bucket
- **THEN** the file is encrypted and cannot be read without the master key

#### Scenario: A member requests the archive through the API

- **WHEN** a workspace member who is not root admin created a storage, it became a destination and already holds a Databasus backup copy, and the member requests the history, a backup download and the master key export
- **THEN** each of the three requests gets 403, and no information about Databasus backups or the key is returned

#### Scenario: Root admin opens the settings dialog

- **WHEN** root admin opens the settings dialog while every-storage mode is on
- **THEN** the dialog explains that the copy reaches the storage of any member, and names the exclusions and manual mode as ways to limit this

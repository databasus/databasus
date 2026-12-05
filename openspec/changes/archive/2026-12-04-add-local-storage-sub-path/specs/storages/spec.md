## ADDED Requirements

### Requirement: A local storage can keep its files in a sub-path of the data folder

Creating a local storage SHALL accept an optional sub-path, a folder relative to the data folder of the instance, `/databasus-data/backups` in the container. Reading and listing SHALL return the saved sub-path. A local storage without a sub-path, existing ones included, SHALL keep its files directly in the data folder.

#### Scenario: Local storage created with a sub-path

- **WHEN** a member creates a local storage with the sub-path `nfs/team-a`
- **THEN** the response is `201` with the sub-path `nfs/team-a`, and the next backup to that storage is stored in `/databasus-data/backups/nfs/team-a`

#### Scenario: Local storage created without a sub-path

- **WHEN** a member creates a local storage without a sub-path
- **THEN** the response is `201` without a sub-path, and the next backup to that storage is stored directly in `/databasus-data/backups`

#### Scenario: Local storage saved before the sub-path existed

- **WHEN** the instance is upgraded while it holds a local storage
- **THEN** that storage has no sub-path, and its backups are still read from and written to `/databasus-data/backups`

### Requirement: A local storage sub-path is fixed when the storage is created

Changing a local storage SHALL keep its sub-path: an update with another sub-path SHALL get `400` with `code` `invalid_request` and SHALL change nothing. Testing unsaved settings that name a saved local storage with another sub-path SHALL get `400` with `code` `invalid_request` and SHALL touch no folder. A user who needs another folder SHALL create a new storage.

#### Scenario: Changing the sub-path of a saved local storage

- **WHEN** a member changes a saved local storage with the sub-path `team-a` and sends the sub-path `team-b`
- **THEN** the response is `400` with `code` `invalid_request`, and the storage keeps the sub-path `team-a`

#### Scenario: Renaming a local storage with a sub-path

- **WHEN** a member renames a saved local storage and sends its saved sub-path
- **THEN** the storage has the new name and the same sub-path

#### Scenario: Testing another sub-path of a saved local storage

- **WHEN** a member tests unsaved local settings with the sub-path `team-b` that name a saved local storage with the sub-path `team-a`
- **THEN** the response is `400` with `code` `invalid_request`, and no folder `team-b` is created

### Requirement: A local storage sub-path cannot reach outside the data folder

Creating, changing or testing a local storage SHALL refuse with `400` and `code` `invalid_request` a sub-path that is absolute, has an empty, `.` or `..` segment, a character other than a Latin letter, a digit, `.`, `_`, `-` or `/`, or more than 255 characters, or that names the local WAL queue or a folder inside it. A refusal SHALL create and remove no file or folder.

#### Scenario: Sub-path climbing out of the data folder

- **WHEN** a member creates a local storage with the sub-path `../secret.key` or `team/../../temp`
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Absolute sub-path

- **WHEN** a member creates a local storage with the sub-path `/etc`
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Sub-path inside the local WAL queue

- **WHEN** a member creates a local storage with the sub-path `wal-queue/backups`
- **THEN** the response is `400` with `code` `invalid_request`, and the workspace has no new storage

#### Scenario: Refused sub-path in a test of unsaved settings

- **WHEN** a member tests unsaved local settings with the sub-path `../../etc`
- **THEN** the response is `400` with `code` `invalid_request`, and no file or folder is created or removed anywhere, the temporary folder included

### Requirement: Local storage files never leave the data folder through a symbolic link

A save, read, deletion or connection test of a local storage SHALL fail when its storage folder resolves outside the data folder through a symbolic link. The error SHALL say that the path escapes the data folder, and nothing SHALL be written, read or removed at the link's target.

#### Scenario: Backup to a storage folder linked outside the data folder

- **WHEN** the host administrator replaces the folder of a local storage's sub-path with a symbolic link to a folder outside `/databasus-data/backups`, and a backup to that storage runs
- **THEN** the backup is recorded as failed with a failure message that says the path escapes the data folder
- **AND** no file is created in the link's target folder

#### Scenario: Connection test of a storage folder linked outside the data folder

- **WHEN** a member tests a saved local storage whose sub-path folder is a symbolic link to a folder outside `/databasus-data/backups`
- **THEN** the response is `200` and reports the storage as not connected with an error that says the path escapes the data folder
- **AND** no file is created in the link's target folder

### Requirement: The local storage form shows where its files go

The local storage form SHALL offer the sub-path in its advanced settings. While the user types, a hint SHALL show the resulting folder, `/databasus-data/backups/<sub-path>`, and a note that files meant for another disk need it mounted at that folder and otherwise stay on the Databasus disk. The advanced settings SHALL start open when a sub-path is set. A saved storage's sub-path SHALL be shown read-only in the form and in the details.

#### Scenario: Typing a sub-path

- **WHEN** a member opens the advanced settings of a new local storage and types `nfs/team-a`
- **THEN** the hint shows `/databasus-data/backups/nfs/team-a` and the note about mounting another disk at that folder

#### Scenario: Empty sub-path

- **WHEN** a member opens the advanced settings of a new local storage and leaves the sub-path empty
- **THEN** the hint shows `/databasus-data/backups` and the same note about mounting another disk

#### Scenario: Editing a saved local storage with a sub-path

- **WHEN** a member opens the edit form of a saved local storage with the sub-path `team-a`
- **THEN** the advanced settings are open, and the sub-path field shows `team-a` and cannot be changed

#### Scenario: Details of a local storage with a sub-path

- **WHEN** a member opens the details of a local storage with the sub-path `team-a`
- **THEN** the details show the sub-path `team-a`

#### Scenario: Details of a local storage without a sub-path

- **WHEN** a member opens the details of a local storage without a sub-path
- **THEN** the details show no sub-path row

## RENAMED Requirements

- FROM: `### Requirement: Local storage connection tests exercise the temporary folder`
- TO: `### Requirement: Local storage connection tests exercise the temporary and storage folders`

## MODIFIED Requirements

### Requirement: Local storage stages files before publication

Local storage SHALL write an incoming backup to the configured temporary folder. It SHALL sync and close the temporary file before publishing it at the corresponding path in the storage folder. The storage folder is the storage's sub-path inside the configured data folder, or the data folder itself when the storage has no sub-path. Local storage SHALL create missing parent directories for both paths, the storage folder included.

#### Scenario: Backup file is saved

- **WHEN** local storage receives a backup stream
- **THEN** it writes the stream to the temporary folder
- **AND** it syncs and closes the temporary file before publishing the final path

#### Scenario: Backup file is saved under a sub-path that does not exist yet

- **WHEN** a local storage with the sub-path `nfs/team-a` receives a backup stream and the folder `nfs/team-a` does not exist in the data folder
- **THEN** local storage creates that folder and publishes the file in it

#### Scenario: Context is canceled during a write

- **WHEN** the operation context is canceled before or while local storage copies the stream
- **THEN** the save returns the context error
- **AND** it does not publish the temporary path through the normal completion path

### Requirement: Local storage supports separate temporary and data filesystems

Local storage SHALL publish a completed temporary file with a filesystem rename when the source and destination support it. When the temporary folder and the storage folder are on different filesystems, local storage SHALL copy the temporary file to the final path, sync the destination, and remove the temporary file after the copy succeeds.

#### Scenario: Temporary and final paths share a filesystem

- **WHEN** the completed temporary file can be renamed to the final path
- **THEN** local storage publishes it with that rename

#### Scenario: Temporary and final paths use different filesystems

- **WHEN** the temporary and final paths are on different filesystems
- **THEN** local storage copies the file to the final path and syncs it
- **AND** it removes the temporary file after the copy succeeds

#### Scenario: Storage folder is a separately mounted volume

- **WHEN** the sub-path of a local storage is a volume mounted into the data folder from another filesystem
- **THEN** local storage publishes the file into that volume through the copy path

#### Scenario: Rename fails for another reason

- **WHEN** the rename fails for a reason other than a filesystem boundary
- **THEN** local storage returns that failure without attempting the cross-filesystem copy path

### Requirement: Local storage reads published files

Local storage SHALL open files from the storage folder. It SHALL return a file-not-found error when the requested path does not exist.

#### Scenario: Published file exists

- **WHEN** a caller requests an existing file
- **THEN** local storage returns a readable handle for the path in the storage folder

#### Scenario: Published file is missing

- **WHEN** a caller requests a path that does not exist
- **THEN** local storage returns a file-not-found error

#### Scenario: Storage folder does not exist

- **WHEN** a caller requests a file of a local storage whose sub-path folder does not exist
- **THEN** local storage returns a file-not-found error
- **AND** it creates no folder

#### Scenario: File of a storage without a sub-path in a sub-folder

- **WHEN** a local storage without a sub-path is asked for a file that exists only under the sub-path of another local storage
- **THEN** local storage returns a file-not-found error

### Requirement: Local storage deletion is idempotent

Local storage SHALL remove both the requested path from the storage folder and the matching staging path from the configured temporary folder. A missing path in either location SHALL be treated as successfully deleted only when the filesystem confirms that it does not exist.

#### Scenario: Published file is deleted

- **WHEN** a caller deletes an existing published file
- **THEN** local storage removes it from the storage folder
- **AND** it removes a matching staging file when one exists

#### Scenario: Interrupted staging file is deleted

- **WHEN** an interrupted write leaves a file only in the temporary folder
- **THEN** local storage removes that staging file

#### Scenario: Missing file is deleted

- **WHEN** neither the published path nor the staging path exists
- **THEN** local storage returns success

#### Scenario: Storage folder does not exist during deletion

- **WHEN** a caller deletes a file of a local storage whose sub-path folder does not exist, and a matching staging file exists
- **THEN** local storage removes the staging file and returns success
- **AND** it creates no folder

#### Scenario: Filesystem lookup fails

- **WHEN** local storage cannot determine whether either path exists
- **THEN** deletion returns the filesystem error

### Requirement: Local storage connection tests exercise the temporary and storage folders

The local-storage connection test SHALL create the storage folder when it is missing. It SHALL then create, close, and remove a probe file in the configured temporary folder and another one in the storage folder. It SHALL return an error when any required operation fails.

#### Scenario: Temporary folder permits the required operations

- **WHEN** the connection test can create, close, and remove its probe file in the temporary folder and in the storage folder
- **THEN** the connection test succeeds

#### Scenario: Temporary folder rejects a required operation

- **WHEN** probe creation, close, or removal fails in the temporary folder
- **THEN** the connection test returns the operation error

#### Scenario: Storage folder is read-only

- **WHEN** the sub-path of a local storage is a volume mounted read-only
- **THEN** the connection test returns the error of the failed probe creation in that folder

#### Scenario: Storage folder does not exist yet

- **WHEN** a member tests a local storage whose sub-path folder does not exist
- **THEN** the connection test creates the folder and succeeds when the probe file can be created and removed in it

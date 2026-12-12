# Spec Delta

## ADDED Requirements

### Requirement: Local storage writes once under the final name

Local storage SHALL create missing parent folders and stream each file once under its final name in the storage folder. This is the configured sub-path of the data folder or the data folder itself. It SHALL NOT stage the stream, create a second file or rename it. A save SHALL succeed only after the entire stream has arrived and the file has been synced and closed successfully.

#### Scenario: Write in progress in the default folder

- **WHEN** a local write with no sub-path has written its first chunk and the source pauses
- **THEN** the destination contains those bytes under the final name with no temporary sibling or staging copy
- **AND** resuming the stream produces the complete file under that same name

#### Scenario: Missing parents under a sub-path

- **WHEN** a local storage receives a file whose parent folders and configured sub-path are missing
- **THEN** the save creates those folders and writes the file there

#### Scenario: Destination accepts data but cannot finish

- **WHEN** the destination reports a sync or close error after accepting data
- **THEN** the save fails, the file is eligible for cleanup and no other location receives the stream

#### Scenario: Write is canceled or fails

- **WHEN** cancellation occurs before or during a save, or reading, writing, syncing or closing fails
- **THEN** the save returns the error and the attempt cannot become a stored copy
- **AND** any bytes already written remain subject to cleanup

### Requirement: Databasus determines when a local copy is available

Databasus SHALL use a local file for download, restore or delivery to another storage only after the owning catalog transaction commits the copy. A visible file, even one that has finished writing, SHALL NOT establish readiness.

#### Scenario: File is visible before commit

- **WHEN** the file is growing or its save has finished but the copy is uncommitted
- **THEN** Databasus offers no download or restore from that copy and does not use it as a source for another copy

#### Scenario: Physical archive without a completed manifest

- **WHEN** the archive of a FULL or INCR has been saved but its required manifest fails
- **THEN** the copy remains unavailable and cleanup removes the registered archive and any registered manifest
- **AND** if manifest registration and removal both fail, only an unregistered empty manifest may remain

### Requirement: Local connection checks exercise the destination

A local connection check SHALL create missing storage folders and write, sync, close and remove its own unique probe there. It SHALL use the same file operations as the startup probes and attempt cleanup on failure. It SHALL report any failed operation and SHALL leave the instance temporary folder alone.

#### Scenario: Writable destination

- **WHEN** two checks run against the same writable sub-path while the instance temporary folder refuses writes
- **THEN** both succeed and remove their own probes without disturbing other files

#### Scenario: Read-only mount

- **WHEN** the selected sub-path is on a read-only mount
- **THEN** the check fails with the destination error

#### Scenario: A connection check fails after creation

- **WHEN** a write, sync or close fails after the connection check creates its probe
- **THEN** the check removes its own file where possible and reports both the original failure and any removal failure

#### Scenario: Missing destination

- **WHEN** the selected folder does not yet exist and the account can create and use it
- **THEN** the check creates the folder and succeeds

### Requirement: Direct writes respect storage boundaries

Creating a local file SHALL preserve the storage's path restrictions. It SHALL create the destination exclusively and MUST NOT overwrite or remove a pre-existing entry during the save or subsequent cleanup.

#### Scenario: The destination name points to another file

- **WHEN** a symbolic link already occupies the destination filename
- **THEN** the save fails and both the link and its target remain unchanged after cleanup

#### Scenario: Creation fails

- **WHEN** the writer cannot exclusively create the destination
- **THEN** the attempt registers no deletion, consumes no payload and publishes no copy

#### Scenario: A regular file already occupies the destination

- **WHEN** a local write encounters an existing regular file at the requested destination and the deletion worker runs after the failure
- **THEN** the save fails, the worker preserves the original file and its contents, and no backup claims it
- **AND** repeated cleanup requests for that failed attempt and an ordinary restart preserve the same file

### Requirement: A local backup needs space only on its destination

A local save SHALL require capacity for the incoming file only at the destination. It SHALL work across separate mounts without transferring data from the instance temporary folder.

#### Scenario: Temporary and final paths share a filesystem

- **WHEN** both folders are on the same filesystem
- **THEN** the write uses only the destination, even if the temporary folder refuses writes

#### Scenario: Storage folder is a separately mounted volume

- **WHEN** the host temporary volume cannot hold the archive but the selected mounted sub-path can
- **THEN** the backup succeeds without writing archive bytes to the temporary volume
- **AND** reading the committed file returns the complete stream

#### Scenario: Destination fills during a write

- **WHEN** the target runs out of space after accepting some data
- **THEN** the save fails without redirecting the stream to any other disk
- **AND** the failed file is eligible for cleanup

### Requirement: Startup cleans old staging files independently of backup deletion

Only the startup sweep SHALL remove old staging files from the instance temporary folder. A sweep failure SHALL be logged without preventing startup. The next startup SHALL retry the remaining entries. The deletion worker SHALL check only the named destination, including for requests that predate the upgrade.

#### Scenario: One temporary entry cannot be removed

- **WHEN** the startup sweep encounters an entry it cannot remove
- **THEN** it continues with the remaining entries, reports the failure and lets the application start
- **AND** the failed entry can remain until a subsequent startup removes it

#### Scenario: The temporary folder cannot be listed

- **WHEN** startup cannot read the temporary directory during the sweep
- **THEN** it reports the error and continues without scheduling a background sweep
- **AND** the next startup retries the sweep

#### Scenario: A pending deletion survives the upgrade

- **WHEN** the destination has already been removed but its staged archive survives a failed sweep
- **THEN** the worker completes the request without accessing the temporary folder
- **AND** a later startup removes the archive once access returns

### Requirement: Local deletion is idempotent for incomplete and committed files

For registered direct writes, cleanup SHALL delete only the named file the attempt created, whether complete or incomplete. Confirmed absence counts as success. A lookup or removal error SHALL remain retryable. The rules of `storage-file-cleanup` SHALL apply to direct writes, including protection of active writers and cleanup after an ordinary restart.

#### Scenario: Interrupted primary write

- **WHEN** Databasus restarts after writing only part of a logical backup or a FULL or INCR to its primary local storage
- **THEN** it fails the interrupted backup and schedules its recorded files for background deletion at startup
- **AND** cleanup removes the incomplete target while preserving unrelated files and other attempts

#### Scenario: Interrupted secondary write

- **WHEN** Databasus restarts during delivery of a logical or physical copy to secondary local storage
- **THEN** the committed backup stays available and the secondary copy returns to waiting
- **AND** each registered file of the abandoned attempt remains scheduled for cleanup and the retry uses fresh filenames
- **AND** interruption between exclusive creation and registration may leave an unregistered empty file
- **AND** cleanup of the interrupted attempt preserves the retry even if the retry finishes first

#### Scenario: Restart between close and commit

- **WHEN** the application stops after closing a registered local file but before its catalog transaction commits
- **THEN** cleanup eventually removes the uncommitted file after restart
- **AND** files already committed for other backups stay available

#### Scenario: Canceled writer still active

- **WHEN** cleanup runs before a canceled writer of a registered file has stopped
- **THEN** it leaves the file alone until the writer exits and subsequently removes it

#### Scenario: A canceled save can still request cleanup

- **WHEN** a registered save fails with a canceled write context and the internal database is available
- **THEN** the failed file becomes eligible without waiting for the normal publication window
- **AND** if the immediate scheduling update fails, the original durable request survives with its previous deadline

#### Scenario: Storage temporarily refuses deletion

- **WHEN** the filesystem reports an error looking up or deleting the target
- **THEN** cleanup retains the request and retries until deletion succeeds or absence is confirmed, subject to the explicit abandonment rules of `storage-file-cleanup`

#### Scenario: Published file is deleted

- **WHEN** deletion runs twice for a published file
- **THEN** both attempts succeed and the file is absent
- **AND** a namesake in the instance temporary folder remains untouched by those deletions

#### Scenario: Missing file is deleted

- **WHEN** the filesystem confirms that the target file is absent
- **THEN** deletion succeeds and creates no folder

#### Scenario: Storage folder does not exist during deletion

- **WHEN** the filesystem confirms that the selected folder is missing
- **THEN** deletion succeeds without recreating the folder or touching any other location

## REMOVED Requirements

### Requirement: Local storage supports separate temporary and data filesystems

**Reason**: Direct writes support separate mounts without moving a file between them. The rename and copy scenarios no longer apply.
**Migration**: Keep existing mount layouts. The destination alone must have space for its files.

### Requirement: Local storage deletion is idempotent

**Reason**: The two-path deletion contract included a staging file that direct writes never create.
**Migration**: Idempotent deletion now covers a single target. Only the startup sweep removes old staging files. Removal failures are retried at the next startup.

### Requirement: Local storage stages files before publication

**Reason**: Staging needs a second volume large enough for the archive and can double the write volume.
**Migration**: Use Databasus to determine readiness. Existing backups stay in place. Normal startup still attempts to clear the instance temporary folder.

### Requirement: Local storage connection tests exercise the temporary and storage folders

**Reason**: Local saves now depend only on the destination.
**Migration**: The container checks the instance temporary folder separately at startup.

# Spec Delta

## ADDED Requirements

### Requirement: Recovery state survives process termination on local installation storage

On Linux and Windows, recovery requires one local volume that supports atomic replacement and private access for recovery state and the live key. Recovery SHALL replace the journal, staged master key and live master key as complete files. If the process stops, each destination SHALL retain its previous contents or absence until replacement succeeds and contain the complete new bytes afterwards. Startup SHALL finish an interrupted publication before serving the recovered installation.

#### Scenario: First creation stops before replacement

- **WHEN** the process stops during the temporary write or just before the first installation of the journal, staged key or live key
- **THEN** the destination remains absent

#### Scenario: Replacement of an existing file is interrupted

- **WHEN** the process stops during a temporary write or immediately before replacing an existing journal, staged key or live key
- **THEN** the destination retains the exact previous bytes

#### Scenario: The process stops just after replacement

- **WHEN** the process stops immediately after installing a journal, staged key or live key for the first time or replacing an existing one
- **THEN** the next process reads the complete new bytes

#### Scenario: Storage refuses atomic replacement

- **WHEN** the filesystem refuses to rename a complete temporary file over the journal, staged key or live key
- **THEN** recovery reports the error and leaves the destination intact
- **AND** recovery does not delete the destination or copy bytes over it as a fallback

#### Scenario: The internal database has switched and the key is pending

- **WHEN** the backend stops after switching the internal database and before installing the staged master key
- **THEN** the next successful start installs that key and completes the same operation once before serving recovered data
- **AND** root admin can restore a backup using a storage credential saved in the snapshot without uploading or confirming the archive again

#### Scenario: A restart cannot determine whether the internal database switched

- **GIVEN** startup recovery stopped after switching the internal database and before installing its key
- **WHEN** the next start cannot determine whether the switch occurred
- **THEN** it reports the error, refuses service and keeps the same publication pending with its staged key intact
- **AND** once the internal database is reachable, the next start completes that operation once without the original inputs

#### Scenario: Live key installation stops with a partial copy after the internal database switch

- **GIVEN** the internal database has switched and the complete staged key is available
- **WHEN** the process stops while writing a temporary copy for live key installation and the server restarts
- **THEN** each retry creates a fresh private copy of the complete staged key in the operation directory
- **AND** recovery leaves abandoned copies untouched until cleanup and preserves unrelated files beside the live key
- **AND** recovery installs the exact staged key and leaves the operator's original inputs unchanged
- **AND** successful cleanup removes all temporary key copies from that operation

#### Scenario: Key installation fails after Apply

- **WHEN** the running server accepts Apply, switches the internal database and cannot install the staged key
- **THEN** it reports the failure and exits without serving the recovered internal database with the old key
- **AND** it preserves the pending operation and the complete staged key
- **AND** after the cause is removed, restart completes that same operation exactly once before serving requests

#### Scenario: Startup cannot install the staged key

- **WHEN** a filesystem error prevents key installation after the internal database switch
- **THEN** startup reports the error, retains the pending operation and staged key and refuses to serve
- **AND** once the cause is removed the next start completes the same recovery with its matching key

### Requirement: Recovery status stays consistent during journal updates

The server SHALL serialize journal reads and updates within the running instance. Status polling SHALL return a complete recovery state and SHALL NOT cause a journal update to fail.

#### Scenario: Root admin polls recovery status during an update

- **WHEN** a status read and a journal update overlap
- **THEN** the server finishes the current read or update before starting the other
- **AND** a read that waits for a successful update sees the new state or a later complete state

### Requirement: Recovery creates no backup copy of the previous master key

Recovery SHALL leave the live key in place until atomic replacement and SHALL NOT save a separate copy of the key being replaced.

#### Scenario: Key installation fails before replacement on an initialized installation

- **WHEN** publication switches the internal database but cannot replace the existing live key
- **THEN** the original key remains intact at its installed location
- **AND** the pending operation holds the staged key for retry without a backup copy of the original key

### Requirement: Master key files remain private on Windows

Databasus SHALL restrict recovery staging, temporary key files and the installed recovered key to the runtime identity. It SHALL establish private access before writing key bytes or reusing staging. It SHALL verify private access to the installed key before recording completion.

#### Scenario: A parent directory grants another account read access

- **WHEN** recovery creates or replaces key files under a broadly readable parent directory
- **THEN** an unrelated unprivileged account cannot read the staged, temporary or installed key

#### Scenario: Recovery cannot secure a new key file

- **WHEN** recovery cannot verify ownership or restrict access before a key write
- **THEN** it refuses the write before writing any key bytes and leaves the destination unchanged

#### Scenario: Recovery cannot verify private access after installing the key

- **WHEN** the live key has been replaced but verification of its ownership or private access fails
- **THEN** the server reports the error and refuses service with publication still pending and the complete staged key intact
- **AND** a later start completes the same operation once and serves requests only after verifying private access to the installed key

#### Scenario: Startup reopens staging with broad permissions

- **WHEN** recovery finds an existing directory and staged key that grant another account access
- **THEN** it verifies ownership and restricts access before reuse or refuses publication if either step fails

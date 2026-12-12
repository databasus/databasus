# Spec Delta

## ADDED Requirements

### Requirement: Recovery state survives process termination on local installation storage

On a local Linux filesystem and on Windows NTFS, recovery SHALL replace the journal and live master key as complete files. If the process stops, each destination SHALL retain its previous contents or absence until replacement succeeds and contain the complete new bytes afterwards. Startup SHALL finish an interrupted publication before serving the recovered installation.

#### Scenario: First creation stops before replacement

- **WHEN** the process stops while writing a temporary journal or master key, or just before installing it for the first time
- **THEN** the destination remains absent

#### Scenario: Replacement of an existing file is interrupted

- **WHEN** the process stops during a temporary write or immediately before replacing an existing journal or live master key
- **THEN** the destination retains the exact previous bytes

#### Scenario: The process stops just after replacement

- **WHEN** the process stops immediately after installing a journal or live master key for the first time or replacing an existing one
- **THEN** the next process reads the complete new bytes

#### Scenario: The database has switched and the key is pending

- **WHEN** the backend stops after switching the internal database and before installing the staged master key
- **THEN** the next successful start installs that key and completes the same operation once before serving recovered data
- **AND** the owner can use a credential saved in the snapshot without uploading or confirming the archive again

#### Scenario: Startup cannot install the staged key

- **WHEN** a filesystem error prevents key installation after the database switch
- **THEN** startup reports the error, retains the pending operation and staged key and refuses to serve
- **AND** once the cause is removed the next start completes the same recovery with its matching key

### Requirement: Master key files remain private on NTFS

Databasus SHALL restrict recovery staging, the retained previous master key, temporary key files and the installed recovered key to the runtime identity. It SHALL establish private access before writing key bytes or reusing staging and refuse publication if it cannot establish ownership or restrict access.

#### Scenario: A parent directory grants another account read access

- **WHEN** recovery creates or replaces key files under a broadly readable parent directory
- **THEN** an unrelated unprivileged account cannot read the staged, retained, temporary or installed key
- **AND** if private access cannot be established, recovery fails before writing key bytes

#### Scenario: Startup reopens staging with broad permissions

- **WHEN** recovery finds an existing directory and staged key that grant another account access
- **THEN** it verifies ownership and restricts access before reuse or refuses publication if either step fails

#### Scenario: Restart finds a partial temporary master key

- **WHEN** restart finds a private regular file owned by the runtime identity with exactly one hard link at the temporary key location, and neither configured recovery input uses that location
- **THEN** it discards the partial file and installs a fresh private copy of the exact staged key
- **AND** the completed recovery leaves no temporary copy beside the live key

#### Scenario: An unsafe entry occupies the temporary master key location

- **WHEN** the reserved location contains a symbolic link, reparse point, directory or file with an unexpected owner
- **THEN** startup reports the cause and leaves the entry and any link target untouched
- **AND** it preserves the pending operation and staged inputs and refuses to serve

#### Scenario: Another account can read the temporary master key

- **WHEN** the runtime identity owns the leftover regular file at the temporary key location but another account can read it
- **THEN** startup reports a permissions error and preserves the file without changing its contents or permissions
- **AND** it keeps the pending operation and staged inputs intact and refuses to serve

#### Scenario: Another hard link names the temporary master key

- **WHEN** a private regular file owned by the runtime identity at the temporary key location has multiple hard links
- **THEN** startup reports a hard-link error and preserves every link and the file contents
- **AND** it keeps the pending operation and staged inputs intact and refuses to serve

#### Scenario: A configured input occupies the temporary key location

- **WHEN** restart finds that the configured archive or configured source key refers to the temporary key location during pending publication
- **THEN** startup reports the input conflict before deleting, truncating or replacing the entry
- **AND** it preserves both configured inputs, the pending operation and its staged inputs and refuses to serve

# Spec Delta

## MODIFIED Requirements

### Requirement: Application updates preserve user data

Desktop SHALL resolve the UI, client tools and remote SQLite readers from the installation regardless of the working directory. Read and execute access SHALL suffice there. All local state except the current user's OS startup entry SHALL stay in the selected profile with the recovery journal and master key on the same local volume. Both locations support spaces and Unicode.

#### Scenario: Foreign working directory

- **WHEN** the working directory has competing resources and the installation is read-only
- **THEN** the backend serves the installed UI and runs installed tools.
- **AND** Local backups, temporary files, queues, logs, recovery state and keys stay in the profile.

#### Scenario: Register startup at sign-in

- **WHEN** Desktop registers itself with the OS
- **THEN** the startup entry contains only launch information, with no profile data or secrets.

#### Scenario: Incremental backup after recovery

- **WHEN** a recovered Desktop installation decrypts the previous physical backup manifest without `pg_basebackup` installed
- **THEN** it creates `backup_manifest` only in the profile's temporary area.
- **AND** Failure removes the file and its temporary subdirectory.

#### Scenario: Updated application directory

- **WHEN** Electron launches a new version from another directory with the original profile
- **THEN** the backend uses the new UI and tools and retains access to the master key, accounts and local backups.

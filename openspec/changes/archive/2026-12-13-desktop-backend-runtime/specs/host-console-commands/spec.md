# Host console commands

## ADDED Requirements

### Requirement: The Desktop storage probe needs only a data directory

In Desktop mode `--test-storage` SHALL use the default profile or the directory selected by `--desktop-profile <directory>`. It SHALL NOT read `desktop.json` or the profile's `.env`, load database settings or require the UI or clients.

#### Scenario: Default profile

- **WHEN** an operator runs only `--test-storage` with a writable default profile and no settings
- **THEN** the command saves and deletes its probe file there and exits successfully.

#### Scenario: Empty profile

- **WHEN** an operator runs `--desktop-profile <directory> --test-storage` with a writable profile, no `desktop.json` and no running PostgreSQL
- **THEN** the command saves and deletes its file in that profile and succeeds without a database connection.

#### Scenario: Damaged settings

- **WHEN** the selected directory is writable but `desktop.json` is unreadable or malformed
- **THEN** `--test-storage` successfully writes and deletes a file without reading settings.


### Requirement: Account commands use the selected Desktop profile

After validating arguments, account and settings commands SHALL use the same database, master key and recovery journal as the backend. The current user's profile is the default. `--desktop-profile <directory>` selects another directory. Command priority, recovery checks and shutdown order SHALL stay unchanged. Commands SHALL ignore the profile's `.env`. Help SHALL require no profile.

#### Scenario: Explicit selection

- **WHEN** an administrator runs `--desktop-profile <directory> --list-admins` and the default profile has different administrators
- **THEN** the command lists only the selected installation's administrators and leaves the default profile unchanged.

#### Scenario: List administrators without application resources

- **WHEN** an administrator runs `--list-admins` with a valid default profile, no recovery in progress and no clients or UI
- **THEN** the command lists the installation's administrators and succeeds without opening a port or starting background jobs.

#### Scenario: Unreadable telemetry settings

- **WHEN** an administrator runs `--list-admins` with an otherwise valid profile and an unreadable `.env`
- **THEN** the command lists administrators and succeeds without a telemetry warning.

#### Scenario: Unfinished recovery

- **WHEN** a password reset targets a profile where Apply was accepted but database and key replacement is unfinished
- **THEN** the command fails before initialization, instructs the operator to start the server and leaves accounts, journal and key intact.

#### Scenario: Missing arguments

- **WHEN** an operator selects an unreadable profile and requests an authenticator reset without an email address
- **THEN** the command reports the missing email before loading the profile.

#### Scenario: Help request

- **WHEN** an operator requests help with an unreadable profile
- **THEN** help explains `--desktop-profile` and the program exits successfully.

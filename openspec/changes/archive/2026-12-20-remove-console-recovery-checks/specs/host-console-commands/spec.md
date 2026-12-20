# Spec Delta

## MODIFIED Requirements

### Requirement: Database-opening console commands run outside recovery

Operators SHALL run console commands that open the internal database outside recovery. Commands SHALL skip the recovery journal and comparisons against its recorded key. Concurrent execution is unsupported. After an interrupted recovery, operators SHALL let server startup finish recovery before running a command. Mounted-file recovery targets SHALL defer account creation until recovery succeeds. Ordinary console commands beside a running server remain supported outside recovery.

#### Scenario: Command beside a running server outside recovery

- **WHEN** an operator runs a password reset beside a running server with no recovery in progress
- **THEN** the command retains its ordinary behavior and the server remains available

### Requirement: Account commands use the selected Desktop profile

After validating arguments, account and settings commands SHALL use the same database and master key as the backend. The current user's profile is the default. `--desktop-profile <directory>` selects another directory. Command priority and shutdown order SHALL stay unchanged. Commands SHALL ignore the profile's `.env`. Help SHALL require no profile.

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

- **WHEN** an operator needs to reset a password after an interrupted installation recovery
- **THEN** the operator starts Desktop to finish recovery before running the reset
- **AND** the command itself neither checks the recovery journal nor resumes the operation

#### Scenario: Missing arguments

- **WHEN** an operator selects an unreadable profile and requests an authenticator reset without an email address
- **THEN** the command reports the missing email before loading the profile.

#### Scenario: Help request

- **WHEN** an operator requests help with an unreadable profile
- **THEN** help explains `--desktop-profile` and the program exits successfully.

## REMOVED Requirements

### Requirement: Console commands leave recovery state intact

**Reason**: Commands have no recovery responsibilities. They no longer inspect or validate the journal before initialization.

**Migration**: Use normal server startup to detect unreadable recovery state.

### Requirement: Console commands refuse recorded unfinished publication

**Reason**: Operators control when to run commands. A console process cannot guarantee exclusion during recovery.

**Migration**: Finish an interrupted recovery by starting the server before using account commands. Do not rely on a command refusing to run.

### Requirement: Console startup verifies the recorded published key

**Reason**: Server startup owns the comparison with the key recorded in the recovery journal.

**Migration**: Use server startup to verify the recovered installation. Ordinary key access requirements still apply to commands.

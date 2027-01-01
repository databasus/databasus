# Spec Delta

## MODIFIED Requirements

### Requirement: Account commands use the selected Desktop profile

After validating arguments, account and settings commands SHALL use the same database and master key as the backend. The current user's profile is the default. `--desktop-profile <directory>` selects another directory. Command priority and shutdown order SHALL stay unchanged. Commands SHALL ignore the profile's `.env` except for `IS_DISABLE_ANONYMOUS_TELEMETRY` solely to control local usage flags. Help SHALL require no profile.

#### Scenario: Explicit selection

- **WHEN** an administrator runs `--desktop-profile <directory> --list-admins` and the default profile has different administrators
- **THEN** the command lists only the selected installation's administrators and leaves the default profile unchanged.

#### Scenario: List administrators without application resources

- **WHEN** an administrator runs `--list-admins` with a valid default profile, no recovery in progress and no clients or UI
- **THEN** the command lists the installation's administrators and succeeds without opening a port or starting background jobs.

#### Scenario: Unreadable telemetry settings

- **WHEN** an administrator runs `--list-admins` with an otherwise valid profile and an unreadable `.env`
- **THEN** the command lists administrators and succeeds without a telemetry warning.

#### Scenario: Console issues a personal token

- **WHEN** an operator issues a personal token through the console
- **THEN** the command records issuance locally only if both the process and profile allow reporting
- **AND** it silently skips collection if the setting cannot be determined and never starts or sends a report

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

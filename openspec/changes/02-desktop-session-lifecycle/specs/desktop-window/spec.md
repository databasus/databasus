# Spec Delta

## MODIFIED Requirements

### Requirement: One window per profile

Desktop SHALL start its bundled services from a read-only installation and load the existing interface only when the services are ready. Manual launch SHALL show the window. Login startup SHALL keep it hidden unless the user asks to open it. Closing the window SHALL hide it and keep scheduled work running.

#### Scenario: Reopen while running
- **WHEN** the user launches Desktop manually again during startup or after hiding the window
- **THEN** show and focus the same window when ready without starting another server

#### Scenario: Use the tray
- **WHEN** the user chooses Open Databasus from the tray
- **THEN** restore and focus the hidden window

#### Scenario: Quit or startup failure
- **WHEN** the user quits from the tray or startup fails
- **THEN** close the window, stop the backend before PostgreSQL and report failures with a safe recovery step specific to the failed stage and the relevant service log paths when available

#### Scenario: The OS ends the session
- **WHEN** the OS terminates Desktop during logout
- **THEN** allow the session to end without requiring a graceful shutdown
- **AND** on next launch apply ordinary startup recovery and the interrupted backup rules in `logical-backup-outcome`

## ADDED Requirements

### Requirement: Start Desktop at sign-in

On Windows and Linux each primary launch of packaged Desktop SHALL check the current user's OS startup entry and create it only if absent, regardless of Databasus account setup, databases or schedules. It SHALL offer no prompt or in-app setting. Development and automated test launches MUST leave the user's login items untouched.

#### Scenario: Sign in after first launch
- **WHEN** the user signs into a new graphical session after opening Desktop even once
- **THEN** the enabled login entry starts the local services in the background without showing the workspace

#### Scenario: Existing startup entry
- **WHEN** Desktop starts with its startup entry present, even if disabled in the OS
- **THEN** leave the entry unchanged

#### Scenario: Repeated launches
- **WHEN** a login launch reaches an existing instance
- **THEN** leave window visibility unchanged and create no duplicate startup entry or services

#### Scenario: Startup entry check or creation fails
- **WHEN** Desktop cannot check or create its startup entry
- **THEN** continue startup, log the failure without secrets and wait until the next primary launch to check again

### Requirement: Limit startup entries to the application

Desktop MUST create startup entries only for its own executable and fixed background argument for the current user. It MUST preserve unrelated entries and avoid writing through links to other files.

#### Scenario: An unsafe startup entry
- **WHEN** an existing destination redirects writes to an unrelated file
- **THEN** leave the target untouched and report the failure through the same safe log warning

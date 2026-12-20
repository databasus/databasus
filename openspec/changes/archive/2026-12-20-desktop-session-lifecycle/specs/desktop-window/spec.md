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

## ADDED Requirements

### Requirement: Start Desktop at sign-in

On Windows and Linux each primary launch of packaged Desktop SHALL enable startup at sign-in for the current OS user, regardless of Databasus account setup, databases or schedules. It SHALL offer no prompt or in-app setting. Development and automated test launches MUST leave the user's login items untouched.

#### Scenario: Sign in after first launch

- **WHEN** the user signs into a new graphical session after opening Desktop even once
- **THEN** the enabled login entry starts the local services in the background without showing the workspace

#### Scenario: Refresh the startup entry

- **WHEN** Desktop starts after the user disables or removes its startup entry or moves the application
- **THEN** register one enabled entry for the current executable

#### Scenario: Repeated launches

- **WHEN** a login launch reaches an existing instance
- **THEN** leave window visibility unchanged and create no duplicate startup entry or services

#### Scenario: Registration reports a failure

- **WHEN** the OS integration reports a registration error
- **THEN** log a warning without secrets, continue startup and retry only on the next primary launch

### Requirement: Limit startup entries to the application

Desktop MUST update only its own startup entry for the current user, using its current executable and a fixed background argument. It MUST preserve unrelated entries and avoid writing through links to other files.

#### Scenario: An unsafe startup entry

- **WHEN** an existing destination redirects writes to an unrelated file
- **THEN** leave the target untouched and report the failure through the same safe log warning

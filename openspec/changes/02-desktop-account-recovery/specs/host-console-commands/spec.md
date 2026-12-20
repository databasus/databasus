# Spec Delta

## ADDED Requirements

### Requirement: Desktop accepts account commands from a terminal

On Linux and Windows the Desktop executable SHALL accept `--list-admins`, `--create-user`, `--new-password`, `--reset-2fa` and `--disable-2fa` for a running Desktop profile, preserving the backend's arguments, priority, effects, output and exit status. A command SHALL neither open nor focus a window, start an HTTP service or schedule work. A launch without a command retains ordinary window behavior.

#### Scenario: Argument errors precede profile access

- **WHEN** an operator selects an unreadable profile and runs `--reset-2fa` without `--email`
- **THEN** Desktop reports the missing address before accessing the profile, even when Desktop is closed
- **AND** requesting help on that profile prints usage and succeeds without profile access

#### Scenario: Recover access at the sign-in window

- **WHEN** an owner lists administrators and changes the password for one listed address while Desktop is open
- **THEN** the terminal shows the addresses and reports success
- **AND** the same window rejects the old password and accepts the new one subject to the account's second factor

#### Scenario: Lost authenticator

- **WHEN** the owner runs `--reset-2fa` for one account
- **THEN** that account loses its authenticator and recovery codes, other accounts retain theirs and the installation policy still applies

#### Scenario: Disable the installation requirement

- **WHEN** the owner runs `--disable-2fa`
- **THEN** the installation stops requiring a second factor and connected authenticators remain attached

#### Scenario: Windows terminal reports failure

- **WHEN** an operator requests a password reset for an unknown address in PowerShell
- **THEN** the terminal receives a diagnostic and nonzero exit status without changing any account

### Requirement: Desktop commands respect profile and service ownership

The Desktop launcher SHALL execute account commands only while the selected profile is running. It MUST verify ownership of both local services before execution. It MUST NOT start or stop services, change profile settings, contact competing listeners or expose passwords or recovery secrets in output or logs.

#### Scenario: Desktop is closed

- **WHEN** the operator invokes a valid account command for a stopped profile
- **THEN** the launcher exits nonzero and tells the operator to start Desktop and retry
- **AND** the profile and accounts remain unchanged even if another profile is running

#### Scenario: Create an account with the window hidden

- **WHEN** the operator runs `--create-user` with Desktop in the tray
- **THEN** the command creates the account and exits successfully without showing the window
- **AND** the new account can sign in when the operator reopens the window

#### Scenario: Use a running profile

- **WHEN** a command selects an open profile with `--desktop-profile`
- **THEN** it uses only that profile's database and leaves both services running

#### Scenario: Cannot establish ownership

- **WHEN** the owner of either saved port cannot be verified for the selected profile
- **THEN** the command reports an error and exits nonzero without connecting to or stopping the listener

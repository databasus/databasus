## Purpose

Defines how users open the local workspace, run scheduled work in the background and quit safely.

## ADDED Requirements

### Requirement: One window per profile

Desktop SHALL start bundled services offline as an ordinary user from a read-only installation. The existing registration, key export and workspace screens SHALL open only after readiness. Closing the window SHALL keep scheduled work running.

#### Scenario: Reopen while running
- **WHEN** the user launches Desktop again during startup or after hiding the window
- **THEN** show and focus the same window when ready without starting another server

#### Scenario: Use the tray
- **WHEN** the user chooses the window action or the available logs action
- **THEN** respectively restore and focus the hidden window or open the current installation's logs folder

#### Scenario: Quit or startup failure
- **WHEN** the user quits from the tray or startup fails
- **THEN** close the window, stop the backend before PostgreSQL and report failures with safe details and a log location when available

### Requirement: Isolate the signed-in workspace

Desktop MUST sandbox the window, isolate page scripts, restrict access to the ready local origin and allow external opening only for a trusted user click on https://github.com/databasus/databasus. Scripted attempts MUST be blocked.

#### Scenario: A foreign destination is requested
- **WHEN** the page attempts a foreign request, navigation or popup
- **THEN** block transmission and leave the original window in place

#### Scenario: Reopen after a port change
- **WHEN** Desktop reopens with a different HTTP port
- **THEN** preserve a valid session and reopen the remembered workspace if accessible, falling back to an accessible workspace when needed
- **AND** require sign-in for a revoked session

#### Scenario: Backend exits unexpectedly
- **WHEN** the local service exits
- **THEN** revoke page access and close connections before reporting the failure

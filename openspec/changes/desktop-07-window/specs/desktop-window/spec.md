## Purpose

Defines how users open the local workspace, run scheduled work in the background and quit safely.

## ADDED Requirements

### Requirement: One window per profile

Desktop SHALL start bundled services offline as an ordinary user from a read-only installation. The existing registration, key export and workspace screens SHALL open only after readiness. Closing the window SHALL keep scheduled work running.

#### Scenario: Reopen while running
- **WHEN** the user launches Desktop again during startup or after hiding the window
- **THEN** show and focus the same window when ready without starting another server

#### Scenario: Use the tray
- **WHEN** the user chooses Open Databasus from the tray
- **THEN** restore and focus the hidden window

#### Scenario: Quit or startup failure
- **WHEN** the user quits from the tray or startup fails
- **THEN** close the window, stop the backend before PostgreSQL and report failures with safe details and a log location when available

### Requirement: Isolate the signed-in workspace

Desktop MUST sandbox the window, isolate page scripts and limit page requests and navigation to the ready local origin. Only a trusted user click on an external HTTPS link may launch the system browser.

#### Scenario: Follow a link
- **WHEN** the user clicks an internal link
- **THEN** follow it within Desktop
- **WHEN** the user clicks an external HTTPS link to any domain
- **THEN** open the destination in the system browser and leave the Desktop window unchanged

#### Scenario: Block other external access
- **WHEN** the page attempts a foreign request, navigation, popup or scripted link activation, or the user clicks an external link with another scheme
- **THEN** block the attempt without sending a request, launching an external application or changing the window

#### Scenario: Reopen after a port change
- **WHEN** Desktop reopens with a different HTTP port
- **THEN** preserve a valid session and reopen the remembered workspace if accessible
- **AND** require sign-in for a revoked session

#### Scenario: Backend exits unexpectedly
- **WHEN** the local service exits
- **THEN** revoke page access and close connections before reporting the failure

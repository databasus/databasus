## ADDED Requirements

### Requirement: Private Desktop profile preparation

The launcher MUST establish owner-only storage for settings, logs and browser data before writing secrets. It SHALL preserve an owner-controlled regular `.env` with one link inside the private profile, including mode `0644`. The backend handles telemetry read failures.

#### Scenario: Refuse unsafe storage
- **WHEN** the selected profile, browser session data directory or sensitive destination is redirected or accessible to another account
- **THEN** refuse access before writing through it and leave the destination unchanged

#### Scenario: Reject damaged settings
- **WHEN** settings are unreadable, invalid or ambiguous, including duplicate or incorrectly cased fields
- **THEN** name the settings problem without displaying secrets or replacing the file

### Requirement: Desktop selects free ports

The launcher SHALL prefer saved free ports and choose distinct replacements from 47300 through 47499 on IPv4 loopback for stopped services. It MUST NOT contact a competing listener.

Every reassignment MUST preserve the password and publish the settings atomically only after confirming the switch is safe.

#### Scenario: First launch
- **WHEN** the launcher prepares a fresh profile and is authorized to publish
- **THEN** atomically publish valid desktop.json settings with two distinct available IPv4 loopback ports in 47300–47499 and a random nonempty password

#### Scenario: An application owns a saved port
- **WHEN** one stopped service's saved port is occupied
- **THEN** retain the other free port and password, and propose a free replacement without publishing it until safe to switch

#### Scenario: No pair is available
- **WHEN** there are too few free ports
- **THEN** report the conflict before launching services or changing settings

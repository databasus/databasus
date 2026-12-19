## ADDED Requirements

### Requirement: Windows Desktop runs under an ordinary account

Windows x64 Desktop SHALL provide the same single-instance, shutdown and recovery protections as Linux under an ordinary account. Installation and profile paths MUST support spaces and Unicode.

#### Scenario: Open and reopen from a Unicode path
- **WHEN** the installation and profile paths contain spaces and Unicode and the user starts the relocated application, quits and reopens it
- **THEN** run the bundled services and reopen the same private workspace without writing beside the executable

#### Scenario: Reopen after the launcher exits
- **WHEN** the launcher exits while the backend finishes an accepted request or a WAL reset is still running
- **THEN** refuse competing launches before changing the profile or starting services and explain that the profile is in use and the user can try again shortly
- **AND** allow reopening once the profile is released

### Requirement: Windows Desktop uses private local resources

The Windows launcher MUST require a fully qualified local application data root and owner-only access to private profile data.

#### Scenario: Reject an invalid default location
- **WHEN** the launcher's `LOCALAPPDATA` is missing, empty, relative, drive-less or nonlocal
- **THEN** refuse startup before changing the filesystem

#### Scenario: Reject insecure Windows storage
- **WHEN** the profile, browser session directory or a sensitive destination is redirected or accessible to another account
- **THEN** refuse before creating secrets and leave the destination, any redirection target and their permissions untouched

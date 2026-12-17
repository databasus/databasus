## ADDED Requirements

### Requirement: Windows Desktop uses private local resources

Windows x64 Desktop MUST provide the same single-instance, shutdown and recovery protections as Linux under an ordinary account. It SHALL work with spaces and Unicode in installation and profile paths without requiring alternate short names.

#### Scenario: Open and reopen from a Unicode path
- **WHEN** the user runs the relocated application on a system without short names
- **THEN** run the bundled services and reopen the same private workspace without writing beside the executable

#### Scenario: Reject insecure Windows storage
- **WHEN** the data root is relative, drive-less or nonlocal (including a network share), or the profile or browser session data directory is redirected or accessible to another account
- **THEN** refuse before creating secrets and leave the destination and its permissions untouched

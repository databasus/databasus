## ADDED Requirements

### Requirement: Illustrated recovery guide

Each localized FAQ SHALL show which S3 object to download and where to recover it on the exact source release.

#### Scenario: Find the file and recovery action

- **WHEN** an administrator opens the guide on a phone or desktop
- **THEN** illustrations identify the full .dbbackup name, Download and recovery in settings before and after backup setup
- **AND** describe the onboarding option and how older versions use settings or startup recovery

#### Scenario: Split backup

- **WHEN** storage contains a .dbbackup.parts list
- **THEN** explain how to check the numbered parts and join only those bytes in order on Linux, macOS and Windows
- **AND** cover a single part and the default 10 GiB upload limit

## ADDED Requirements

### Requirement: Recovery from setup choice

Root admin SHALL use the same recovery dialog and permissions during onboarding and in settings.

#### Scenario: Recover before exporting a key

- **WHEN** root admin opens recovery during setup
- **THEN** the dialog points to the .dbbackup in storage and links to the localized FAQ for split copies
- **AND** settings retains its guidance about Recent backups
- **AND** upload requires a file and source key, with guidance beside missing fields, including when a failed replacement clears both inputs

#### Scenario: Return to setup

- **WHEN** root admin cancels before replacement
- **THEN** the choice stays pending and reopening starts with empty inputs

### Requirement: Confirm replacement

The dialog SHALL require explicit consent and any configured second factor before replacing the installation.

#### Scenario: Review the snapshot

- **WHEN** preparation succeeds
- **THEN** show the snapshot date, source version and effects on accounts, settings, history and the current key
- **AND** warn to stop the old server and offer “Replace this installation” only after confirmation and while cancellation is idle

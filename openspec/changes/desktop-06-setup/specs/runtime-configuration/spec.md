## ADDED Requirements

### Requirement: Only fresh installations may create Desktop data

The launcher MUST authorize first setup only in a fresh profile. Only that launch may create the internal database, initial schema and master key. A telemetry preference alone SHALL NOT count as an installation.

#### Scenario: A recovery journal exists
- **WHEN** the Desktop backend receives first-launch permission with an existing recovery journal
- **THEN** refuse before database creation or journal processing and leave the recorded operation and installation untouched

#### Scenario: Setup completes
- **WHEN** the first managed launch succeeds
- **THEN** reopen the same installation with its existing key, migration history and data

#### Scenario: Setup was interrupted
- **WHEN** a later launch or database command finds unfinished setup
- **THEN** refuse before database access, preserve the profile, remove leftover temporary credentials on launcher restart and explain how to keep the folder and start fresh

### Requirement: Reopen cannot replace lost credentials

After resolving any accepted recovery, Desktop MUST verify the existing migration history and master key before migrating. Reopen MUST use the validated master key without creating another.

#### Scenario: An installation lost its key or history
- **WHEN** the resulting installation lacks a usable owner-only, unlinked master key or migration history
- **THEN** refuse startup without initializing a replacement

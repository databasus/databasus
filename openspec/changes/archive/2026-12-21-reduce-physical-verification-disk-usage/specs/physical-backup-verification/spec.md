# Spec Delta

## ADDED Requirements

### Requirement: Staged verification releases temporary copies between phases

The agent SHALL extract the transfer as it arrives without saving an outer archive. It SHALL release each temporary backup archive after successful extraction and manifest validation, before unpacking the next. For a chain with incrementals, the agent SHALL keep the verified inputs until assembly succeeds and release them before preparing separate WAL. It SHALL release staged WAL after preparing its recovery copies and before starting PostgreSQL.

#### Scenario: An incremental chain with archived WAL

- **WHEN** an agent verifies a FULL and two incrementals followed by archived WAL
- **THEN** assembly has all three verified directories and no backup archives
- **AND** recovery has the assembled cluster, required WAL, history and timeline information without the three input directories or staged WAL

#### Scenario: A FULL with or without separate WAL

- **WHEN** a restore set contains a FULL and no incrementals
- **THEN** the verified FULL becomes the cluster without another full copy
- **AND** the same source, manifest, recovery target, connectivity and page checksum checks apply as for an assembled cluster

#### Scenario: An invalid FULL passes file checksum verification

- **WHEN** a FULL has valid file checksums but its manifest identifies a different source system from the control file
- **THEN** verification rejects the backup before starting PostgreSQL

#### Scenario: An incremental is supplied as the only FULL

- **WHEN** the only backup passes its manifest check but its backup label identifies it as an incremental
- **THEN** verification rejects it as an invalid base backup before starting PostgreSQL

### Requirement: Staged verification checks transfer integrity before use

A staged agent SHALL require a complete transfer and validate the transfer checksums for all delivered artifacts before unpacking backups. It SHALL reject incomplete input before starting PostgreSQL. A complete transfer SHALL include the TAR end blocks. Local errors reading or removing temporary files SHALL remain distinguishable from invalid backup data. A completed transfer with a checksum mismatch SHALL fail verification as a backup failure.

#### Scenario: Completed transfer contains damaged bytes

- **WHEN** any backup, manifest, WAL, history or target metadata differs from its transfer checksum
- **THEN** verification fails before unpacking a backup or starting PostgreSQL

#### Scenario: A complete checksum list omits a delivered file

- **WHEN** a completed transfer includes a WAL segment absent from its checksum list
- **THEN** the agent rejects the transfer before unpacking any backup

### Requirement: Cleanup is confined to disposable verification files

Staged cleanup SHALL remove only the agent's temporary copies in the verification container. It SHALL preserve storage objects and any archive supplied to manual recovery. A cancellation or failure SHALL discard the attempt's temporary files without weakening the existing cancellation, retry or disk enforcement rules.

#### Scenario: Manual recovery verifies a local archive

- **WHEN** a user restores from a local TAR with manifest verification enabled
- **THEN** the supplied archive remains unchanged and available for another restore

#### Scenario: A transfer member points outside the working directory

- **WHEN** an archive member attempts to write outside the disposable staging directory through its name or a link
- **THEN** extraction fails without writing or deleting anything outside that directory

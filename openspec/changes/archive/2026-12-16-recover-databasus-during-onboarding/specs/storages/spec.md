## ADDED Requirements

### Requirement: Downloadable Databasus backups in S3

S3 and compatible destinations SHALL store new encrypted Databasus backups up to and including 5 GiB as a single .dbbackup object. The stored size must match the prepared archive.

#### Scenario: Multipart upload

- **WHEN** a Databasus archive exceeds 16 MiB and fits the limit
- **THEN** downloading the object directly yields the same archive as downloading from history

#### Scenario: Larger archives

- **WHEN** a Databasus backup exceeds 5 GiB
- **THEN** keep numbered parts and the .parts manifest, with existing read and deletion behavior

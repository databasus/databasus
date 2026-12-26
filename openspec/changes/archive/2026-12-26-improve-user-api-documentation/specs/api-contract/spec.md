## ADDED Requirements

### Requirement: The user contract explains how to make a request

Each user operation SHALL have a concise summary and description. The contract SHALL explain the choices a caller needs to make beyond the JSON types, including conditional inputs, significant omissions, destructive effects and how to interpret success or a `Problem` code. Descriptions SHALL agree with the accepted requests and responses.

#### Scenario: Choosing a verification target

- **WHEN** a caller reads `startVerification` and its request schema
- **THEN** they can tell to send exactly one of `backupId` for a logical or physical backup and `walSegmentId` for a physical recovery point
- **AND** they can distinguish a queued verification from a successful restore check and identify how to follow it

#### Scenario: Reassigning backup storage

- **WHEN** a caller reads the backup configuration update before moving backups from A to B
- **THEN** the contract explains that clearing the list preserves copies, assigning only B can remove the last copy in A, and saving with both destinations does not mean copying has finished
- **AND** it identifies how to check the impact of removal before saving

#### Scenario: Interpreting a storage test

- **WHEN** a caller looks up how to test saved S3 settings
- **THEN** they can identify the required revision, the `storage_test_changed` error for a stale revision and the connection result to inspect even on HTTP 200

### Requirement: The user contract explains when saved secrets are reused

The documentation for settings with write-only credentials SHALL explain when to omit a field to retain its value, when to supply it again and how a supported change removes a credential. It SHALL distinguish omitted fields from explicit values wherever the server treats them differently.

#### Scenario: Editing an S3 destination

- **WHEN** a caller consults the storage update and S3 settings
- **THEN** the contract explains that renaming the storage allows both keys to be omitted and changing the endpoint requires both keys again

### Requirement: Docker operators can read the installed contract locally

The runtime image SHALL include a readable copy of the complete user OpenAPI document in the application directory, identical to the document served by that build.

#### Scenario: Reading the contract without network access

- **WHEN** an operator reads `openapi.yaml` in the container's application directory
- **THEN** its bytes match the user contract published by the same release

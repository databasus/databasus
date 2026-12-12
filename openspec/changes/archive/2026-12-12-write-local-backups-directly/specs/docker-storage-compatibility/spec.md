# Spec Delta

## MODIFIED Requirements

### Requirement: Startup validates storage through required operations

Startup SHALL attempt to prepare the data root, PostgreSQL data, temporary and backup paths with the selected identity and required modes. A failed ownership or mode change SHALL NOT stop startup when the selected account can still perform every required operation.

Startup SHALL run the main Databasus binary with `--test-storage` under the selected account before starting PostgreSQL or the Databasus application. The command SHALL run the same write, sync, close and remove check independently in the temporary and backup folders, with a unique file in each. The backup probe SHALL share the configured local storage's file operations. Startup SHALL also verify the operations required for PostgreSQL data and Databasus control files. A failed check SHALL stop startup before PostgreSQL or the Databasus application runs. Startup SHALL NOT start or wait for a separate cache service.

#### Scenario: A probe fails after creating a file

- **WHEN** either startup probe fails after creating its file, including a partial write in the backup folder
- **THEN** the command attempts to remove each file it created, leaves no probe where removal succeeds and fails with the original error
- **AND** it reports any cleanup failure alongside the original error and leaves pre-existing files untouched
- **AND** cleanup requires neither an internal database nor a running deletion job

#### Scenario: Filesystem denies metadata changes but permits operations

- **WHEN** a mounted filesystem rejects ownership or mode changes but the selected account can perform all required operations
- **THEN** the container starts successfully

#### Scenario: Selected identity creates missing service directories

- **WHEN** container root cannot create a required directory but the selected account can create it
- **THEN** startup creates the directory as the selected account and continues

#### Scenario: Backup publication is not permitted

- **WHEN** the selected account cannot write directly to the backup path
- **THEN** the container exits before starting the application
- **AND** the English error names the affected path, required operation, effective user and group IDs and `https://databasus.com/advanced-config/#docker-storage-permissions`

#### Scenario: Only the temporary path refuses writes

- **WHEN** the backup destination is writable but the selected account cannot write the required temporary file
- **THEN** startup fails before PostgreSQL or the application starts
- **AND** the error identifies the temporary path, failed operation, effective user and group IDs and permissions documentation

#### Scenario: Mounted path is read-only

- **WHEN** any required mounted path is read-only
- **THEN** the container exits before starting PostgreSQL or the Databasus application
- **AND** the log provides the same identity and documentation details

#### Scenario: Data root cannot create control files

- **WHEN** temporary, backup and PostgreSQL data paths are writable but the data root cannot create a control file
- **THEN** the container exits before starting PostgreSQL or the Databasus application
- **AND** the English error identifies the data root and required operation

#### Scenario: Container starts its bundled services

- **WHEN** storage validation succeeds
- **THEN** startup proceeds directly to embedded PostgreSQL and the Databasus application without a cache-service readiness step

### Requirement: One filesystem suite runs locally and in CI

The repository SHALL provide `mise run test-filesystem` as the single entry point for the Docker filesystem suite. It SHALL build or accept a local candidate image and run the same cases locally and in CI. The suite SHALL sort every case into exactly one case group: `permissions`, `network`, `upgrades` or `lifecycle`. It SHALL run every group when no group or case is selected, the cases of one group when a group is selected, and a single case when a case is selected. An unknown group SHALL fail the run before any case starts.

CI SHALL build the candidate once and run each case group as its own check from that same candidate. The candidate SHALL pass between CI jobs only as a short-lived workflow artifact and SHALL NOT be pushed to or pulled from an image registry.

Each positive case SHALL start the real container and invoke `databasus --test-storage`, which exercises the same exclusive creation, write, sync, close and removal operations as the local storage provider. Each negative case SHALL assert the startup failure and its actionable error. Every case SHALL clean its containers, volumes, networks, mounts, and temporary files.

#### Scenario: Developer runs the complete suite

- **WHEN** a developer runs `mise run test-filesystem` without an image reference, a group or a case
- **THEN** the task builds a local candidate and runs every case group against it

#### Scenario: Developer runs one group

- **WHEN** a developer runs `mise run test-filesystem` with the `network` group selected
- **THEN** only the cases of the `network` group run

#### Scenario: An unknown group is selected

- **WHEN** a developer selects a case group that does not exist
- **THEN** the run fails with an error that names the group, and no case starts

#### Scenario: CI tests its candidate

- **WHEN** CI tests a commit
- **THEN** one job builds the candidate, each case group runs as its own check against that candidate, and no candidate image is pushed to or pulled from a registry

#### Scenario: A case allocates Docker resources

- **WHEN** the case succeeds or fails after resource allocation
- **THEN** the harness removes every resource created by that case

### Requirement: The matrix covers supported mount behavior

The suite SHALL cover an ext4 bind-mounted data root, a Docker named volume, separate temporary, backup, and PostgreSQL mounts, automatic and explicit runtime IDs, rejected backup and data-root permission layouts, CIFS numeric ownership and forced file modes, writable NFS with root squash, a container that cannot create Unix sockets, and upgrades from the covered earlier images. It SHALL verify one non-root numeric identity for all bundled services, runtime PostgreSQL authentication, the absence of a PostgreSQL Unix socket, and restrictive modes for generated credential files.

#### Scenario: Local Docker storage layouts

- **WHEN** the candidate uses an ext4 bind mount, named volume, or separate mounts
- **THEN** the container becomes healthy and the storage command saves and deletes its probe

#### Scenario: Temporary and backup paths use different filesystems

- **WHEN** the temporary and backup paths have different device IDs
- **THEN** the storage command checks the temporary folder separately and saves the backup probe directly in the backup folder
- **AND** both checks remove their own files

#### Scenario: CIFS maps numeric ownership

- **WHEN** a real CIFS fixture presents root ownership, numeric group ownership `999`, directory mode `0770`, and mount-enforced file modes
- **THEN** the container becomes healthy and completes the storage command
- **AND** startup skips the root user ID and writes through group `999`

#### Scenario: NFS data storage denies ownership changes to container root

- **WHEN** a root-squashed NFS data root has no backups directory, rejects ownership and mode changes, remains writable by the selected identity, and local mounts provide PostgreSQL and temporary storage
- **THEN** the selected identity creates the backups directory and the container becomes healthy
- **AND** the storage command succeeds without requiring ownership changes

#### Scenario: Container cannot create Unix sockets

- **WHEN** the container runs with Unix-socket creation denied for every process
- **THEN** the container becomes healthy and completes the storage command

#### Scenario: Mounted path denies required access

- **WHEN** a mounted path does not permit an operation required by the selected identity
- **THEN** startup fails with the documented actionable error

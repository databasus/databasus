# Spec Delta

## REMOVED Requirements

### Requirement: An unreachable restore container is reported with its cause

**Reason**: the agent no longer connects to the container's published port; it checks readiness with a query inside the container.
**Migration**: the requirement "An unreachable restored database is reported with its cause".

## ADDED Requirements

### Requirement: Restore containers have no network access

A restore runs code from the backup with the database superuser's rights. The verification agent SHALL create every restore container without a network, except loopback inside the container itself, and SHALL NOT publish container ports to the host. The agent SHALL access the restored database only through commands it runs inside the container.

#### Scenario: The container is created without a network

- **WHEN** the agent creates a restore container for a verification job
- **THEN** the container engine receives a request without a network and without published ports
- **AND** the container's processes have no network interfaces except loopback

#### Scenario: Code from the backup reaches neither the host nor outside addresses

- **WHEN** during the restore, code from the backup tries to connect to the agent host's address, to an address in the local network or to `169.254.169.254`
- **THEN** the connection is not established

#### Scenario: Verification succeeds without a network

- **WHEN** the agent claims a verification job for a valid PostgreSQL backup
- **THEN** it restores the backup, collects statistics of the restored database and reports a completed verification, even though the container has no network

### Requirement: An unreachable restored database is reported with its cause

If the database in the restore container has not answered the readiness query the agent runs inside the container before the readiness timeout expires, the verification SHALL fail. The failure message SHALL contain the error output of the last readiness query that finished before the timeout, for example about a refused connection or a rejected login. The failure message SHALL NOT contain the database password.

#### Scenario: The database never accepts connections

- **WHEN** the database in the restore container stays unreachable because it refuses every connection inside the container
- **THEN** the agent reports a failed verification
- **AND** the failure message says the readiness timeout expired and contains the error output of the last readiness query about the refused connection
- **AND** the failure message does not contain the database password

## MODIFIED Requirements

### Requirement: A missing CPU limit is announced and leaves other isolation intact

A restore runs code taken from the backup with database superuser rights, so a restore container without a CPU limit can use every CPU core on the host. The verification agent SHALL log a warning at startup when it will run restore containers without a CPU limit, and SHALL keep every other container isolation control in force.

#### Scenario: Startup warning on an unsupported host

- **WHEN** the Docker host reports at agent startup that it cannot enforce a CPU limit
- **THEN** the agent logs a warning that restore containers will run without a CPU limit and can use every CPU core on the host

#### Scenario: Other limits remain applied

- **WHEN** the agent creates a restore container without a CPU limit
- **THEN** the container still has the per-job memory limit, the process count limit, no capabilities, and runs as the image's unprivileged database user
- **AND** the container has no network and no published ports

### Requirement: Verification runs on Podman

The verification agent SHALL verify backups when its Docker endpoint is a rootful Podman engine reached through Podman's Docker-compatible API, including on a host that confines containers with AppArmor. A restore of a valid backup SHALL complete, a restore of a broken backup SHALL fail with the restore error, and in both cases the agent SHALL remove the containers it created for the job.

#### Scenario: Valid backup on Podman

- **WHEN** the agent's Docker endpoint is a rootful Podman engine
- **AND** the agent claims a verification job for a valid PostgreSQL backup
- **THEN** the agent reports the verification as completed with the restored database's statistics
- **AND** no container created for the job remains on the engine

#### Scenario: Broken backup on Podman

- **WHEN** the agent's Docker endpoint is a rootful Podman engine
- **AND** the agent claims a verification job for a backup that cannot be restored
- **THEN** the agent reports the verification as failed with the restore error
- **AND** no container created for the job remains on the engine

#### Scenario: Podman on a host with AppArmor

- **WHEN** the agent's Docker endpoint is a rootful Podman engine on a host where AppArmor confines containers and the container runtime has its own AppArmor profile
- **AND** the agent claims a verification job for a valid PostgreSQL backup
- **THEN** the database in the restore container starts and answers the query the agent runs inside the container
- **AND** the agent reports the verification as completed

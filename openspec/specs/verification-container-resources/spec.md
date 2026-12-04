# verification-container-resources Specification

## Purpose
Defines the resource limits the verification agent applies to each container that restores a backup, and how the agent adapts those limits to what the Docker host can enforce.

## Requirements

### Requirement: Restore containers are CPU-limited when the host supports it

The verification agent SHALL limit each restore container to the per-job CPU budget derived from the configured CPU total and the configured number of concurrent jobs, unless the Docker host reports that it cannot enforce a CPU limit.

#### Scenario: Host supports CPU limits

- **WHEN** the Docker host reports at agent startup that it can enforce a CPU limit
- **AND** the agent runs with a CPU total of 4 and 2 concurrent jobs
- **THEN** each restore container is limited to 2 CPU cores

#### Scenario: Host support cannot be determined

- **WHEN** the agent cannot read the Docker host's CPU limit support at startup
- **THEN** the agent limits each restore container to the per-job CPU budget, as on a host that supports the limit

### Requirement: Verification runs on hosts that cannot enforce a CPU limit

The verification agent SHALL create restore containers without a CPU limit when the Docker host reports at agent startup that it cannot enforce one. Verification on such a host SHALL proceed instead of failing at container creation.

#### Scenario: Host lacks CPU limit support

- **WHEN** the Docker host reports at agent startup that it cannot enforce a CPU limit
- **AND** the agent claims a verification job
- **THEN** the agent creates the restore container without a CPU limit
- **AND** the restore and verification proceed to their normal terminal status

#### Scenario: CPU budget still sizes the restore

- **WHEN** the Docker host cannot enforce a CPU limit
- **AND** the agent runs with a CPU total of 4 and 2 concurrent jobs
- **THEN** the agent's claim reports a CPU total of 4 and 2 concurrent jobs
- **AND** the assignment it receives names at most 2 parallel jobs, the per-job CPU budget
- **AND** the restore tool runs with exactly the number of parallel jobs the assignment names

### Requirement: A missing CPU limit is announced and leaves other isolation intact

A restore runs code taken from the backup with database superuser rights, so a restore container without a CPU limit can use every CPU core on the host. The verification agent SHALL log a warning at startup when it will run restore containers without a CPU limit, and SHALL keep every other container isolation control in force.

#### Scenario: Startup warning on an unsupported host

- **WHEN** the Docker host reports at agent startup that it cannot enforce a CPU limit
- **THEN** the agent logs a warning that restore containers will run without a CPU limit and can use every CPU core on the host

#### Scenario: Other limits remain applied

- **WHEN** the agent creates a restore container without a CPU limit
- **THEN** the container still has the per-job memory limit, the process count limit, no capabilities, and runs as the image's unprivileged database user
- **AND** the container has no network and no published ports

### Requirement: Restore containers run with reduced privileges

A restore runs code taken from the backup with database superuser rights. The verification agent SHALL start every restore container as the image's unprivileged database user, SHALL run its own commands inside the container as that user, SHALL leave the container's capability bounding set empty, so that even a process that reaches user ID 0 inside the container holds no capabilities, and SHALL mount no directory of the host into it. The agent SHALL request these settings from the container engine when it creates the container. It SHALL NOT fail a job because the engine describes the applied settings in a different form than the agent requested them.

#### Scenario: Container is created with reduced privileges

- **WHEN** the agent creates a restore container for a verification job
- **THEN** the container engine receives a request that starts the container as the image's unprivileged database user, drops all capabilities, adds none back and mounts no host directory

#### Scenario: Agent's commands run as the unprivileged user

- **WHEN** the agent runs a command inside a restore container, such as writing the backup into it, restoring it or measuring its disk usage
- **THEN** the agent's request names no user, so the command runs as the container's unprivileged database user

#### Scenario: Processes in the container hold no privileges

- **WHEN** a restore container created by the agent is running
- **THEN** its first process runs as a non-root user
- **AND** the capability bounding set of its processes is empty, so a process that gains user ID 0 inside the container still holds no capabilities

#### Scenario: Engine reports dropped capabilities as an explicit list

- **WHEN** the container engine reports the dropped capabilities of a restore container as a list of capability names instead of `ALL`
- **THEN** the agent proceeds with the restore and the verification reaches its normal terminal status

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

The restored cluster of a physical verification answers the readiness query only after recovery ends, and recovery lasts as long as WAL replay: the WAL after the backups of the restore set and the WAL inside the backups themselves. Therefore the readiness timeout SHALL NOT apply to it while the server process is alive. The wait SHALL end when the server answers, when the server process exits, or when the verification is cancelled. If the server process exits before it answers the readiness query, the verification SHALL fail. The failure message SHALL say that the server process exited during recovery, and the last lines of the server log SHALL go into the verification's diagnostic under its sanitizing and size-limit rules (spec `backup-verification`). If the verification is cancelled, the agent SHALL stop waiting and remove the container.

#### Scenario: The database never accepts connections

- **WHEN** the database in the restore container stays unreachable because it refuses every connection inside the container
- **THEN** the agent reports a failed verification
- **AND** the failure message says the readiness timeout expired and contains the error output of the last readiness query about the refused connection
- **AND** the failure message does not contain the database password

#### Scenario: Long WAL replay

- **WHEN** the WAL replay of a physical verification lasts longer than the readiness timeout, and the server process stays alive the whole time
- **THEN** after the readiness timeout expires, the agent does not report a timeout failure and keeps waiting
- **AND** when the server answers, the agent runs its post-restore queries, and the verification of a valid restore set is reported completed

#### Scenario: The server exits during recovery

- **WHEN** the server process of a physical verification exits during WAL replay
- **THEN** the agent reports a failed verification, and the failure message says that the server process exited during recovery
- **AND** the verification's diagnostic contains the last lines of the server log

#### Scenario: Cancellation during long WAL replay

- **WHEN** a member cancels a physical verification while its cluster replays WAL
- **THEN** the agent stops waiting and removes the verification container

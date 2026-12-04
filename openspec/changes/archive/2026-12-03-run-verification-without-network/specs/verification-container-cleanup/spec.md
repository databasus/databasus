# Spec Delta

## REMOVED Requirements

### Requirement: A retried verification is not blocked by leftovers of its earlier attempt

**Reason**: the agent no longer creates a network for an attempt, so a leftover of an earlier attempt can only be a container.
**Migration**: the requirement "A retried verification is not blocked by a leftover container of its earlier attempt".

### Requirement: A leftover that cannot be removed is reported as such

**Reason**: a leftover is now only a container, and the failure speaks of it rather than of a taken network name.
**Migration**: the requirement "A leftover container that cannot be removed is reported as such".

### Requirement: Agent startup removes orphaned networks

**Reason**: the agent no longer creates networks, so startup cleanup covers only containers.
**Migration**: the requirement "Agent startup removes leftover containers". `docker network prune --filter label=databasus.verification.agent_id` removes networks left by earlier agent versions.

### Requirement: Cleanup touches only the agent's own resources

**Reason**: cleanup covers only containers, and the agent does not remove networks at all.
**Migration**: the requirement "Cleanup touches only the agent's own containers".

## ADDED Requirements

### Requirement: A retried verification is not blocked by a leftover container of its earlier attempt

Before creating the container of a verification attempt, the verification agent SHALL remove every container it labeled with the same verification in an earlier attempt. A container that disappeared before the agent removed it SHALL count as removed. The agent SHALL NOT create networks for an attempt.

#### Scenario: An earlier attempt left a container

- **WHEN** an earlier verification attempt left its container on the Docker host
- **AND** the server assigns the same verification to the agent again
- **THEN** the agent removes the leftover container
- **AND** the new attempt creates its container and proceeds to the restore

#### Scenario: The leftover is removed concurrently

- **WHEN** the end of the earlier attempt removes its container while the new attempt cleans up the same container
- **THEN** the new attempt counts the container as removed and proceeds to the restore

#### Scenario: No leftovers

- **WHEN** the agent starts the first attempt of a verification
- **THEN** the attempt proceeds to the restore without removing anything

#### Scenario: The attempt creates no network

- **WHEN** the agent starts a verification attempt
- **THEN** it creates no network on the Docker host

### Requirement: A leftover container that cannot be removed is reported as such

If the verification agent cannot list the leftovers of an earlier attempt of the same verification or cannot remove them, it SHALL fail the new attempt before the restore and before creating the attempt's container. The failure message SHALL say that the leftovers of an earlier attempt could not be removed, not that the container name is taken.

#### Scenario: Docker refuses to remove a leftover

- **WHEN** the Docker host refuses to remove a leftover container of an earlier verification attempt
- **THEN** the agent reports a failed attempt before the restore starts
- **AND** the failure message says that the leftovers of an earlier attempt could not be removed
- **AND** the agent creates no container for the attempt

#### Scenario: Docker does not return the leftover list

- **WHEN** the Docker host cannot return the list of verification containers before an attempt
- **THEN** the agent reports a failed attempt before the restore starts
- **AND** the failure message says that the leftovers of an earlier attempt could not be removed
- **AND** the agent creates no container for the attempt

### Requirement: Agent startup removes leftover containers

At startup, before claiming any verification, the verification agent SHALL remove every container labeled with its agent ID. A container that disappeared before the agent removed it SHALL count as removed. A failure to list or remove a leftover SHALL be logged and SHALL NOT prevent the agent from starting. A failure with one container SHALL NOT stop the removal of the others.

#### Scenario: A container was left by an earlier process

- **WHEN** the agent starts, and the Docker host has a container with this agent's ID
- **THEN** the agent removes this container before claiming a verification

#### Scenario: A leftover disappears during cleanup

- **WHEN** the agent starts, and a container with this agent's ID disappears before the agent removes it
- **THEN** the agent counts it as removed and continues with the other containers

#### Scenario: Docker does not return the container list

- **WHEN** the agent starts, and the Docker host cannot return the container list
- **THEN** the agent logs a warning
- **AND** the agent starts as usual

#### Scenario: Docker refuses to remove one container

- **WHEN** the agent starts, and the Docker host refuses to remove one of the containers with this agent's ID
- **THEN** the agent logs this refusal
- **AND** the agent removes the other containers with this agent's ID and starts as usual

### Requirement: Cleanup touches only the agent's own containers

The verification agent SHALL remove only containers labeled with its own agent ID. Cleanup before an attempt SHALL additionally be limited to containers labeled with that attempt's verification. Containers and networks of other agents, other verifications and unrelated workloads on the same Docker host SHALL stay untouched. The agent SHALL NOT remove networks labeled with this agent's ID, because it no longer creates them.

#### Scenario: Another verification runs on the same agent

- **WHEN** the agent starts a retry of one verification while another verification runs in another slot
- **THEN** the running verification's container stays untouched

#### Scenario: Another agent left resources of the same verification

- **WHEN** the agent starts a verification attempt, and the Docker host has a container with the same verification but another agent's ID
- **THEN** the agent leaves this container in place

#### Scenario: The Docker host is shared with another agent

- **WHEN** the agent starts, and the Docker host has a container with another agent's ID
- **THEN** the agent leaves this container in place

#### Scenario: An unrelated network on the same Docker host

- **WHEN** the agent starts, and the Docker host has a network without agent labels
- **THEN** the agent leaves this network in place

#### Scenario: A network of an earlier agent version stays in place

- **WHEN** the agent starts, and the Docker host has a network labeled with this agent, left by an earlier version
- **THEN** the agent leaves this network in place

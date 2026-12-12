# Spec Delta

## ADDED Requirements

### Requirement: A release covers every eligible TimescaleDB HA version pair

Each agent release SHALL document its inventory cutoff and include every supported PostgreSQL major and exact TimescaleDB version pair with an eligible official HA image at that cutoff. For each pair it SHALL pin the highest eligible PostgreSQL minor by digest. Eligible images are stable, exact, single-major full releases with Toolkit, PostGIS and both Linux amd64 and arm64 manifests that meet the project's image publication age policy at the cutoff.

#### Scenario: Several majors and patches have eligible images

- **WHEN** eligible images exist for PostgreSQL 16 and 17 and several TimescaleDB patches, with two eligible PostgreSQL minors for one pair
- **THEN** the release includes every eligible pair, selecting the higher eligible minor for the pair with two choices

#### Scenario: Ineligible tags do not establish coverage

- **WHEN** a pair has only floating aliases, OSS-only, builder, multi-major, staging or prerelease images, or no release with both architectures, both extensions and the required publication age
- **THEN** that pair has no HA entry and the release documents the exclusion

### Requirement: TimescaleDB verification prefers an exact HA image

For a logical TimescaleDB backup on a supported PostgreSQL major, the agent SHALL use the official TimescaleDB HA image its release lists for the backup's PostgreSQL major and exact TimescaleDB version. If the release lists no match, it SHALL use the standard TimescaleDB image for that exact pair. The choice SHALL apply to manual, scheduled and after-backup runs, regardless of the source image, other installed extensions or configured PostgreSQL image repository.

#### Scenario: An existing backup after a database upgrade

- **WHEN** a member verifies a PostgreSQL 16 backup made before the agent update, the database now runs PostgreSQL 17 and the agent release lists an HA image for the backup's PostgreSQL 16 and TimescaleDB version
- **THEN** the agent uses that PostgreSQL 16 HA image even if a standard image for the same pair is already cached

#### Scenario: A scheduled verification of an ordinary TimescaleDB database

- **WHEN** the database uses neither Toolkit nor PostGIS, the agent has a custom PostgreSQL image repository and its release lists a matching HA image
- **THEN** the scheduled verification uses that HA image and restores the hypertable and its rows

#### Scenario: An unsupported PostgreSQL major

- **WHEN** the backup's PostgreSQL major is outside the agent release's supported majors
- **THEN** the attempt fails during setup before requesting any image or creating a container, with the existing unsupported-major reporting and retry policy

#### Scenario: No exact HA match on a supported major

- **WHEN** the release has HA images only for a different TimescaleDB patch or a different PostgreSQL major
- **THEN** the agent requests only the standard TimescaleDB image for the backup's exact pair

#### Scenario: The selected image cannot be obtained

- **WHEN** the selected HA or standard TimescaleDB image is absent locally and the agent cannot download it
- **THEN** the attempt fails during agent setup before the restore and remains subject to the existing retry policy
- **AND** the agent neither tries another image nor rejects the backup

#### Scenario: The selected HA image is cached

- **WHEN** an agent restarts with a local copy of the exact selected HA image and the registry is unreachable
- **THEN** the agent keeps and uses that image without refreshing it

### Requirement: An incompatible HA environment fails during setup

Before restoring into an HA image the agent SHALL check the running PostgreSQL major, installed TimescaleDB version, availability of PostGIS and Toolkit, and whether it can measure the cluster's disk usage. If a check fails, the agent SHALL report an agent setup failure and remove the temporary container without attempting a restore.

#### Scenario: An unexpected TimescaleDB patch

- **WHEN** the server starts with a different TimescaleDB patch than the backup requires
- **THEN** the agent reports a setup failure without rejecting the backup and removes the container

#### Scenario: The HA environment lacks a required extension or a measurable data directory

- **WHEN** the image lacks PostGIS or Toolkit, or the cluster lies outside the measured directories
- **THEN** setup fails before restoration and the agent removes the container

### Requirement: TimescaleDB HA verification restores objects that need PostGIS and Toolkit

A matching HA image SHALL allow a compatible backup to restore PostGIS geography columns, spatial indexes and objects that require TimescaleDB Toolkit. Verification SHALL still fail if a dependency prevents an object or its data from restoring.

#### Scenario: GPS data on PostgreSQL 16

- **WHEN** an after-backup verification restores a PostgreSQL 16 TimescaleDB backup with a populated hypertable containing PostGIS geography points, a spatial index and a view using Toolkit into a matching HA image
- **THEN** the table, its rows, index and view restore successfully and the verification reports the restored rows

#### Scenario: An unresolved dependency

- **WHEN** a restore reports an unavailable extension and also fails to create a table because a type is missing
- **THEN** verification fails with the restore exit code

### Requirement: TimescaleDB HA verification enforces the restore disk budget

The agent SHALL count the HA database cluster and the staged backup against the assigned disk budget. It SHALL stop the restore at the same limit and report the same disk budget failure as for other logical backups.

#### Scenario: The restored cluster crosses the limit

- **WHEN** the initial cluster and staged backup together fit the budget and the cluster grows during the restore until their combined size reaches the limit
- **THEN** the agent stops the restore and reports the disk budget and one restore job

### Requirement: TimescaleDB HA verification preserves container isolation

The agent SHALL apply the isolation requirements of `verification-container-resources` to the HA image throughout startup, restore and inspection.

#### Scenario: A backup executes database code

- **WHEN** the agent restores into an HA image
- **THEN** the container and its commands run as the unprivileged database user with no capabilities, no host directory mounts, no published ports and only loopback networking

## MODIFIED Requirements

### Requirement: The agent removes only its own superseded verification images

At startup, the verification agent SHALL remove every local image tag of its verification image repository that is not a version its release names: the Databasus verification repository, or the repository its owner configured. It SHALL NOT remove any image when the configured repository is the official PostgreSQL repository, the standard TimescaleDB repository or the TimescaleDB HA repository, including equivalent names for each, and SHALL NOT remove images of any other repository, including official PostgreSQL images it fell back to and TimescaleDB images. It SHALL NOT force a removal: an image that a container uses SHALL stay, and an image that carries another tag SHALL keep that tag. A removal that fails, or a cleanup that cannot run, SHALL be logged as a warning and SHALL NOT stop the agent or fail a verification.

#### Scenario: Superseded images are removed after an upgrade

- **WHEN** an agent whose release names 18.7 starts on a host that holds `databasus/verification-postgres:18`, `databasus/verification-postgres:18.6` and `databasus/verification-postgres:18.7`
- **THEN** the agent removes the `18` and `18.6` tags and keeps `18.7`

#### Scenario: Images of other repositories are kept

- **WHEN** the agent starts on a host that holds `postgres:18.6`, `timescale/timescaledb:2.17.0-pg17` and an image of an unrelated repository
- **THEN** the agent removes none of them

#### Scenario: The official repository is configured

- **WHEN** the agent's owner configured the official PostgreSQL repository and the host holds `postgres:18.6`
- **THEN** the agent removes no image

#### Scenario: A TimescaleDB repository is configured

- **WHEN** the configured repository is `timescale/timescaledb`, `timescale/timescaledb-ha` or an equivalent name such as `docker.io/timescale/timescaledb` or `docker.io/timescale/timescaledb-ha`
- **THEN** startup removes no images, including cached extension tags that differ from the agent's pinned PostgreSQL versions

#### Scenario: An image in use stays

- **WHEN** a superseded verification image is used by a container at agent startup
- **THEN** the image stays, the agent logs a warning and starts normally

#### Scenario: A shared image keeps its other tag

- **WHEN** a superseded verification tag points to an image that also carries another tag
- **THEN** only the superseded tag is removed

#### Scenario: A configured repository is cleaned by the same rule

- **WHEN** the agent's owner configured `example/pg`, the agent's release names 18.7, and the host holds `example/pg:18`, `example/pg:18.7` and `databasus/verification-postgres:18`
- **THEN** the agent removes only `example/pg:18`

#### Scenario: The images cannot be listed

- **WHEN** the agent cannot list the images of its verification image repository at startup
- **THEN** it logs a warning, removes nothing and starts normally

# Spec Delta

## ADDED Requirements

### Requirement: Verification images restore VectorChord backups

The Databasus verification images for PostgreSQL 14 to 19 SHALL carry the `vchord` extension, so a logical backup that creates it and builds vector indexes on it restores completely. The image of each major SHALL restore backups made with its own VectorChord version or an older one. PostgreSQL 12 and 13 images carry no `vchord`.

#### Scenario: Verify a PostgreSQL 19 backup with VectorChord indexes

- **WHEN** a PostgreSQL 19 database uses VectorChord 1.5.0 with a table indexed by a VectorChord index, and an agent verifies its completed backup in the Databasus verification image for 19
- **THEN** the restore creates the extension, the table and its index without errors
- **AND** the verification completes and reports the table with all its rows

#### Scenario: A backup made with an older VectorChord version

- **WHEN** a PostgreSQL 18 database uses VectorChord 1.1.1 with a table indexed by a VectorChord index, and its backup is verified in the Databasus verification image for 18
- **THEN** the restore creates the extension in the image's VectorChord version and restores the table and its index without errors
- **AND** the verification completes

#### Scenario: A backup that uses an index feature of a newer VectorChord version

- **WHEN** a PostgreSQL 18 database uses VectorChord 1.5.0 with a VectorChord index that also filters by an integer column, which VectorChord 1.1.1 does not support, and its backup is verified in the Databasus verification image for 18
- **THEN** the restore creates the index without errors and the verification completes

### Requirement: The agent performs a verification image refresh on the first use of a tag after a start

A verification image refresh is the agent's single download of a verification image tag from its verification image repository on the first use of that tag after the agent starts, even when a local copy exists. The agent SHALL perform it for the Databasus repository or a repository its owner configured. It SHALL NOT perform it when the official PostgreSQL repository is configured, nor for official images it fell back to or TimescaleDB images. Later uses in the same run SHALL use the local copy.

#### Scenario: A republished image reaches an agent that holds the old copy

- **WHEN** the agent's host holds `databasus/verification-postgres:19.0` without `vchord`, the repository now publishes `19.0` with `vchord`, and the agent starts and verifies a PostgreSQL 19 backup that uses VectorChord
- **THEN** the agent performs a verification image refresh of `databasus/verification-postgres:19.0` before the restore and restores into the published image
- **AND** the verification completes

#### Scenario: An upgrade starts a new run

- **WHEN** an agent upgrades itself to a newer release and then verifies a PostgreSQL 18 backup
- **THEN** it performs a verification image refresh of the tag of the PostgreSQL 18 minor its new release names before that restore, as on any start

#### Scenario: Later verifications in the same run use the local copy

- **WHEN** the agent has already performed a verification image refresh of `databasus/verification-postgres:18.7` since it started and verifies another PostgreSQL 18 backup
- **THEN** the agent restores into its local copy without downloading the tag again

#### Scenario: The replaced image is removed

- **WHEN** a verification image refresh moves the tag to a different image and no container uses the previous image and no other tag points to it
- **THEN** the agent removes the previous image from the host

#### Scenario: The replaced image is still in use

- **WHEN** a verification image refresh moves the tag to a different image and a container still uses the previous image or another tag points to it
- **THEN** the previous image stays, the agent logs a warning, and the verification proceeds

#### Scenario: The refresh fails while a local copy exists

- **WHEN** the agent starts, its host holds `databasus/verification-postgres:18.7`, the repository cannot be reached, and the agent verifies a PostgreSQL 18 backup
- **THEN** the agent restores into the local copy, logs a warning that names the image and the reason, and the verification proceeds
- **AND** later verifications in the same run use the local copy without trying the download again

#### Scenario: The refresh fails without a local copy

- **WHEN** the agent's host holds no `databasus/verification-postgres:18.7`, the repository cannot be reached, and the agent verifies a logical PostgreSQL 18 backup
- **THEN** the agent falls back to the official `postgres:18.7` image as before
- **AND** a later verification in the same run tries to obtain `databasus/verification-postgres:18.7` again, because no local copy exists, and falls back the same way if it still fails

#### Scenario: Images of other repositories are not refreshed

- **WHEN** the agent restores into an official PostgreSQL image it fell back to, into an image while the official PostgreSQL repository is configured, or into a TimescaleDB image, and its host already holds that image
- **THEN** the agent uses the local image without downloading it again

#### Scenario: A physical verification image without `zstd` after the refresh

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, the image `17.12` it refreshed on first use still has no `zstd`, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the attempt fails as a setup failure that names the image and the missing `zstd`, without downloading the tag a second time

## MODIFIED Requirements

### Requirement: PostgreSQL 19 backups are verified

The verification agent SHALL verify backups of PostgreSQL 19 like those of every other accepted PostgreSQL major, and its release SHALL name a PostgreSQL 19 minor. An extension that the PostgreSQL 19 verification image lacks SHALL count as an ignorable error of the verification, as for every other major.

#### Scenario: Verify a PostgreSQL 19 backup

- **WHEN** an agent whose release names PostgreSQL 19.0 verifies a completed backup of a PostgreSQL 19 database with the default image repository
- **THEN** the restore runs on a PostgreSQL 19.0 server and the verification completes

#### Scenario: A curated extension without a PostgreSQL 19 build

- **WHEN** a PostgreSQL 19 backup creates an extension the verification image carries for older majors but that has no PostgreSQL 19 build, such as `rum`, and nothing in the backup depends on it
- **THEN** the verification treats the missing extension as an ignorable error and completes

#### Scenario: VectorChord is available on PostgreSQL 19

- **WHEN** a PostgreSQL 19 backup creates the `vchord` extension
- **THEN** the restore creates it in the verification image, and the extension is not reported as missing

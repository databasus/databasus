# Spec Delta

## MODIFIED Requirements

### Requirement: A database has one verification config

Reading the verification config of a database SHALL return the saved config, or the default when none was saved. The default of a logical database is: automatic verification off, run after each backup, a weekly interval schedule on Sunday at 04:00, an empty list of physical backup kinds, and only the failure notification. The default of a physical PostgreSQL database is: automatic verification off, the interval type, a daily interval schedule at 04:00, FULL as the only backup kind that starts a verification after a backup, and only the failure notification.

Saving SHALL replace every editable field: whether automatic verification is on, whether it runs after each backup or on an interval schedule, the schedule, the physical backup kinds that start a verification after a backup, and which outcomes send a notification. A save with automatic verification on and the interval type SHALL need a valid schedule. The physical backup kinds SHALL be only FULL and INCREMENTAL. A save of a physical database with automatic verification on and the after-each-backup type SHALL need at least one backup kind. The INCREMENTAL kind SHALL be accepted also for a physical database whose backup type does not currently include INCREMENTAL: such a kind starts a verification only when the database makes an INCREMENTAL backup. A save of a logical database with a non-empty list of physical backup kinds SHALL be rejected. A save with an invalid schedule, schedule type, backup kind or notification SHALL get `400` with `code` `invalid_request` and the field in `errors`, and SHALL change nothing.

#### Scenario: A database without a saved config

- **WHEN** a member reads the verification config of a logical database whose config was never saved
- **THEN** the answer is the default config of a logical database, including an empty list of physical backup kinds

#### Scenario: Saving a config

- **WHEN** a member saves a config of a logical database with automatic verification on, the interval type with a weekly schedule and both notifications, and reads it again
- **THEN** the save answers `200` with the saved config, and the read returns the same values

#### Scenario: An invalid schedule

- **WHEN** a member saves a config with automatic verification on, the interval type and a cron schedule whose expression does not parse
- **THEN** the response is `400` with `code` `invalid_request` and the schedule in `errors`, and the config is unchanged

#### Scenario: The default of a physical database

- **WHEN** a member reads the verification config of a physical PostgreSQL database whose config was never saved
- **THEN** the answer is: automatic verification off, the interval type, daily at 04:00, the FULL backup kind, and only the failure notification

#### Scenario: A physical database after each FULL and INCREMENTAL

- **WHEN** a member saves a config of a physical database with automatic verification on, the after-each-backup type and the kinds FULL and INCREMENTAL, and reads it again
- **THEN** the save answers `200`, and the read returns the after-each-backup type and the kinds FULL and INCREMENTAL

#### Scenario: INCREMENTAL for a database with FULL only

- **WHEN** a member saves a config of a physical database whose backup type is FULL only, with the after-each-backup type and the kinds FULL and INCREMENTAL
- **THEN** the save answers `200` with both kinds

#### Scenario: A physical database after each backup without kinds

- **WHEN** a member saves a config of a physical database with automatic verification on, the after-each-backup type and an empty list of kinds
- **THEN** the response is `400` with `code` `invalid_request` and the backup kinds in `errors`, and the config is unchanged

#### Scenario: An invalid backup kind

- **WHEN** a member saves a config of a physical database with the after-each-backup type and a list of kinds that contains WAL or an unknown value
- **THEN** the response is `400` with `code` `invalid_request` and the backup kinds in `errors`, and the config is unchanged

#### Scenario: A logical database with physical backup kinds

- **WHEN** a member saves a config of a logical database with a list of kinds that contains FULL
- **THEN** the response is `400` with `code` `invalid_request` and the backup kinds in `errors`, and the config is unchanged

### Requirement: A verification restores into the PostgreSQL minor its agent release names

Each release of the verification agent SHALL name one exact PostgreSQL minor release for every PostgreSQL major version it verifies. For a PostgreSQL backup, the agent SHALL request the restore image by the tag of the minor its own release names for the backup's major version, from the Databasus verification image repository, from an image repository the agent's owner configured, or from the official PostgreSQL repository it falls back to. An image the agent obtained earlier under the major version alone or under another minor SHALL NOT be used instead. When a newer agent release names a newer minor, the agent SHALL obtain the image of that minor on its next verification without anyone removing the old image from its host.

When the image of the named minor cannot be obtained from the Databasus or the configured repository, the agent SHALL fall back to the official PostgreSQL image of the same minor. When the configured repository is the official PostgreSQL repository itself, there is no fallback and the job fails as a setup failure. A physical backup verification SHALL NOT fall back to the official image, because it needs `zstd`, which that image lacks. When its verification image is unavailable, the official PostgreSQL repository is configured, or the obtained image lacks `zstd`, the attempt SHALL fail as a setup failure that names the image and the reason.

The published Databasus verification image for a minor SHALL contain a server of exactly that minor. The content of an image in a repository the agent's owner configured is that owner's responsibility; the agent only requests the tag of the named minor from it.

This requirement does not apply to TimescaleDB backups, which keep using the image of their extension version.

#### Scenario: A backup is restored into the named minor

- **WHEN** an agent whose release names PostgreSQL 18.7 for major version 18 verifies a PostgreSQL 18 backup with the default image repository
- **THEN** the restore runs on a PostgreSQL 18.7 server

#### Scenario: An older image on the host is not reused

- **WHEN** the agent's host holds `databasus/verification-postgres:18` or `databasus/verification-postgres:18.6`, both with a PostgreSQL 18.6 server, and the agent's release names 18.7
- **THEN** the agent obtains `databasus/verification-postgres:18.7` and restores into it

#### Scenario: An agent upgrade moves verification to a newer minor

- **WHEN** an agent that verified PostgreSQL 18 backups on 18.6 upgrades to a release that names 18.7
- **THEN** its next PostgreSQL 18 verification restores into 18.7 without any manual action on the host

#### Scenario: The Databasus image is unavailable

- **WHEN** `databasus/verification-postgres:18.7` cannot be obtained, the agent's release names 18.7, and a logical backup is verified
- **THEN** the agent restores into the official `postgres:18.7` image, not into an image of the major version alone

#### Scenario: A configured repository is asked for the named minor

- **WHEN** the agent's owner configured another image repository and it publishes the tag `18.7`
- **THEN** the agent requests and uses the `18.7` image from that repository

#### Scenario: A configured repository has no tag for the named minor

- **WHEN** the agent's owner configured an image repository that publishes only the tag `18` and no tag `18.7`, and a logical backup is verified
- **THEN** the agent falls back to the official `postgres:18.7` image and restores into it

#### Scenario: The official repository is configured and its minor is unavailable

- **WHEN** the agent's owner configured the official PostgreSQL repository and `postgres:18.7` cannot be obtained
- **THEN** the job fails as a setup failure without trying another image

#### Scenario: A verification image with another server minor is not published

- **WHEN** a release builds the Databasus verification image for a minor and the server installed in it is a different minor
- **THEN** the build fails and no image is published under that minor

#### Scenario: The verification image of a physical backup is unavailable

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, `databasus/verification-postgres:17.12` cannot be obtained, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the agent does not use the official `postgres:17.12` image
- **AND** the attempt fails as a setup failure that names the unavailable image

#### Scenario: The official repository is configured for a physical verification

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, the agent's owner configured the official PostgreSQL repository, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the agent does not obtain `postgres:17.12`
- **AND** the attempt fails as a setup failure that names the image and the reason

#### Scenario: A verification image without `zstd`

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, the agent's owner configured a repository whose `17.12` image does not contain `zstd`, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the attempt fails as a setup failure that names the image and the missing `zstd`

### Requirement: A verification restores with the most parallel jobs that fit the agent's free disk

When the server assigns an agent a verification of a logical backup, the assignment SHALL carry a number of parallel restore jobs and a disk budget. The disk budget is the disk the verification may use on its agent. The restore peak for N jobs is the most disk the restore is expected to occupy at once. It SHALL be the size of the backup file, plus the estimated database size, plus a fixed reserve of 1536 MB for the write-ahead log and the empty database cluster, plus the sizes of the N largest indexes the backup recorded, rounded up to a whole megabyte. When the backup recorded fewer than N indexes, the restore peak SHALL count all of them. The disk budget of a physical verification is defined by the spec `physical-backup-verification`.

The per-job CPU budget of an agent SHALL be its CPU capacity divided by its number of concurrent jobs, rounded down, and SHALL be at least 1, also when the agent reports zero CPUs or zero concurrent jobs. The agent's free disk SHALL be its disk capacity in gigabytes multiplied by 1024, in megabytes, minus the disk budgets of the verifications it runs.

The number of jobs SHALL be the largest N from 1 up to the per-job CPU budget, and at most 8, whose restore peak is no more than the agent's free disk. A backup made with TimescaleDB SHALL get 1 job. The disk budget of the assignment SHALL be the restore peak for the chosen number of jobs.

When the restore peak for 1 job is more than the agent's free disk, the server SHALL NOT assign that verification to that agent. The verification SHALL stay pending with its attempt count unchanged, and the server SHALL consider the next pending verification for the same claim.

The agent SHALL restore with exactly the number of jobs the assignment names, and SHALL stop the restore when it reaches the assignment's disk budget.

#### Scenario: All of the per-job CPU budget fits

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and whose largest indexes are 3000, 2000, 1000, 500 and 100 MB
- **THEN** the assignment names 4 parallel jobs and a disk budget of 38036 MB

#### Scenario: The free disk fits fewer jobs than the CPU allows

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 36 GB of disk, which is 36864 MB, claims a verification of the same backup
- **THEN** the assignment names 2 parallel jobs and a disk budget of 36536 MB

#### Scenario: Not even one job fits

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 33 GB of disk, which is 33792 MB, claims work while the only pending verification is of the same backup
- **THEN** the response is an empty `204`
- **AND** the verification stays pending with no assigned agent and the same attempt count

#### Scenario: The per-job CPU budget comes from the agent's concurrency

- **WHEN** an agent with 8 CPUs, 2 concurrent jobs and 100 GB of disk claims a verification of the same backup
- **THEN** the assignment names 4 parallel jobs

#### Scenario: Fewer CPUs than concurrent jobs

- **WHEN** an agent with 1 CPU, 2 concurrent jobs and 100 GB of disk claims a verification of the same backup
- **THEN** the assignment names 1 parallel job and a disk budget of 34536 MB

#### Scenario: More CPU than the largest number of jobs

- **WHEN** an agent with 16 CPUs, 1 concurrent job and 100 GB of disk claims a verification of the same backup
- **THEN** the assignment names 8 parallel jobs and a disk budget of 38136 MB, which counts all five recorded indexes

#### Scenario: A TimescaleDB backup

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a TimescaleDB backup with the same sizes
- **THEN** the assignment names 1 parallel job and a disk budget of 34536 MB

#### Scenario: The agent restores with the assigned jobs

- **WHEN** an agent whose per-job CPU budget is 8 receives an assignment that names 2 parallel jobs
- **THEN** the restore tool runs with 2 parallel jobs

### Requirement: A verification that ran out of its disk budget says what to change

When a restore of a logical backup reaches its disk budget, the agent SHALL report the failure with a message that names the disk budget in megabytes and the number of parallel jobs, and says that raising `--max-disk-gb` or lowering `--max-cpu` of the agent gives the restore more room. The message of a physical verification, which has no parallel jobs, is defined by the spec `physical-backup-verification`.

#### Scenario: The restore reaches its disk budget

- **WHEN** a restore of a logical backup with 2 parallel jobs and a disk budget of 36536 MB writes more than 36536 MB
- **THEN** the agent reports the failure with a message that contains `36536 MB`, `2 parallel jobs`, `--max-disk-gb` and `--max-cpu`

### Requirement: A backup without recorded index sizes or database size is verified with one job

A verification of a logical backup that recorded no index sizes, or whose estimated database size is unknown, SHALL get 1 parallel job. A backup records no index sizes when it was made before index sizes were recorded or when they could not be read. Its disk budget SHALL be the size of the backup file, plus the estimated database size, plus a gap of half the estimated database size that is at least 1536 MB and at most 5120 MB, rounded up to a whole megabyte. When the estimated database size is unknown, it SHALL count as 0 and the gap SHALL be 5120 MB. Such a verification SHALL be assigned only when that disk budget is no more than the agent's free disk. The disk budget of a physical verification is defined by the spec `physical-backup-verification`.

A backup that recorded that it has no indexes SHALL count as a backup with recorded index sizes, all of them zero.

#### Scenario: A backup made before index sizes were recorded

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and which recorded no index sizes
- **THEN** the assignment names 1 parallel job and a disk budget of 35120 MB

#### Scenario: A backup whose database size is unknown

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose estimated database size is unknown and whose largest indexes are 3000 and 2000 MB
- **THEN** the assignment names 1 parallel job and a disk budget of 15120 MB

#### Scenario: A backup with no indexes

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and which recorded that it has no indexes
- **THEN** the assignment names 4 parallel jobs and a disk budget of 31536 MB

### Requirement: An agent is told a verification is gone only when it no longer owns it

The backup stream and the report of a verification SHALL answer `410` with `code` `verification_gone` when the verification does not exist, is no longer running, or is assigned to another agent. For a verification of a logical backup, the same SHALL happen when its backup has been deleted. For a physical verification, the stream SHALL answer the same way in three cases: the database has no restorable restore set for an automatic verification; the backup chosen for a manual verification, or a backup it is built on, no longer exists; or the moment fixed for a manual verification of a WAL range is no longer restorable. In these cases the server first marks the verification failed without a retry. Deleting physical backups after the agent has received the restore set SHALL NOT make the report of a physical verification answer `410`. After a `410`, the agent SHALL drop the verification without retrying. When the server fails for a reason the agent did not cause, such as an unreadable stored backup file, the operation SHALL answer `500` with `code` `internal`, and the agent SHALL retry it as it retries any other server failure. An agent operation SHALL answer no error code other than `invalid_request`, `unauthenticated`, `rate_limited`, `verification_gone` and `internal`.

#### Scenario: A report after the verification was cancelled

- **WHEN** an agent reports completion of a verification that a user cancelled after the agent claimed it
- **THEN** the response is `410` with `code` `verification_gone`, and the verification stays cancelled

#### Scenario: A report for an unknown verification

- **WHEN** an agent reports completion of a verification ID that does not exist
- **THEN** the response is `410` with `code` `verification_gone`

#### Scenario: The backup stream after the verification was cancelled

- **WHEN** an agent requests the backup stream of a verification that a user cancelled after the agent claimed it
- **THEN** the response is `410` with `code` `verification_gone`, and the verification stays cancelled

#### Scenario: A verification reclaimed by another agent

- **WHEN** an agent claims a verification, goes silent until the verification is handed to a second agent that claims it, and then requests its backup stream and reports it
- **THEN** both responses are `410` with `code` `verification_gone`, and the verification is still running and assigned to the second agent

#### Scenario: The stored backup cannot be read

- **WHEN** an agent requests the backup stream of a verification it claimed, and the backup's stored file is missing
- **THEN** the response is `500` with `code` `internal`, and the verification is still running and assigned to the agent

#### Scenario: The restore set of a physical verification disappeared before the stream started

- **WHEN** an agent requests the stream of an automatic physical verification it claimed, and the database no longer has a restorable restore set
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The chosen backup of a manual physical verification was deleted before the stream started

- **WHEN** an agent requests the stream of a manual physical verification it claimed, and the chosen backup has already been deleted
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The FULL under the chosen INCREMENTAL was deleted before the stream started

- **WHEN** an agent requests the stream of a manual verification of an INCREMENTAL backup it claimed, and the FULL under that INCREMENTAL has already been deleted, although the database has another restorable chain
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The moment of a WAL range verification is no longer restorable

- **WHEN** an agent requests the stream of a manual verification of a WAL range it claimed, and the FULL under the fixed moment has already been deleted, although the database has a newer chain
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The report of a physical verification after its FULL was deleted

- **WHEN** the agent has received the restore set of a physical verification, retention deleted the FULL of that restore set, and the agent reports success
- **THEN** the response is `204`
- **AND** the verification completes successfully from the report, instead of staying running or failing

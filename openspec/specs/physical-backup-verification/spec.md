# Physical Backup Verification Specification

## Purpose

Defines how the verification agent proves that physical backups of a PostgreSQL database restore: what is restored, when a verification starts, what it checks, how the cluster from the backup is isolated and how the user sees the result.

## Requirements

### Requirement: An automatic physical verification restores the latest restorable moment

Every automatic verification of a physical database, after a backup or on a schedule, SHALL restore the same restore set the user gets when restoring to the latest restorable moment: the newest chain of FULL and INCREMENTAL, the WAL after it and the needed history files. The restore set SHALL be fixed when the agent starts receiving it, not when the verification is created, and its latest restorable moment SHALL be taken within the source cluster the verification was claimed for, even when a FULL of a newer source cluster completed in between.

#### Scenario: Chain with WAL after the last backup

- **WHEN** the database has a FULL, two INCREMENTAL on top of it and archived WAL after the second INCREMENTAL, and the agent starts the verification
- **THEN** the agent receives the FULL, both INCREMENTAL and the WAL after the second INCREMENTAL
- **AND** the verification succeeds if the cluster restores

#### Scenario: A backup completed while the verification waited for an agent

- **WHEN** the verification is created, then a new INCREMENTAL completes, and only after that the agent starts receiving the restore set
- **THEN** the restore set also contains the new INCREMENTAL

#### Scenario: Promoted timeline

- **WHEN** the source was promoted to timeline 2, the history of timeline 2 is published and WAL is archived without a gap through the fork point
- **THEN** the verification replays the WAL of timeline 2 and restores its last archived transactions

#### Scenario: A new cluster's FULL completes while the verification waits

- **WHEN** an automatic verification is claimed for the PostgreSQL 17 source cluster, then the first FULL of an adopted 18 cluster completes, and only after that the agent starts receiving the restore set
- **THEN** the restore set is the latest restorable moment of the 17 cluster, and the verification succeeds if that cluster restores

#### Scenario: Two source clusters of one major

- **WHEN** a database moved from a PostgreSQL 17 cluster to an 18 cluster and back to another 17 cluster, an automatic verification is claimed while the second 17 cluster is current, and the agent starts receiving the restore set
- **THEN** the restore set holds only backups and WAL of the second 17 cluster

### Requirement: A manual physical verification restores the chosen backup

A manual verification of a physical backup SHALL restore the same restore set the user gets when restoring from that backup: a FULL without INCREMENTAL, or the chosen INCREMENTAL together with its FULL and the preceding INCREMENTAL of the chain, without WAL after the chosen backup. Backups completed after the chosen one SHALL NOT enter the restore set.

#### Scenario: Verification of an INCREMENTAL in the middle of a chain

- **WHEN** the database has a FULL, two INCREMENTAL on top of it and archived WAL after the second, and a member starts a verification of the first INCREMENTAL
- **THEN** the agent receives the FULL and the first INCREMENTAL, but neither the second INCREMENTAL nor the WAL
- **AND** the verification succeeds if the cluster restores to the end of the first INCREMENTAL

#### Scenario: Verification of a FULL

- **WHEN** a member starts a verification of a FULL that already has an INCREMENTAL on top of it
- **THEN** the agent receives only that FULL

#### Scenario: A backup completed while the manual verification waited for an agent

- **WHEN** a manual verification of a FULL is created, then an INCREMENTAL on top of it completes, and only after that the agent starts receiving the restore set
- **THEN** the restore set contains only the chosen FULL

### Requirement: A manual physical verification of a WAL range restores to its end

A manual verification of a WAL range SHALL restore the cluster to the moment fixed at the start: the latest restorable moment by WAL, from the newest backup that ended before the range began, up to the end of the range the member saw in the list. The restore set SHALL be what the user gets when restoring to that moment. The restore SHALL stop at the moment and promote. Segments and backups that appear later SHALL NOT change the moment.

#### Scenario: Verification of a WAL range after an INCREMENTAL

- **WHEN** the database has a FULL, an INCREMENTAL on top of it and a WAL range after the INCREMENTAL whose last transaction committed at 12:00:00, and a member starts a verification of that range
- **THEN** the agent receives the FULL, the INCREMENTAL and the WAL after the INCREMENTAL
- **AND** the cluster restores to the moment one microsecond before 12:00:00, that is, before the last transaction of the range, as a point-in-time restore does

#### Scenario: The range grew after the start

- **WHEN** a manual verification of a WAL range is created, then new segments with transactions are archived into that range, and only after that the agent starts receiving the restore set
- **THEN** the cluster restores to the moment fixed at the start

#### Scenario: A range between two INCREMENTAL

- **WHEN** the database has a FULL, INCREMENTAL 1, a WAL range with transactions after it and INCREMENTAL 2 after that range, and a member starts a verification of that range
- **THEN** the agent receives the FULL and INCREMENTAL 1, but not INCREMENTAL 2, and the WAL after INCREMENTAL 1
- **AND** the restore moment is one microsecond before the last transaction of the range

#### Scenario: A range without transactions and without transactions after it

- **WHEN** neither the WAL from the last backup to the end of the chosen range nor any later WAL has transactions
- **THEN** the restore moment is the completion time of that backup, and the restore set contains no WAL

#### Scenario: A range without transactions followed by transactions

- **WHEN** the WAL from the last backup to the end of the chosen range has no transactions, while later WAL has them
- **THEN** the restore moment is the completion time of that backup
- **AND** the restore set contains the later WAL, and the restore stops at that moment, before the first later transaction

### Requirement: A manual physical verification of a removed backup fails once

If the backup chosen for a manual verification, or a backup it builds on, is removed before the agent started receiving the restore set, the verification SHALL fail without a retry: at claim, where the claim SHALL NOT assign it to the agent, or when the agent starts receiving the restore set, where the stream SHALL answer `410` with `code` `verification_gone`. The failure message SHALL say that the chosen backup is no longer available.

#### Scenario: The chosen INCREMENTAL is removed before claim

- **WHEN** a manual verification of an INCREMENTAL is created, then retention removes its chain, and after that the agent sends a claim while no other verifications are pending
- **THEN** the answer to the claim is an empty `204`
- **AND** the verification gets the failed status without a new attempt, and the failure message says that the chosen backup is no longer available

#### Scenario: The chosen FULL is removed before the stream starts

- **WHEN** the agent received a manual verification of a FULL at claim, then a member removes that FULL, and after that the agent opens the restore set stream
- **THEN** the stream answers `410` with `code` `verification_gone`, and the agent drops the verification without a retry
- **AND** the verification gets the failed status without a new attempt, and the failure message says that the chosen backup is no longer available

### Requirement: A manual physical verification of a WAL range that stopped being restorable fails once

If the fixed moment of a manual WAL range verification stopped being restorable before the agent started receiving the restore set, for example because its FULL or a WAL segment before it was removed, the verification SHALL fail without a retry: at claim, where the claim SHALL NOT assign it to the agent, or when the agent starts receiving the restore set, where the stream SHALL answer `410` with `code` `verification_gone`. The failure message SHALL say that the chosen WAL no longer restores.

#### Scenario: The FULL under the WAL range is removed before claim

- **WHEN** a manual verification of a WAL range is created, then retention removes the only FULL that range builds on, and after that the agent sends a claim while no other verifications are pending
- **THEN** the answer to the claim is an empty `204`
- **AND** the verification gets the failed status without a new attempt, and the failure message says that the chosen WAL no longer restores

#### Scenario: The copies of WAL before the moment are removed before the stream starts

- **WHEN** the agent received a manual verification of a WAL range at claim, then a member saves the physical backup config without the storage that held the only copies of the WAL before the fixed moment, and after that the agent opens the restore set stream
- **THEN** the stream answers `410` with `code` `verification_gone`, and the agent drops the verification without a retry
- **AND** the failure message says that the chosen WAL no longer restores

### Requirement: A physical verification without a restorable set fails once

If the database has no restorable restore set for an automatic verification, for example because retention or a member removed the only FULL after the verification was created, the verification SHALL fail without a retry: at claim, if the restore set is already missing then, or when the agent starts receiving the restore set. The claim SHALL NOT assign such a verification to the agent. The failure message SHALL say that the database has no restorable backup.

#### Scenario: The only FULL is removed before claim

- **WHEN** a verification is created, then a member removes the only FULL of the database, and after that the agent sends a claim while no other verifications are pending
- **THEN** the answer to the claim is an empty `204`
- **AND** the verification gets the failed status without a new attempt, and the failure message says that the database has no restorable backup

#### Scenario: The only FULL is removed before the stream starts

- **WHEN** the agent received a verification at claim, then a member removes the only FULL of the database, and after that the agent opens the restore set stream
- **THEN** the stream answers `410` with `code` `verification_gone`, and the agent drops the verification without a retry
- **AND** the verification gets the failed status without a new attempt, and the failure message says that the database has no restorable backup

### Requirement: A physical verification checks every backup against its manifest

Before assembling the chain, the agent SHALL check the files of every backup of the restore set against its manifest. A mismatch SHALL fail the verification, naming the backup and the mismatch.

#### Scenario: A corrupted file in an INCREMENTAL

- **WHEN** a file of one INCREMENTAL in the storage does not match the checksum in its manifest
- **THEN** the verification fails
- **AND** the failure message names that backup and the mismatch with the manifest

### Requirement: A physical verification fails when WAL replay stops early

PostgreSQL treats a corrupted WAL record as the end of the log and finishes recovery without an error. The verification SHALL fail if the restore did not reach the expected end of the restore set. The expected end SHALL be the last WAL segment of the restore set, and for a restore to a moment, the first segment of the restore set whose last transaction is later than the moment. Without WAL in the restore set, the end of the last backup of the restore set SHALL be expected.

#### Scenario: A corrupted segment in the middle of the WAL

- **WHEN** the restore set has ten WAL segments, and the fifth is corrupted so that the restore stops at it and promotes
- **THEN** the verification fails
- **AND** the failure message names the reached and the expected WAL position

#### Scenario: WAL replayed to the end

- **WHEN** the restore replays all WAL segments of the restore set
- **THEN** the WAL position does not cause a failure

#### Scenario: A restore set without WAL after the last backup

- **WHEN** the restore set has no WAL after its last backup, because the WAL is not archived yet or a chosen backup is being verified, and the restore reaches the end of that backup
- **THEN** the end of that backup counts as the expected end, and the WAL position does not cause a failure

#### Scenario: The restore of a WAL range stops at the moment

- **WHEN** a manual verification of a WAL range receives a restore set that has more WAL segments after the fixed moment, and the restore stops at that moment
- **THEN** the segment with the first transaction after the moment counts as the expected end, and the later segments of the restore set do not cause a failure

### Requirement: A physical verification reports a summary of the restored cluster

After restore, the agent SHALL connect to each non-template database that allows connections and report their count, total size, schema and table counts. All summary reads SHALL follow the required read policy in `backup-verification`. A final connection failure SHALL fail verification. The reported restore time SHALL be the set's latest restorable moment for automatic runs, backup completion for backup checks or the fixed target for WAL checks.

#### Scenario: A cluster with three databases

- **WHEN** the source cluster contains three databases with schemas and tables
- **THEN** a successful verification reports three databases, their total size, the total number of schemas and tables and the moment the cluster was restored to

#### Scenario: A database of the cluster refuses a connection

- **WHEN** one of the databases of the restored cluster refuses a connection because its catalog is corrupted
- **THEN** the verification fails with an error about connecting to that database

#### Scenario: The connection for the initial cluster read times out

- **WHEN** the connection to identify the restored cluster's superuser times out once and then succeeds
- **THEN** the agent continues checking recovery, the WAL position and the database list in the same cluster

#### Scenario: One database needs a second attempt

- **WHEN** the agent has checked the first database and the connection to the second times out once before succeeding
- **THEN** it keeps the first result and counts each eligible database exactly once
- **AND** it still checks page checksums after clean shutdown when enabled

### Requirement: Page checksums are checked when the source has them

If page checksums are enabled on the source, the agent SHALL check the checksums of all pages after a clean shutdown of the cluster. A mismatch SHALL fail the verification. If checksums are disabled, the verification SHALL report that they were not checked and SHALL NOT fail because of that.

#### Scenario: Checksums enabled and matching

- **WHEN** checksums are enabled on the source and all pages of the restored cluster match them
- **THEN** the verification reports that checksums were checked

#### Scenario: A corrupted page

- **WHEN** checksums are enabled on the source, while one page of the restored cluster does not match them
- **THEN** the verification fails, and the message names the checksum mismatch

#### Scenario: Checksums disabled

- **WHEN** page checksums are disabled on the source
- **THEN** the verification reports that checksums were not checked, and the other checks decide its outcome

### Requirement: The restored cluster starts under the agent's configuration

The configuration from the backup was written by the source. The agent SHALL start the restored cluster with its own access rules, which admit only connections from inside the container, on a port and with a socket directory the agent chooses, and with a buffer size based on the container's memory limit. The source's settings SHALL NOT override these rules.

#### Scenario: The source's access rules do not admit the agent

- **WHEN** `pg_hba.conf` in the backup allows only password connections from the source's addresses
- **THEN** the agent connects to the restored cluster from inside the container without the source's password

#### Scenario: The source's configuration sets another port and socket directory

- **WHEN** the configuration in the backup sets port 5433 and a socket directory that does not exist in the verification image
- **THEN** the cluster starts, and the agent connects to it

#### Scenario: The source's settings need more memory than the container has

- **WHEN** the configuration in the backup sets `shared_buffers` larger than the container's memory limit
- **THEN** the cluster starts with the buffer size the agent chooses from the container's memory limit

### Requirement: The restored cluster runs no code its configuration names

The configuration from the backup can run commands or load code. The agent SHALL start the restored cluster without loading libraries at startup, without WAL archiving and without connecting to a primary server. The source's settings SHALL NOT override these rules.

#### Scenario: The source's configuration runs an archive command

- **WHEN** `postgresql.auto.conf` in the backup enables archiving with an archive command
- **THEN** the restored cluster does not run that command

#### Scenario: The source's configuration loads a library

- **WHEN** the configuration in the backup names in `shared_preload_libraries` a library that does not exist in the verification image
- **THEN** the restored cluster starts without it, and the verification continues

### Requirement: The agent works with the restored cluster as its bootstrap superuser

The agent SHALL work with the restored cluster as the bootstrap superuser, and these connections SHALL open without loading libraries and without event triggers, even if the backup sets them for roles or databases. The role from the assignment, which may not be a superuser, SHALL be used only for one query of the bootstrap superuser's name.

#### Scenario: The role from the assignment is not a superuser

- **WHEN** Databasus connects to the source as a role with the replication privilege that is not a superuser
- **THEN** the agent learns the bootstrap superuser's name under that role and runs the other queries as the bootstrap superuser

#### Scenario: A source role loads a library when a session opens

- **WHEN** the backup sets `session_preload_libraries` and `local_preload_libraries` with a library that does not exist in the verification image for the role the agent works as
- **THEN** the agent's connections open without that library, and the verification continues

### Requirement: Automatic physical verification runs after the chosen backup kinds

If automatic verification of a physical database is enabled in the "after each backup" mode, the completion of a backup of a chosen kind SHALL create a verification with the after-backup trigger, and the completion of a backup of a kind that is not chosen SHALL NOT create one. The new verification SHALL replace pending automatic verifications of the same database and SHALL leave a running one in place.

#### Scenario: Only FULL chosen

- **WHEN** only FULL is chosen, and an INCREMENTAL completes
- **THEN** no new verification is created

#### Scenario: FULL and INCREMENTAL chosen

- **WHEN** both kinds are chosen, and an INCREMENTAL completes
- **THEN** a verification with the after-backup trigger is created

#### Scenario: Several backups while the agent is busy

- **WHEN** a verification of the database is running, and two chosen backups complete meanwhile
- **THEN** the running verification continues, and one verification is pending after it

### Requirement: Automatic physical verification runs on a schedule

If automatic verification of a physical database is enabled in the "on a schedule" mode, the scheduler SHALL create a verification when the schedule is due and the database has at least one completed FULL. While the database has a pending or running scheduled verification, a new one SHALL NOT be created.

#### Scenario: Daily schedule

- **WHEN** the schedule is daily at 04:00, the database has a completed FULL, and 04:00 arrives
- **THEN** a verification with the schedule trigger is created

#### Scenario: No FULL at all

- **WHEN** the schedule is due, while the database has no completed FULL yet
- **THEN** no verification is created

#### Scenario: A scheduled verification is still running

- **WHEN** the schedule is due again, while a scheduled verification of the database is still pending or running
- **THEN** no new verification is created

### Requirement: A manual physical verification starts for a chosen backup

A manual start by the `backupId` of a FULL or INCREMENTAL physical backup SHALL answer `202` with a pending manual verification of that backup, like a manual start for a logical backup. A backup that is not completed SHALL get `409` with `code` `backup_not_completed`, and a second manual verification of a database while the first is pending or running SHALL get `409` with `code` `already_running`. A refusal SHALL NOT create a verification.

#### Scenario: Manual start for an INCREMENTAL

- **WHEN** a member starts a verification of a completed INCREMENTAL of a physical database
- **THEN** the answer is `202` with a pending manual verification whose `backupId` is that INCREMENTAL

#### Scenario: A backup that is not completed

- **WHEN** a member starts a verification of a FULL that is still running
- **THEN** the answer is `409` with `code` `backup_not_completed`, and no verification is created

#### Scenario: A second manual verification

- **WHEN** a manual verification of one backup of a physical database is waiting for an agent, and a member starts a verification of another backup of that database
- **THEN** the answer is `409` with `code` `already_running`, and no new verification is created

### Requirement: A manual physical verification starts for a chosen WAL range

A manual start SHALL accept `walSegmentId`, any WAL segment of the database, instead of `backupId` and compute the moment up to that segment's end; the list passes the range's last segment. It SHALL answer `202` with the pending verification and its moment. An unknown segment or one of another database SHALL get `404`, and WAL not restorable to the segment's end SHALL get `409` with `code` `no_restorable_backup`. The one-manual-verification-per-database rule SHALL cover backup and WAL alike.

#### Scenario: Manual start for a WAL range

- **WHEN** a member starts a verification of a WAL range whose last transaction committed at 12:00:00
- **THEN** the answer is `202` with a pending manual verification without `backupId` and with a restore moment one microsecond before 12:00:00

#### Scenario: An unknown segment

- **WHEN** a member starts a verification with a `walSegmentId` that does not exist
- **THEN** the answer is `404`, and no verification is created

#### Scenario: A segment of another database

- **WHEN** a member starts a verification with the `walSegmentId` of a segment of a database the member cannot manage
- **THEN** the answer is `404`, and no verification is created

#### Scenario: A WAL gap before the range

- **WHEN** a member starts a verification of a WAL range preceded by a WAL gap after the last backup
- **THEN** the answer is `409` with `code` `no_restorable_backup`, and no verification is created

#### Scenario: A backup verification is already pending

- **WHEN** a manual verification of a FULL of a physical database is waiting for an agent, and a member starts a verification of a WAL range of that database
- **THEN** the answer is `409` with `code` `already_running`, and no new verification is created

### Requirement: A manual verification start names exactly one target

A manual start request that sets both `backupId` and `walSegmentId`, or sets neither of them, SHALL get `400` with `code` `invalid_request`, and `errors` SHALL name both fields. A refusal SHALL NOT create a verification.

#### Scenario: Both fields set

- **WHEN** a manual start request sets both `backupId` and `walSegmentId`
- **THEN** the answer is `400` with `code` `invalid_request`, and `errors` names `backupId` and `walSegmentId`

#### Scenario: Neither field set

- **WHEN** a manual start request sets neither `backupId` nor `walSegmentId`
- **THEN** the answer is `400` with `code` `invalid_request`, and `errors` names `backupId` and `walSegmentId`

### Requirement: Physical verifications go only to agents that can run them

The server SHALL hand out a physical verification only to an agent that said in its claim request that it can run physical verifications. An agent without this flag SHALL get only logical verifications, and a physical verification SHALL stay pending for another agent.

#### Scenario: An agent of an earlier version

- **WHEN** only a physical verification is pending, and an agent without the physical verification support flag sends a claim
- **THEN** the answer is `204`, and the verification stays pending

#### Scenario: An agent of a new version

- **WHEN** a physical verification is pending, and an agent with the support flag and enough capacity sends a claim
- **THEN** the agent receives that verification

### Requirement: A physical verification reserves disk for the whole restore

Unless the agent declares staged cleanup, the server SHALL estimate `ceil(2 × C + B × R / F + R + (2 × N + E + L) × S + 1536)` MiB. Both estimates SHALL use the same inputs and shared disk rule in `backup-verification`. Unknown F, R or S, nonpositive F or S or a missing, empty or reversed backup range SHALL reserve all remaining capacity even with concurrent jobs. No work SHALL be assigned without positive free disk.

#### Scenario: Budget by the formula

- **WHEN** the agent supports physical verification without declaring staged cleanup and an automatic restore has a 4000 MiB FULL with 10000 MiB of data, a 500 MiB INCREMENTAL and 64 archived segments totaling 300 MiB compressed
- **AND** each backup covers one 16 MiB segment and an idle 100 GiB agent allows two concurrent verifications
- **THEN** the estimate is `2 × 4800 + 4500 × 10000 / 4000 + 10000 + (2 × 64 + 2 + 1) × 16 + 1536 = 34482` MiB
- **AND** the assignment allows 51200 MiB and reports 4800 MiB to transfer

#### Scenario: Budget of a manual verification without WAL

- **WHEN** the agent supports physical verification without declaring staged cleanup and a member selects a 500 MiB INCREMENTAL on a 4000 MiB FULL with 10000 MiB of data, without separately archived WAL
- **AND** each backup covers one 16 MiB segment and an idle 100 GiB agent allows two concurrent verifications
- **THEN** the estimate is `2 × 4500 + 4500 × 10000 / 4000 + 10000 + (2 + 1) × 16 + 1536 = 31834` MiB
- **AND** the assignment allows 51200 MiB and reports 4500 MiB to transfer

#### Scenario: A standalone FULL starts one byte before a segment boundary and ends on a boundary

- **WHEN** the agent supports physical verification without declaring staged cleanup and a member verifies only a 4000 MiB FULL with 10000 MiB of data, WAL from `0/FFFFFF` to `1/0` and 16 MiB segments
- **AND** an idle 64 GiB agent allows two concurrent verifications
- **THEN** the range covers 256 segments and both estimate and budget equal `29536 + 2 × 256 × 16 = 37728` MiB
- **AND** the transfer size remains 4000 MiB

#### Scenario: Embedded WAL puts the estimate above free disk

- **WHEN** the agent supports physical verification without declaring staged cleanup and the only pending verification needs 37728 MiB including embedded WAL and the agent has 32768 MiB free
- **THEN** the server returns `204` and leaves the verification pending with its attempt count unchanged

#### Scenario: Unequal ranges with 32 MiB segments

- **WHEN** the agent supports physical verification without declaring staged cleanup and a member selects the second incremental of a 4000 MiB FULL with 10000 MiB of data and two 500 MiB incrementals
- **AND** the backups cover 2, 1 and 3 segments of 32 MiB respectively and an idle 40 GiB agent allows two concurrent verifications
- **THEN** the budget is `34036 + (2 + 1 + 3 + 3) × 32 = 34324` MiB

#### Scenario: Embedded WAL cannot be estimated

- **WHEN** the source segment size is unknown or a selected backup stops at or before its start
- **AND** the agent allows two concurrent verifications and has 50000 MiB free
- **THEN** the agent receives all 50000 MiB

#### Scenario: Data size unknown

- **WHEN** the root FULL of the restore set has no recorded data size, and the agent's free disk is 50000 MiB
- **THEN** the assignment names a disk budget of 50000 MiB

#### Scenario: An increase in capacity gives a single verification more disk

- **WHEN** an idle agent allowing one verification claims the same physical restore estimated at 5937 MiB in separate runs with 10 GiB and 24 GiB of capacity
- **THEN** the assignments allow 10240 MiB and 24576 MiB respectively
- **AND** measuring 6513015267 bytes during either restore does not trigger a disk failure

#### Scenario: An earlier logical reservation limits the physical restore

- **WHEN** a 24 GiB agent with two concurrent verifications has reserved 15000 MiB for a logical verification and claims a physical restore estimated at 5937 MiB
- **THEN** the physical verification receives 9576 MiB
- **AND** a physical restore with an unknown FULL data size in the same starting conditions would also receive 9576 MiB

### Requirement: A physical verification runs only within its disk budget

If the disk estimate of a physical verification is larger than the agent's free disk, the server SHALL NOT assign it to that agent, and the verification SHALL stay pending with the same number of attempts. If the restore reaches the disk budget, the agent SHALL stop it and report an agent-side failure, which the server retries, not a backup failure. The message SHALL name the disk budget in megabytes and say that raising the agent's `--max-disk-gb` gives the restore more space.

#### Scenario: The budget does not fit

- **WHEN** the disk estimate of a physical verification is 34434 MB, the agent's free disk is 30000 MB, and no other verifications are pending
- **THEN** the answer to the claim is an empty `204`, and the verification stays pending with the same number of attempts

#### Scenario: The restore set does not fit into the budget

- **WHEN** during chain assembly the container writes more than 34434 MB with a budget of 34434 MB
- **THEN** the attempt ends with an agent-side failure, and the verification is retried
- **AND** the message contains `34434 MB` and `--max-disk-gb`

#### Scenario: The recovery script ran out of space

- **WHEN** the recovery script exits with a non-zero code and a no-space-left-on-device error before the disk watcher noticed that the 34434 MB budget was exceeded
- **THEN** the attempt ends with an agent-side failure, not a backup failure, and the verification is retried
- **AND** the message contains `34434 MB` and `--max-disk-gb`

### Requirement: A physical verification separates broken backups from agent-side failures

The verification SHALL report a manifest mismatch, chain assembly error, restore error, early end of WAL, final database connection failure or checksum mismatch as a backup failure. It SHALL report an unavailable verification image, an image without `zstd`, an interrupted restore set stream, a vanished container or a reached disk budget as an agent-side failure, which the server retries. Running out of space in the recovery script SHALL count as a reached disk budget.

#### Scenario: The restore set changed while being read

- **WHEN** retention removes an artifact of the restore set while the agent reads it
- **THEN** the attempt ends with an agent-side failure, and the verification is retried with a fresh restore set

#### Scenario: A database connection times out three times

- **WHEN** all three connection attempts for one database time out in an active verification within its disk budget
- **THEN** the verification fails with a connection error naming that database
- **AND** the server does not automatically repeat the restore

### Requirement: A storage is not removed while a verification reads its set

While the agent receives the restore set of a physical verification, saving a physical backup config that removes copies from a storage SHALL get `409` with `code` `in_use`, as with an open user restore stream. The config SHALL stay unchanged, and the stream SHALL continue.

#### Scenario: Removing a storage during a verification stream

- **WHEN** the agent receives the restore set of a physical verification, and a member saves the physical backup config without the storage that holds copies of the restore set
- **THEN** the answer is `409` with `code` `in_use`
- **AND** the config does not change, and the agent receives the restore set to the end

### Requirement: Physical verification history outlives backup removal

Removing a physical backup, including by retention, SHALL NOT remove the verifications of the database and SHALL NOT be refused because of them. A running verification SHALL continue if the agent has already received the restore set, and its report SHALL be accepted. The verifications of a physical database SHALL be removed together with the database.

#### Scenario: Retention removes a FULL that was verified

- **WHEN** retention removes a FULL that a completed verification restored from
- **THEN** the backup is removed, and the verification stays in the database's verification list

#### Scenario: A member removes a backup that was verified manually

- **WHEN** a member removes a physical backup that has a completed manual verification
- **THEN** the backup is removed, and the verification stays in the database's verification list with its `backupId`

#### Scenario: Retention removes WAL that was verified manually

- **WHEN** retention removes WAL segments together with the chain under a range that has a completed manual verification
- **THEN** the segments are removed, and the verification stays in the database's verification list with its restore moment

#### Scenario: Retention removes a FULL while a verification is running

- **WHEN** the agent has received the whole restore set of a physical verification, then retention removes the FULL of that restore set, and the agent sends a success report
- **THEN** the report is accepted, and the verification succeeds

### Requirement: Physical databases offer verifications in the interface

A physical PostgreSQL database SHALL show the "Verifications" tab and the verification section in its settings. The section SHALL offer the "after each backup" and "on a schedule" modes.

#### Scenario: Enabling verification after each FULL

- **WHEN** a member opens the verification section of a physical database, enables automatic verification, chooses "after each backup" and only FULL, and saves
- **THEN** the section closes and shows the "after each backup" mode with the FULL kind

### Requirement: After-backup kinds are chosen in a multi-select list

The backup kinds for the "after each backup" mode SHALL be chosen in a multi-select dropdown list of FULL and INCREMENTAL. For an unsaved config, only FULL SHALL be selected in it. INCREMENTAL SHALL be offered if the database's backup type includes it or it is already saved in the config. Saving without a chosen kind SHALL be unavailable.

#### Scenario: Default kind selection

- **WHEN** a member opens the verification section of a physical database with FULL and INCREMENTAL whose verification config was never saved, and chooses "after each backup"
- **THEN** the kinds dropdown list shows only FULL selected and offers to add INCREMENTAL

#### Scenario: Both kinds chosen

- **WHEN** a member chooses FULL and INCREMENTAL in the dropdown list and saves
- **THEN** the section shows the "after each backup" mode with the FULL and INCREMENTAL kinds

#### Scenario: The kind list is emptied

- **WHEN** a member removes all kinds from the dropdown list
- **THEN** saving is unavailable

#### Scenario: A database without INCREMENTAL

- **WHEN** the backup type of a physical database is FULL only, and INCREMENTAL is not saved in its verification config
- **THEN** the kinds dropdown list does not offer INCREMENTAL

#### Scenario: A saved INCREMENTAL on a database with FULL only

- **WHEN** the backup type of a physical database is FULL only, while its verification config has FULL and INCREMENTAL saved
- **THEN** the kinds dropdown list shows INCREMENTAL selected
- **AND** the member can remove INCREMENTAL and save the config with FULL only

### Requirement: The physical verification list shows the restored moment

The verification list of a physical database SHALL show for every completed verification the moment the cluster was restored to, the number of databases, their total size and the checksum state. A manual verification of a WAL range SHALL show its restore moment before it completes too. The details of a failed verification SHALL show the cause and the diagnostic output, as for a logical verification.

#### Scenario: A completed verification in the list

- **WHEN** a physical verification succeeded
- **THEN** its row shows the restore moment, the number of databases, the total size and the checksum state

#### Scenario: A pending WAL range verification in the list

- **WHEN** a manual verification of a WAL range is waiting for an agent
- **THEN** its row shows that WAL is being verified and the moment the cluster will be restored to

### Requirement: Physical backups offer a restore verification in their list

Every completed FULL and INCREMENTAL and every WAL range in the physical backup list SHALL have a restore verification action for a member who can manage the database. After confirmation, a manual verification of that row SHALL be created and the "Verifications" tab SHALL open. The confirmation for WAL SHALL say that the cluster will be restored to the latest restorable moment of the range. Running and failed backups SHALL NOT have this action.

#### Scenario: Verifying an INCREMENTAL from the backup list

- **WHEN** a member who can manage the database clicks the restore verification in the row of a completed INCREMENTAL and confirms the start
- **THEN** the "Verifications" tab opens, and its list has a pending manual verification

#### Scenario: Verifying a WAL range from the backup list

- **WHEN** a member who can manage the database clicks the restore verification in the row of a WAL range and confirms the start
- **THEN** the start names the last segment of that range, and the "Verifications" tab opens with a pending manual WAL verification

#### Scenario: Rows without the verification action

- **WHEN** the physical backup list shows a running FULL and a failed INCREMENTAL
- **THEN** none of these rows has the restore verification action

#### Scenario: A member with view access only

- **WHEN** a member who cannot manage the database opens the physical backup list
- **THEN** no row has the restore verification action

### Requirement: A physical verification restores on the major of its source cluster

A physical verification SHALL restore its set on the PostgreSQL major of the source cluster the set comes from, not on the major currently recorded for the database. The claimed assignment SHALL name that major.

#### Scenario: A backup taken before an upgrade

- **WHEN** a member starts a manual verification of a FULL taken from the database's PostgreSQL 17 source cluster after Databasus adopted an 18 cluster
- **THEN** the claimed assignment names major 17, and the agent restores the FULL on the PostgreSQL 17 minor its release names

#### Scenario: An automatic verification after adoption

- **WHEN** an automatic verification runs after the first FULL of an adopted PostgreSQL 18 cluster completed
- **THEN** the claimed assignment names major 18, and the restore set holds only backups and WAL of the 18 cluster

### Requirement: Both physical estimates count the selected backups and WAL

Both estimates SHALL use MiB. B sums stored backup sizes. W sums stored separate WAL sizes. C = B + W. F and R are the FULL's stored and source data sizes. S is the source WAL segment size. N counts separate segments. E sums whole segments touching each backup's inclusive start to exclusive stop, counting repeats separately across backups. L counts the last backup's segments. For a FULL alone E = L. The reported transfer size SHALL remain C.

#### Scenario: Two backups include the same segment

- **WHEN** a FULL and one incremental each cover just the same single segment with no separate WAL
- **THEN** E is 2, L is 1, N is 0 and the transfer size is B

### Requirement: Physical claims can declare staged cleanup

The server SHALL use the staged estimate only for claims with both `canVerifyPhysicalBackups` and `canUseStagedPhysicalRestore` true. An absent or false second flag SHALL preserve the previous estimate. The new flag alone SHALL NOT enable physical verification. Existing reservations SHALL keep their assigned limits.

#### Scenario: Different agent releases request the same verification

- **WHEN** two idle agents each have 24 GiB and one slot, and a chain requires 34482 MiB with all copies and 23134 MiB with staged cleanup
- **THEN** a physical agent omitting or denying staged cleanup receives `204` with no attempt spent
- **AND** an agent declaring both capabilities can claim the pending job with a 24576 MiB limit

#### Scenario: No physical support

- **WHEN** only staged cleanup is declared for a queue containing only a physical job
- **THEN** the claim returns `204` and leaves the job pending

### Requirement: Staged physical verification reserves the largest simultaneous use

For known inputs the staged estimate SHALL be `ceil(1536 + max(C + U, assembly, D + W + A, D + 2 × A))` MiB, rounded only at the end. U = B × R / F + E × S estimates unpacked inputs. D = R + L × S estimates the cluster. A = N × S estimates plain separate WAL. Assembly SHALL be U + D + W if the selected set includes any incremental and zero for a FULL alone, regardless of WAL coverage. The last two terms cover WAL preparation and replay including growth.

#### Scenario: Assembly sets the peak

- **WHEN** F = 4000, R = 10000, B = 4500 with one incremental, W = 300, N = 64, S = 16, E = 2 and L = 1
- **THEN** extraction, assembly, WAL preparation and replay estimate 16082, 21598, 11340 and 12064 MiB respectively
- **AND** the estimate is 23134 MiB and the transfer size is 4800 MiB

#### Scenario: A selected FULL has one copy of embedded WAL

- **WHEN** F = B = 4000, R = 10000, E = L = 256, S = 16 and no separate WAL is needed
- **THEN** extraction sets the estimate at 19632 MiB including the reserve

#### Scenario: Archived WAL dominates for a FULL without incrementals

- **WHEN** F = B = 4000, R = 10000, E = L = 1, S = 16, N = 512 and W = 500
- **THEN** replay sets the estimate at 27936 MiB including the reserve

#### Scenario: Exact remaining capacity after another reservation

- **WHEN** the staged estimate is 23134 MiB and another verification leaves exactly 23134 MiB available
- **THEN** the assignment receives 23134 MiB
- **AND** with one MiB less the job stays pending without spending an attempt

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

### Requirement: The agent uses staged recovery for physical verification

The agent SHALL declare staged cleanup alongside physical support and stream each physical download into a fresh measured workspace. It SHALL preserve the existing idle timeout, cancellation and five-attempt download limit. It SHALL start recovery only after a complete transfer. Local staging, checksum I/O and cleanup failures SHALL remain retryable agent failures. Disk exhaustion SHALL retain the assigned disk limit diagnostic.

#### Scenario: Automatic verification of an encrypted chain

- **WHEN** automatic verification follows a second incremental and more WAL arrives before download
- **THEN** the agent recovers the selected chain through the assigned WAL target and reports its database and page checksum checks

#### Scenario: Stream ends before its checksum list

- **WHEN** the stream stops after delivering a file but before the final checksum list
- **THEN** the agent treats the download as interrupted and retries from a clean directory
- **AND** only files from the successful download enter recovery, even when the new set has fewer incrementals
- **AND** a successful local retry leaves the verification's attempt count unchanged

#### Scenario: Recovery fails after the archives were released

- **WHEN** recovery reaches its disk limit after assembly
- **THEN** the agent reports a retryable disk failure and discards the container
- **AND** the original artifacts remain available for another download subject to normal retention

#### Scenario: The agent cannot read a staged file

- **WHEN** a local I/O error prevents generation or comparison of transfer checksums
- **THEN** the agent reports a retryable failure without a backup exit code or server startup

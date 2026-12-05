# Spec Delta

## MODIFIED Requirements

### Requirement: A restore token opens one restore set

Issuing a restore token SHALL answer `201` with the token, the time it expires, 15 minutes after it is issued, and the PostgreSQL major of the restore set's source cluster. The token SHALL keep that source cluster: its download SHALL build the set only from that cluster, and SHALL be refused when that set can no longer be built. A token SHALL name either a database with an optional target time, which restores to that time or to the latest restorable moment, or one full or incremental backup, which restores that backup and the backups it is built on without replaying WAL. An artifact SHALL enter a restore set only when it is available under the `physical-backup-copies` rule, that is, when it has a stored copy in any storage. The token SHALL be refused at issue, and no token issued, when:

- the database has no completed full backup, or the chosen backup is not completed or misses a backup it is built on: `409` with `code` `no_restorable_backup`;
- the target time is earlier than the earliest full backup, a WAL gap lies between the full backup and the target, reaching the target requires crossing a fork point that stops the timeline line, or only former-timeline WAL past a fork point covers the target: `409` with `code` `target_time_unreachable`. The PostgreSQL physical backup failover specification lists when a fork point stops the line, including a timeline above 1 whose verified history is not published;
- another download or restore stream of the same user is running: `409` with `code` `already_running`;
- the chosen backup does not exist: `404` with `code` `not_found`;
- the database is not a physical PostgreSQL database: `400` with `code` `invalid_request`.

#### Scenario: Restoring to the latest moment

- **WHEN** a viewer asks for a restore token of a database with a completed full backup and archived WAL after it, without a target time and with the required timeline history published
- **THEN** the response is `201` with a token, its expiry time and the PostgreSQL major of the restore set's source cluster

#### Scenario: Restoring a backup taken before an upgrade

- **WHEN** a viewer asks for a restore token of a backup taken from the database's PostgreSQL 17 source cluster after Databasus adopted an 18 cluster
- **THEN** the response is `201` and names PostgreSQL major 17

#### Scenario: A new cluster's FULL completes before the download

- **WHEN** a viewer gets a token to the latest moment after Databasus adopted an 18 cluster and before its first FULL completed, the answer names 17, and the 18 FULL completes before the download starts
- **THEN** the download holds the restore set of the 17 cluster

#### Scenario: A target time behind a WAL gap

- **WHEN** a viewer asks for a restore token to a time that lies after a gap in the archived WAL
- **THEN** the response is `409` with `code` `target_time_unreachable`, and its detail names the latest restorable position

#### Scenario: No full backup yet

- **WHEN** a viewer asks for a restore token of a database that has no completed full backup
- **THEN** the response is `409` with `code` `no_restorable_backup`

#### Scenario: A running download

- **WHEN** a user asks for a restore token while a backup download of the same user runs
- **THEN** the response is `409` with `code` `already_running`

#### Scenario: Artifacts split between two storages

- **WHEN** a full backup is stored only in A, the WAL after it is stored only in B, and both storages are in the config's list
- **THEN** a restore token to the latest moment is issued, and the restore set holds the full backup from A and the WAL from B

Archive-based restores SHALL follow the timeline line defined by the PostgreSQL physical backup failover specification. A restore set SHALL include archived WAL of a timeline above 1 only when that timeline's verified history is published and has a stored copy, and SHALL then include the history of every timeline on the line after the selected FULL's timeline. On a timeline the line leaves, the set SHALL include only the segments that start before the fork point's LSN; when that LSN falls inside a segment and the former timeline's copy of that segment is archived, they end with that copy. On the following timeline the set SHALL start with the segment holding that LSN, the segment whose range contains it. When the set contains WAL, the recovery script SHALL set `recovery_target_timeline` to the newest timeline in the set; a set without WAL SHALL NOT set a target timeline.

When the line stops at a fork point, a latest restore SHALL end at the end of the contiguous WAL on the last timeline the line reaches, or at the chain's newest completed backup when no WAL follows it, and SHALL NOT include WAL of later timelines or history files beyond that timeline. An explicit target beyond that point SHALL get `409` with `code` `target_time_unreachable`. Restoring an explicitly selected completed backup SHALL remain independent of separately archived WAL and history. Timeline 1 SHALL NOT require a history file.

#### Scenario: Latest restore while promoted timeline history is pending

- **WHEN** a completed backup on timeline 2 has subsequent archived WAL but its verified timeline history has not been published
- **THEN** a latest restore token is issued for recovery through that backup only
- **AND** the downloaded set excludes the subsequent WAL

#### Scenario: Target requires unpublished history

- **WHEN** an explicit restore target requires WAL after the newest included backup on timeline 2 and that timeline's verified history is not published
- **THEN** token issuance returns `409` with `code` `target_time_unreachable`
- **AND** no token is issued

#### Scenario: Explicit backup remains restorable

- **WHEN** a completed backup is selected by its identifier and separately archived history is unavailable
- **THEN** token issuance succeeds if that backup and its required backup ancestors remain available
- **AND** the restore set contains no additional archived WAL or history

#### Scenario: History becomes available

- **WHEN** the verified history for timeline 2 is published while its completed backups and contiguous archived WAL remain available
- **THEN** latest and targeted restore selection can include that WAL without creating another FULL

#### Scenario: First timeline needs no history

- **WHEN** a restore on timeline 1 has a completed backup and sufficient contiguous archived WAL
- **THEN** absence of a timeline history file does not restrict that restore

#### Scenario: Latest restore after a promotion

- **WHEN** a chain's newest completed backup is on timeline 1, the source was promoted to timeline 2, the history of timeline 2 is published and WAL is archived without a gap through the fork point and on timeline 2
- **THEN** a latest restore token is issued
- **AND** the downloaded set contains the chain's backups, timeline 1 WAL that ends before the fork point's LSN, the history of timeline 2 and timeline 2 WAL starting with the segment that holds that LSN
- **AND** the recovery script started from the set writes `recovery_target_timeline` set to 2, and the recovered cluster contains the newest archived rows of timeline 2

#### Scenario: Timeline 1 chain while the promoted timeline's history is pending

- **WHEN** a chain's newest completed backup is on timeline 1, the source was promoted to timeline 2, timeline 2 WAL is archived and the history of timeline 2 is not published yet
- **THEN** a latest restore token is issued
- **AND** the downloaded set contains the chain's backups and the contiguous timeline 1 WAL after them, and no timeline 2 WAL or history
- **AND** an explicit target that only timeline 2 WAL covers gets `409` with `code` `target_time_unreachable`

#### Scenario: A set without WAL

- **WHEN** a completed backup is restored by its identifier
- **THEN** the recovery script writes no `recovery_target_timeline`

#### Scenario: Incremental backup on a promoted timeline

- **WHEN** a chain has a FULL on timeline 1 and an incremental backup on timeline 2 that extends it, and a target lies after that incremental backup
- **THEN** the restore set contains the FULL, the incremental backups up to the target, the history of timeline 2 and timeline 2 WAL after the newest included backup
- **AND** it contains no timeline 1 WAL

## RENAMED Requirements

- FROM: `### Requirement: The physical backup list shows backups and WAL ranges with the storage they use`
- TO: `### Requirement: The physical backup list shows backups and WAL ranges with their copies`

## MODIFIED Requirements

### Requirement: The physical backup list shows backups and WAL ranges with their copies

Listing the physical backups of a database SHALL return its full backups, its incremental backups and its WAL ranges, newest first, each with its type, its status, its timeline, its positions in the WAL, its size and its times, together with the total storage the database's physical backups use. The total SHALL count every `STORED` copy of a full backup, an incremental backup and a WAL segment under the `backup-usage` rule, and SHALL NOT count `PENDING` and `FAILING` copies. Each row of a completed full or incremental backup SHALL hold its copies, first in the order of the current list and then the copies outside it, each with its status from `physical-backup-copies`: `STORED`, `PENDING` or `FAILING`. The row of a running, failed or cancelled backup SHALL NOT hold copies. A WAL range row SHALL hold one copy entry for each storage of the current list, combined as `physical-backup-wal-ranges` describes. The list SHALL filter by type, by status and by a time before which the rows were created. A page SHALL hold 50 rows unless the request asks for between 1 and 1000. A request for a database that has no physical backups because it is not a physical PostgreSQL database SHALL get `400` with `code` `invalid_request`.

#### Scenario: Listing a database's backups

- **WHEN** a viewer lists the physical backups of a database with one completed full backup and archived WAL after it
- **THEN** the response holds a WAL range row and the full backup row, and the total storage the backups use

#### Scenario: A page size out of range

- **WHEN** a client asks for a page of 1001 rows
- **THEN** the response is `400` with `code` `invalid_request`

#### Scenario: A backup copied to one of two secondary storages

- **WHEN** the config's list is A, B, C, a full backup is stored in A and B, and its copy in C is still being copied
- **THEN** the full backup row holds copies in the order A, B, C with the statuses `STORED`, `STORED`, `PENDING`

#### Scenario: A copy outside the list and a failing copy

- **WHEN** the config's list is A, B, a full backup is stored in A, its copy in B is `FAILING`, and its copy in C, which is no longer in the list, is `STORED`
- **THEN** the full backup row holds copies in the order A, B, C with the statuses `STORED`, `FAILING`, `STORED`

#### Scenario: Running, failed and cancelled backups

- **WHEN** the config's list is A, B, a full backup is being written to A, an earlier full backup failed, and an incremental backup was cancelled
- **THEN** the rows of the running, failed and cancelled backups hold no copies

#### Scenario: The total storage of a backup stored in two storages

- **WHEN** a database has one full backup of 200 MB, it is stored in A and B, and its copy in C is still `PENDING`
- **THEN** the total storage in the list response is 400 MB

### Requirement: A restore token opens one restore set

Issuing a restore token SHALL answer `201` with the token and the time it expires, 15 minutes after it is issued. A token SHALL name either a database with an optional target time, which restores to that time or to the latest restorable moment, or one full or incremental backup, which restores that backup and the backups it is built on without replaying WAL. An artifact SHALL enter a restore set only when it is available under the `physical-backup-copies` rule, that is, when it has a stored copy in any storage. The token SHALL be refused at issue, and no token issued, when:

- the database has no completed full backup, or the chosen backup is not completed or misses a backup it is built on: `409` with `code` `no_restorable_backup`;
- the target time is earlier than the earliest full backup, a WAL gap lies between the full backup and the target, reaching the target requires crossing a fork point that stops the timeline line, or only former-timeline WAL past a fork point covers the target: `409` with `code` `target_time_unreachable`. The PostgreSQL physical backup failover specification lists when a fork point stops the line, including a timeline above 1 whose verified history is not published;
- another download or restore stream of the same user is running: `409` with `code` `already_running`;
- the chosen backup does not exist: `404` with `code` `not_found`;
- the database is not a physical PostgreSQL database: `400` with `code` `invalid_request`.

#### Scenario: Restoring to the latest moment

- **WHEN** a viewer asks for a restore token of a database with a completed full backup and archived WAL after it, without a target time and with the required timeline history published
- **THEN** the response is `201` with a token and its expiry time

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

### Requirement: A pending backup request is evaluated without waiting for a full scheduler pass

The backup request job SHALL evaluate each pending backup request with the same decision as a full scheduler pass, wherever the request came from. It may come from a manual start, a WAL slot rebuild, a storage list change that leaves no chain to continue, or the assignment of a non-empty list after the list was cleared while backups were stored. The last two cases reset the physical history before they record a full backup request, so an assignment after clearing records the request even when the stored chain still lies in the assigned storage. Any other storage list change that leaves a chain to continue SHALL NOT record a full backup request. A chain whose FULL started before the latest physical history reset SHALL NOT be extendable. A request the decision accepts SHALL start its backup on the first pass of the backup request job that finds the database free. While the process of an earlier backup of that database is running, no backup SHALL start for the request, and the first pass after that process has ended SHALL apply the decision to it. An incremental request SHALL be cleared when incremental backups are not enabled or the database has no extendable chain, and it SHALL stay pending while a system identifier mismatch is unresolved. The job SHALL act only on databases with a pending request, whose backups are turned on and whose backup config has a non-empty storage list. A backup that is due only by its schedule SHALL start on the next full scheduler pass, which starts 15 seconds after the previous one ended.

#### Scenario: A requested full backup between full scheduler passes

- **WHEN** a member requests a full backup of a physical database and only the backup request job runs afterwards
- **THEN** the full backup starts, and it appears in the list

#### Scenario: A requested incremental backup between full scheduler passes

- **WHEN** a member requests an incremental backup of a physical database with an extendable chain and only the backup request job runs afterwards
- **THEN** an incremental backup on that chain starts, and it appears in the list

#### Scenario: A full request recorded by a WAL slot rebuild

- **WHEN** a WAL slot rebuild has recorded a full request for a database and only the backup request job runs afterwards
- **THEN** the full backup starts, and it appears in the list

#### Scenario: A full request recorded by a storage switch

- **WHEN** a member replaces the storage list A of a database with backups turned on with B, the database's only chain is stored only in A, and only the backup request job runs afterwards
- **THEN** a full backup in B starts, and it appears in the list

#### Scenario: A storage list change that keeps the chain records no request

- **WHEN** a member removes the secondary storage B from the list A, B of a database with backups turned on, the chain is stored in A, and only the backup request job runs afterwards
- **THEN** no backup starts, and the WAL stream statistics do not report a full backup as pending

#### Scenario: A full request recorded by an assignment after clearing

- **WHEN** a member assigns storage A to a database whose list was cleared while its chain stayed in A, and only the backup request job runs afterwards
- **THEN** a full backup in A starts, and no incremental backup continues the old chain

#### Scenario: A full request filed during a running backup

- **WHEN** a member requests a full backup while the process of an earlier backup of the same database is running, and a pass of the backup request job runs
- **THEN** no second backup starts, and the request stays pending
- **AND** after that process has ended, the next pass starts the requested backup

#### Scenario: A schedule that is due without a request

- **WHEN** the full cadence of a database becomes due, the database has no pending request, and only the backup request job runs
- **THEN** no backup starts until the next full scheduler pass

#### Scenario: An incremental request that the decision clears

- **WHEN** a database whose backup config does not enable incremental backups has a pending incremental request and no backup due, and a pass of the backup request job runs
- **THEN** no backup starts, and the request is gone

#### Scenario: A requested incremental backup with an unresolved mismatch

- **WHEN** a database with an extendable chain has an unresolved system identifier mismatch and a pending incremental request, and a pass of the backup request job runs
- **THEN** no backup starts, and the request stays pending
- **AND** a requested full backup of that database starts on the next pass

#### Scenario: A request of a database with backups turned off

- **WHEN** a database has a pending full request and its backups are turned off, and a pass of the backup request job runs
- **THEN** no backup starts, and the WAL stream statistics still report a full backup as pending
- **AND** after the backups are turned on, the next pass starts the requested backup

#### Scenario: A request of a database with no storage

- **WHEN** a database has a pending full request and its storage list is empty, and a pass of the backup request job runs
- **THEN** no backup starts, and the WAL stream statistics still report a full backup as pending

### Requirement: Cleanup preserves recovery points around repeated Patroni switches

On PostgreSQL 17, 18 and 19, physical backup cleanup and storage file deletion SHALL preserve the files, manifests, WAL and timeline histories required by recovery points still protected by retention after repeated Patroni switches. This SHALL include a reachable target before a switch, a target between a switch and the next completed backup, and a target after that backup.

#### Scenario: Retained targets around switches survive both cleanup stages

- **WHEN** two Patroni switchovers have completed, retention still protects a reachable target before the first switch, a target one minute after the newest switch that lies before the next completed backup on the promoted timeline, and a target after that backup, and physical cleanup and storage deletion have processed their work
- **THEN** newly downloaded sets for all three targets start independent PostgreSQL clusters with their respective rows, schema definitions and sequence definitions
- **AND** new generated-ID writes succeed in every recovered cluster
- **AND** each archive-based set includes the published history of every timeline after its FULL's timeline on its line

#### Scenario: Cleanup keeps the WAL that crosses a switch

- **WHEN** a completed FULL on the former timeline is retained, the promoted timeline's history is published, no backup has completed on the promoted timeline yet, a transaction later than a target after the switch is archived, and both cleanup stages have run
- **THEN** the WAL of the promoted timeline and its history remain archived
- **AND** that target receives a restore token, and the recovered cluster contains the rows committed up to it

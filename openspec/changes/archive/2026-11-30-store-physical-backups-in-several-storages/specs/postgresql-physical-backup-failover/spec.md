## RENAMED Requirements

- FROM: `### Requirement: Patroni timeline history is published for the recovery storage`
- TO: `### Requirement: Patroni timeline history is published for the storage list`
- FROM: `### Requirement: CloudNativePG timeline history is published for the recovery storage`
- TO: `### Requirement: CloudNativePG timeline history is published for the storage list`

## MODIFIED Requirements

### Requirement: PITR follows the timeline line across promotions

The system SHALL restore a point in time along the line of the newest timeline: the timelines the newest verified history lists as ancestors, each up to the fork point's LSN at which the line leaves it, followed by the newest timeline. A target on that line SHALL be reachable from the newest completed FULL on the line that completed at or before the target, through that chain's eligible incrementals and contiguous WAL, also when the WAL crosses one or more fork points. Reaching the target SHALL require the published verified history of every timeline after the FULL's timeline on the line. A history, a WAL segment and a backup SHALL count as present when they are available under the `physical-backup-copies` rule, that is, when they have a stored copy in any storage. The history and the WAL SHALL NOT be required to lie in the FULL's storage. The system SHALL NOT use a FULL completed after the target to make that target reachable.

WAL of a former timeline that starts at or after the fork point's LSN at which the line leaves it SHALL NOT be included in a restore set and SHALL NOT extend the reachable time. A target that only such WAL covers SHALL be refused. A fork point SHALL stop the line there when its timeline's history is not published, is marked conflicting, or was published by a Databasus version that did not record fork points. A history whose last stored copy went away with a storage removed from the list leaves the catalog and counts as unpublished until it is published again. A WAL segment that went away the same way becomes a WAL gap. Targets beyond a stopped fork point SHALL be refused from that chain with `409` and code `target_time_unreachable`. A FULL whose start LSN is at or after the fork point's LSN of every descendant of its timeline does not lie on the line of the newest timeline; it stays restorable by its backup identifier and is not used for targets by time or for the latest restore.

#### Scenario: Target falls during the newer FULL

- **WHEN** the requested target is later than the older FULL completion and earlier than the newer FULL completion on the same timeline
- **THEN** the restore uses the older FULL and contiguous WAL through the target, even when that WAL crosses the newer FULL start position

#### Scenario: Target crosses a promotion

- **WHEN** a target lies one minute after a promotion, before any backup on the promoted timeline has completed, and the WAL from the chain's latest eligible backup through the fork point and on the promoted timeline through the target is archived without a gap
- **THEN** the restore token is issued
- **AND** the restore set contains the chain's FULL and eligible incrementals, the former timeline's WAL up to the fork point, the promoted timeline's history and its WAL through the target
- **AND** the recovered cluster contains rows committed before and after the promotion up to the target

#### Scenario: A replacement FULL does not fill the earlier recovery gap

- **WHEN** a replacement FULL on the promoted timeline has completed and the target lies between the promotion and that FULL's completion
- **THEN** the restore does not use the replacement FULL, because it completed after the target
- **AND** the restore uses the earlier chain across the fork point, and a restore token is issued

#### Scenario: Target covered only by the former primary's lost WAL

- **WHEN** Databasus archived WAL of the former timeline beyond the fork point and a target is covered by that WAL alone
- **THEN** the request returns `409` with code `target_time_unreachable`
- **AND** no restore token is issued for that target

#### Scenario: Promoted timeline history is not published

- **WHEN** reaching the target requires WAL of a promoted timeline whose verified history is not published
- **THEN** the request returns `409` with code `target_time_unreachable`

#### Scenario: Promoted timeline history published without a fork point

- **WHEN** the promoted timeline's history was published by a Databasus version that did not record fork points and the target lies after that promotion
- **THEN** the request returns `409` with code `target_time_unreachable`

#### Scenario: Promoted timeline history or WAL in another storage

- **WHEN** the FULL is stored only in storage A, the promoted timeline's history or the WAL the target needs after the fork point is stored only in storage B, and both storages are in the config's list
- **THEN** a restore token is issued, and the restore set reads the FULL from A and the history and WAL from B

#### Scenario: The promoted timeline's history goes away with its only storage

- **WHEN** the only stored copy of the promoted timeline's history was in storage B, B is removed from the list, the source database no longer serves that history, and the target lies after that promotion
- **THEN** the restore token request returns `409` with code `target_time_unreachable`

#### Scenario: Two promotions before the target

- **WHEN** the target lies after a second promotion, both promoted timelines have published history, and WAL along the line is archived without a gap
- **THEN** the restore set crosses both fork points and the recovered cluster contains rows written on all three timelines up to the target

### Requirement: Patroni timeline history is published for the storage list

After each Patroni switch on PostgreSQL 17, 18 and 19, Databasus SHALL validate and publish the promoted timeline's history with its catalog entry in the primary storage of the config's list. Its copies in the other storages of the list follow `physical-backup-copies`. Archive-based recovery that crosses the switch SHALL include and use that history.

#### Scenario: History after the second switchover

- **WHEN** two Patroni switchovers have advanced the timeline twice and WAL is archived after each
- **THEN** each promoted timeline has valid history matching its source history and catalog metadata, with a stored copy in the primary storage
- **AND** a downloaded recovery set for a target after the second switch includes both histories and restores rows written on all three timelines

### Requirement: CloudNativePG timeline history is published for the storage list

After each CloudNativePG switch on PostgreSQL 17 and 18, Databasus SHALL validate and publish the promoted timeline's history with its catalog entry in the primary storage of the config's list. Its copies in the other storages of the list follow `physical-backup-copies`. Archive-based recovery that crosses the switch SHALL include and use that history.

#### Scenario: History after the second switchover

- **WHEN** two CloudNativePG switchovers have advanced the timeline twice and WAL is archived after each
- **THEN** each promoted timeline has valid history matching its source history and catalog metadata, with a stored copy in the primary storage
- **AND** a downloaded recovery set for a target after the second switch includes both histories and restores rows written on all three timelines

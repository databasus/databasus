# Spec Delta

## MODIFIED Requirements

### Requirement: A WAL segment overlapping a retained backup's recovery window is never deleted as unreferenced

The retention sweep SHALL treat a WAL segment as unreferenced only when no retained, successfully completed physical full backup has the segment on its timeline line and begins before the end of that segment, and the segment is not protected as pending history.

Being unreferenced establishes ownership eligibility only. The sweep SHALL apply `backup-deletion-protection` before removal. Protected or unresolved segments SHALL remain for later inspection without blocking eligible segments.

A full backup's line starts on its own timeline at its start LSN. It follows the line of the newest timeline, as the PostgreSQL physical backup failover specification defines it, including the conditions that stop the line at a fork point: history not published, marked conflicting, or published without a fork point. A history whose last stored copy went away with a storage removed from the list leaves the catalog and counts as unpublished until it is published again. A history SHALL count as published when it has a stored copy in any storage, not only in the full backup's storage. On a timeline the line leaves, the line holds the segments that start before the fork point's LSN. A full backup whose start LSN is at or after the fork point's LSN of every descendant of its timeline is not on the newest line; its own line is its timeline from its start, without an end.

A segment on a timeline above 1 is protected as pending history while that timeline has no published history entry and no completed full backup. This covers the time between the arrival of a promoted timeline's first WAL and the publication of its history. It also covers the time until a history that went away with a removed storage is published again.

Recovery positions inside a full backup do not fall on segment boundaries: a backup begins a short distance into the segment that holds it. The segment holding that position therefore begins earlier than the backup does, and it still carries every write recorded after the backup finished. That segment SHALL be retained.

#### Scenario: The full backup starts and ends inside one segment

- **WHEN** a full backup's start and end positions both fall inside a single WAL segment, and that segment has been archived
- **THEN** the retention sweep leaves the segment in place
- **AND** a restore to any point in time after the backup's end position and covered by the archived WAL succeeds

#### Scenario: A segment entirely older than every retained backup

- **WHEN** an archived WAL segment ends at or before the start of the earliest retained full backup whose line contains its timeline
- **THEN** the retention sweep deletes it as unreferenced only after protection clearance

#### Scenario: The anchoring backup is pruned

- **WHEN** retention removes the oldest full backup, and a later full backup remains whose start position falls inside a WAL segment that the removed backup used to anchor
- **THEN** that segment is still retained, because the remaining backup starts before the segment ends
- **AND** point-in-time restore from the remaining backup stays available

#### Scenario: WAL of a promoted timeline before its first backup

- **WHEN** the source was promoted to timeline 2, the history of timeline 2 is published, a completed full backup on timeline 1 is retained, and no backup on timeline 2 has completed
- **THEN** the retention sweep keeps the timeline 2 WAL from the segment holding the fork point's LSN onward, also while no full backup is running
- **AND** a restore to a target on timeline 2 from the timeline 1 full backup succeeds

#### Scenario: Promoted timeline WAL arrives before its history

- **WHEN** timeline 2 WAL is archived, the history of timeline 2 is not published yet, no full backup on timeline 2 has completed, and the retention sweep runs with no full backup running
- **THEN** the sweep keeps the timeline 2 WAL
- **AND** once the history is published, a restore to a target on timeline 2 from the timeline 1 full backup succeeds

#### Scenario: Promoted timeline behind a stopped fork point

- **WHEN** the history of timeline 2 is marked conflicting or was published without a fork point, and no full backup on timeline 2 has completed
- **THEN** the retention sweep deletes the timeline 2 WAL as unreferenced only after protection clearance

#### Scenario: The former primary's WAL beyond the fork point

- **WHEN** archived timeline 1 WAL starts at or after the fork point's LSN at which timeline 2 leaves timeline 1, and no retained full backup on timeline 1 started at or after that LSN
- **THEN** that WAL is on the line of no full backup, and the retention sweep deletes it as unreferenced only after protection clearance
- **AND** no restorable target depended on it, because restores follow the line of the newest timeline

#### Scenario: A full backup taken on the former timeline after the fork point

- **WHEN** a retained completed full backup on timeline 1 started after the fork point's LSN at which timeline 2 leaves timeline 1, for example on the former primary before it was fenced
- **THEN** its own timeline 1 WAL from its start is kept for as long as it is retained
- **AND** it stays restorable by its backup identifier

#### Scenario: The promoted timeline's history is stored only in a secondary storage

- **WHEN** a retained completed full backup on timeline 1 is stored only in storage A, the history of timeline 2 is stored only in storage B of the same list, no full backup on timeline 2 has completed, and the retention sweep runs with no full backup running
- **THEN** the retention sweep keeps the timeline 2 WAL from the segment holding the fork point's LSN onward
- **AND** a restore to a target on timeline 2 from the timeline 1 full backup succeeds

#### Scenario: The only copy of the promoted timeline's history goes away with its storage

- **WHEN** the list is A, B, the only stored copy of the history of timeline 2 lies in storage B, the timeline 2 WAL has stored copies in A, a completed full backup on timeline 1 is stored in A, no full backup on timeline 2 has completed, and B is removed from the list
- **THEN** the history of timeline 2 leaves the catalog, while the timeline 2 WAL rows and their copies in A remain after the removal
- **AND** they also remain after a retention sweep, which keeps them as pending history
- **AND** once the history is published again, a restore to a target on timeline 2 from the timeline 1 full backup succeeds

### Requirement: Deleting a full backup preserves WAL required by a surviving predecessor

Deleting a completed full backup SHALL retain its WAL when an older completed full backup remains on the same database and has that WAL on its timeline line. The older backup becomes the restore base after deletion and SHALL remain capable of replaying the shared WAL.

This rule applies when the FULL itself is removed. A `FULL_BACKUPS` retention policy may deliberately keep a FULL as a standalone restore point while removing its incrementals and owned WAL.

When a timeline history file becomes orphaned, cleanup SHALL also consider all otherwise unreferenced WAL on that timeline, even before the full backup starts. This exception SHALL never remove WAL needed by a surviving recovery path. All additional segments SHALL be included in the protection decision before the first removal batch. After clearance, all such segments SHALL leave the catalog before or together with their orphaned history.

#### Scenario: A newer full backup is deleted

- **WHEN** a completed full backup is deleted while an older completed full backup remains on the same timeline
- **THEN** no WAL is deleted with the newer full backup
- **AND** point-in-time restore during the deleted backup's former interval succeeds from the older backup

#### Scenario: A full backup on a promoted timeline is deleted

- **WHEN** a completed full backup on timeline 2 is deleted while a completed full backup on timeline 1 remains and its line continues on timeline 2
- **THEN** no timeline 2 WAL or timeline 2 history is deleted with the timeline 2 backup
- **AND** point-in-time restore during the deleted backup's former interval succeeds from the timeline 1 backup across the fork point

#### Scenario: The earliest surviving full backup is deleted

- **WHEN** a completed full backup has no older completed predecessor whose line contains its timeline
- **THEN** ordinary span cleanup removes only fully contained segments, with additional orphan timeline cleanup subject to the exception above
- **AND** a segment crossing the next full backup's start position remains available
- **AND** a timeline history is removed only when no surviving completed full backup has that timeline on its line

#### Scenario: An orphaned timeline includes earlier protected WAL

- **WHEN** deletion would orphan a history file and remove an older protected segment outside the full backup's ownership span
- **THEN** the entire cascade waits before deleting any WAL
- **AND** after clearance the additional unreferenced segments leave the catalog before or with the orphaned history, and both are gone when the cascade completes

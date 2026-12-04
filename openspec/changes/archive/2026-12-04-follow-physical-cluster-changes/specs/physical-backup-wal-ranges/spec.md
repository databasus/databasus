# Spec Delta

## MODIFIED Requirements

### Requirement: Where a WAL range ends

A WAL range SHALL end, and the next segment SHALL start a new range, when any of these holds:

- the next segment does not start where the previous segment on the same timeline ended (a gap),
- the next segment is on a different timeline,
- the next segment belongs to a different source cluster,
- a FULL or INCREMENTAL backup shown in the same list sits between the two segments in the list order.

#### Scenario: Gap in the WAL sequence

- **WHEN** one segment in the middle of a contiguous sequence is missing from the catalog
- **THEN** the list shows two WAL range rows, one on each side of the missing segment

#### Scenario: Timeline switch

- **WHEN** segments continue on a new timeline after a promotion
- **THEN** the segments of the new timeline form a range separate from the segments of the old timeline

#### Scenario: Backup between segments

- **WHEN** a FULL backup was created while WAL kept streaming
- **THEN** the list shows the FULL backup between two WAL range rows

#### Scenario: Backups filtered out

- **WHEN** the user filters the list to WAL only and the WAL around a FULL backup has no gap
- **THEN** the segments on both sides of that backup form one range row

#### Scenario: Source cluster change

- **WHEN** WAL continues from a PostgreSQL 18 cluster that Databasus adopted after `pg_upgrade`, and its first segment starts exactly where the 17 cluster's last segment ended on the same timeline number
- **THEN** the segments of the 18 cluster form a range separate from the segments of the 17 cluster

### Requirement: A range that follows a gap is marked

A WAL range row SHALL be marked as following a gap when an older committed segment exists on the same timeline of the same source cluster and the range does not start where the newest such segment ended. A range with no older segment on its timeline in its source cluster SHALL NOT be marked.

#### Scenario: Range after a missing segment

- **WHEN** a segment is missing between two ranges on the same timeline
- **THEN** the newer range is marked as following a gap
- **AND** the older range is not marked unless a gap also precedes it

#### Scenario: Oldest retained range

- **WHEN** retention has deleted every segment older than a range
- **THEN** that range is not marked as following a gap

#### Scenario: First range on a new timeline

- **WHEN** a range is the first one on its timeline
- **THEN** it is not marked as following a gap

#### Scenario: First range of a new source cluster

- **WHEN** a range is the first one of a source cluster that Databasus adopted, the previous source cluster has segments on the same timeline number, and the range does not start where the previous cluster's newest segment on that timeline ended
- **THEN** it is not marked as following a gap

### Requirement: The newest range grows in place

When a new segment of the same source cluster is committed right after the last segment of the newest range on the same timeline, and no FULL or INCREMENTAL backup was created after that range, the list SHALL update that range on the next refresh instead of adding a row. The range keeps its position and identity, and its last segment name, segment count, total size and last receive time change.

#### Scenario: Segment committed while the list is open

- **WHEN** the list shows the newest range with 240 segments and one more contiguous segment is committed
- **THEN** after the next refresh the same row shows 241 segments, the new last segment name, the larger size and the later end time
- **AND** the number of rows in the list does not change

#### Scenario: A contiguous segment of a new source cluster

- **WHEN** the list shows the newest range of the 17 source cluster, and the first segment of an adopted 18 cluster is committed starting exactly where that range ended on the same timeline number
- **THEN** after the next refresh the list shows a new row for the 18 segment, and the 17 range keeps its segment count

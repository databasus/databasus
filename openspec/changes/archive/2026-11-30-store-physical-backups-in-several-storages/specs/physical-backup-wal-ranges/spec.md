## MODIFIED Requirements

### Requirement: Consecutive WAL segments appear as one range row

The physical backup list SHALL show consecutive committed WAL segments as a single WAL range row. A range row SHALL show the names of its first and last segments, the number of segments, their total size, the time the first segment was received and the time the last segment was received. For each storage of the current list, in the order of that list, the row SHALL combine the copies of its segments in that storage into one status: `FAILING` when the copy of at least one segment is `FAILING`, otherwise `PENDING` when the copy of at least one segment is `PENDING`, otherwise `STORED`. The range boundaries SHALL NOT depend on the copy statuses.

#### Scenario: Continuous WAL after an incremental backup

- **WHEN** 240 contiguous WAL segments on one timeline were received after an incremental backup and before any later FULL or INCREMENTAL backup
- **THEN** the list shows one WAL range row for them
- **AND** that row shows the first and the last segment names, 240 segments, the sum of their sizes and the receive times of the first and the last segment

#### Scenario: A range partly copied to a secondary storage

- **WHEN** a range of 240 segments is stored in the primary storage A, 200 of their copies in B are stored, and 40 are still waiting or being copied
- **THEN** the row shows `STORED` for A and `PENDING` for B

#### Scenario: One segment of the range fails to copy

- **WHEN** the copy of one segment of the range in B fails, and the other copies are stored
- **THEN** the row shows `FAILING` for B

#### Scenario: A failing copy among waiting ones

- **WHEN** the copy of one segment of the range in B fails, and the copies of 39 other segments in B are still waiting
- **THEN** the row shows `FAILING` for B, not `PENDING`

#### Scenario: Copy statuses do not split a range

- **WHEN** 240 contiguous WAL segments on one timeline are stored in A, the copy of segment 120 in B is `FAILING`, and the other copies in B are `STORED`
- **THEN** the list shows one WAL range row of 240 segments
- **AND** that row shows `STORED` for A and `FAILING` for B

#### Scenario: A storage added in the middle of a range

- **WHEN** a range of 240 segments is stored in A, and storage C is added after the 100th segment was received
- **THEN** every segment of the range, including the first 100, has a copy in C
- **AND** the row shows `PENDING` for C until all of them are stored, and `STORED` after that

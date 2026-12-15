# Spec Delta

## MODIFIED Requirements

### Requirement: A physical verification reserves disk for the whole restore

The server SHALL estimate physical verification disk in MiB as `ceil(2 × C + B × R / F + R + (2 × N + E + L) × S + 1536)`, rounding up only the final sum.

- C is the compressed size of the selected backups and separately archived WAL. B is the compressed size of the backups alone.
- F and R are the root FULL's compressed size and source data size respectively.
- S is the source cluster's WAL segment size in MiB. N counts separately archived segments in the restore set.
- E sums the number of whole segments touching each selected backup's WAL range from its inclusive start to its exclusive stop. Count matching numbers independently across backups.
- L counts those segments in the last selected backup, whose WAL also occupies the assembled directory. E equals L for a standalone FULL.

If the estimate fits, the server SHALL apply the shared disk rule in `backup-verification`. If F, R or S is unknown, F or S is nonpositive, or any backup range is unknown, empty or reversed, the server SHALL allocate all remaining free disk even with concurrent verifications. The server SHALL NOT assign work without positive free disk.

#### Scenario: Budget by the formula

- **WHEN** an automatic restore has a 4000 MiB FULL with 10000 MiB of data, a 500 MiB INCREMENTAL and 64 archived segments totaling 300 MiB compressed
- **AND** each backup covers one 16 MiB segment and an idle 100 GiB agent allows two concurrent verifications
- **THEN** the estimate is `2 × 4800 + 4500 × 10000 / 4000 + 10000 + (2 × 64 + 2 + 1) × 16 + 1536 = 34482` MiB
- **AND** the assignment allows 51200 MiB and reports 4800 MiB to transfer

#### Scenario: Budget of a manual verification without WAL

- **WHEN** a member selects a 500 MiB INCREMENTAL on a 4000 MiB FULL with 10000 MiB of data, without separately archived WAL
- **AND** each backup covers one 16 MiB segment and an idle 100 GiB agent allows two concurrent verifications
- **THEN** the estimate is `2 × 4500 + 4500 × 10000 / 4000 + 10000 + (2 + 1) × 16 + 1536 = 31834` MiB
- **AND** the assignment allows 51200 MiB and reports 4500 MiB to transfer

#### Scenario: A standalone FULL starts one byte before a segment boundary and ends on a boundary

- **WHEN** a member verifies only a 4000 MiB FULL with 10000 MiB of data, WAL from `0/FFFFFF` to `1/0` and 16 MiB segments
- **AND** an idle 64 GiB agent allows two concurrent verifications
- **THEN** the range covers 256 segments and both estimate and budget equal `29536 + 2 × 256 × 16 = 37728` MiB
- **AND** the transfer size remains 4000 MiB

#### Scenario: Embedded WAL puts the estimate above free disk

- **WHEN** the only pending verification needs 37728 MiB including embedded WAL and the agent has 32768 MiB free
- **THEN** the server returns `204` and leaves the verification pending with its attempt count unchanged

#### Scenario: Unequal ranges with 32 MiB segments

- **WHEN** a member selects the second incremental of a 4000 MiB FULL with 10000 MiB of data and two 500 MiB incrementals
- **AND** the backups cover 2, 1 and 3 segments of 32 MiB respectively and an idle 40 GiB agent allows two concurrent verifications
- **THEN** the budget is `34036 + (2 + 1 + 3 + 3) × 32 = 34324` MiB

#### Scenario: Embedded WAL cannot be estimated

- **WHEN** the source segment size is unknown or a selected backup stops at or before its start
- **AND** the agent allows two concurrent verifications and has 50000 MiB free
- **THEN** the agent receives all 50000 MiB

#### Scenario: Data size unknown

- **WHEN** the root FULL of the restore set has no recorded data size, and the agent's free disk is 50000 MB
- **THEN** the assignment names a disk budget of 50000 MB

#### Scenario: An increase in capacity gives a single verification more disk

- **WHEN** an idle agent allowing one verification claims the same physical restore estimated at 5937 MB in separate runs with 10 GB and 24 GB of capacity
- **THEN** the assignments allow 10240 MB and 24576 MB respectively
- **AND** measuring 6513015267 bytes during either restore does not trigger a disk failure

#### Scenario: An earlier logical reservation limits the physical restore

- **WHEN** a 24 GB agent with two concurrent verifications has reserved 15000 MB for a logical verification and claims a physical restore estimated at 5937 MB
- **THEN** the physical verification receives 9576 MB
- **AND** a physical restore with an unknown FULL data size in the same starting conditions would also receive 9576 MB

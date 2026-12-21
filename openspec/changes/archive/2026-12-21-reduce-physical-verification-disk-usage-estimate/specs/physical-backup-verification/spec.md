# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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

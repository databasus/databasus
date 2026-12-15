# Spec Delta

## MODIFIED Requirements

### Requirement: A physical verification reserves disk for the whole restore

The disk estimate of a physical verification SHALL equal `2 × C + B × R / F + R + 2 × N × S + 1536` MB, rounded up to a megabyte. Here C is the compressed size of the restore set, B is the compressed size of its backups, F and R are the compressed size and the data size of the root FULL, N is the number of WAL segments of the restore set and S is the WAL segment size of the source. If the estimate fits, the server SHALL set the budget by the shared disk rule in `backup-verification`. If F, R or S is unknown, the budget SHALL be the agent's whole free disk, even with multiple concurrent verifications. No verification SHALL be assigned without positive free disk.

#### Scenario: Budget by the formula

- **WHEN** the restore set consists of a FULL with a compressed size of 4000 MB and a data size of 10000 MB, an INCREMENTAL with a compressed size of 500 MB and 64 WAL segments of 16 MB with a total compressed size of 300 MB, and an idle 100 GB agent allows two concurrent verifications
- **THEN** the estimate is 2 × 4800 + 4500 × 10000 / 4000 + 10000 + 2 × 64 × 16 + 1536 = 34434 MB
- **AND** the assignment allows 51200 MB

#### Scenario: Budget of a manual verification without WAL

- **WHEN** a manual verification chooses an INCREMENTAL with a compressed size of 500 MB on top of a FULL with a compressed size of 4000 MB and a data size of 10000 MB, and an idle 100 GB agent allows two concurrent verifications
- **THEN** the estimate is 2 × 4500 + 4500 × 10000 / 4000 + 10000 + 0 + 1536 = 31786 MB
- **AND** the assignment allows 51200 MB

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

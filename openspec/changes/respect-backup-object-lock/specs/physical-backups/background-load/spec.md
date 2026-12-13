# Spec Delta

## MODIFIED Requirements

### Requirement: Retention runs once a minute and reads each closed chain's WAL once

The retention cleaner SHALL run once a minute. To decide which closed chains fall outside ordinary retention and in what order, including the grace check, it SHALL read each closed chain's archived WAL at most once per pass, as a summary rather than as individual segment records, and SHALL NOT read WAL outside that chain's span along its timeline line. A summary over a line that crosses fork points MAY take one query per timeline on the line. Deleting an eligible chain and sweeping WAL that belongs to no chain are outside this rule and keep reading individual segments.

Protection summaries SHALL cover only artifacts actually selected for removal. A known future deadline in that set prevents repeated scans. After ordinary selection, bounded protection inspection of due candidates MAY read individual references, including those outside the owned spans that removing orphan history would delete. A pass SHALL inspect at most 100 physical file references per database, including orphan sweeps. It SHALL preserve progress, back off unresolved checks and give other due candidates a turn. Standalone orphan cleanup SHALL defer protected or unresolved segments independently.

#### Scenario: Idle instance with retained chains

- **WHEN** a retention pass runs and ordinary policy retains every chain or each proposed removal has a known future deadline
- **THEN** no individual archived WAL segment record is loaded to decide that

#### Scenario: A chain becomes eligible for deletion

- **WHEN** a closed chain falls outside the configured retention and outside the grace period and passes the protection check
- **THEN** its deletion begins within about one minute

#### Scenario: A known deadline is in the future

- **WHEN** a chain falls outside retention but a segment due for deletion is protected for another week
- **THEN** recurring passes skip the chain without a per-segment provider scan

#### Scenario: Only dependents expire

- **WHEN** FULL_BACKUPS keeps a protected full and a shared WAL segment but drops unprotected dependents
- **THEN** protection on the retained files does not prevent removal of eligible incrementals and their exclusively owned WAL

#### Scenario: Historical evidence is missing

- **WHEN** a closed chain falls outside ordinary retention and inspection is due
- **THEN** the bounded inspection can read the selected files even if protection ultimately remains unknown

#### Scenario: Inspection spans several passes

- **WHEN** 250 references need inspection and one destination is unavailable
- **THEN** each pass checks at most 100 references, subsequent passes continue from saved progress and inaccessible references wait for retry
- **AND** no partial removal begins on the unresolved chain while unrelated eligible chains can proceed

#### Scenario: Standalone orphan sweep

- **WHEN** orphan WAL includes locked, unreadable and eligible segments while no chain expires
- **THEN** the sweep removes only eligible segments, retaining the others without deletion requests until their checks allow removal

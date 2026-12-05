# Spec Delta

## MODIFIED Requirements

### Requirement: Only the newest completed full backup can head an extendable chain

A chain SHALL be extendable only when its full backup is the newest successfully completed full backup of the database, belongs to the database's current source cluster, and none of the chain's incremental backups ended with a broken chain. Every older chain SHALL be closed by its newer full backup. WAL gaps inside a chain SHALL NOT change its state.

#### Scenario: Newest chain is healthy

- **WHEN** the newest completed full backup has no incremental backup with a broken chain
- **THEN** that chain is the extendable chain
- **AND** every older chain is reported as closed

#### Scenario: Newest chain is broken by an incremental backup

- **WHEN** an incremental backup of the newest chain ended with a broken chain
- **THEN** the database has no extendable chain
- **AND** the newest chain is listed with the closed chains that retention and restore consider

#### Scenario: Newest chain has a WAL gap

- **WHEN** the newest chain is missing a WAL segment in the middle of its span
- **THEN** the chain stays extendable

#### Scenario: The window after a new source cluster is adopted

- **WHEN** Databasus adopted a new source cluster and its first FULL has not completed, while the newest completed FULL belongs to the previous source cluster
- **THEN** the database has no extendable chain
- **AND** the previous source cluster's newest chain is listed with the closed chains that retention and restore consider

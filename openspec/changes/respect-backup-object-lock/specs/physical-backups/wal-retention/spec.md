# Spec Delta

## MODIFIED Requirements

### Requirement: Deleting a full backup preserves WAL required by a surviving predecessor

Deleting a completed full backup SHALL retain its WAL when an older completed full backup remains on the same database and has that WAL on its timeline line. The older backup becomes the restore base after deletion and SHALL remain capable of replaying the shared WAL.

This rule applies when the FULL itself is removed. A `FULL_BACKUPS` retention policy may deliberately keep a FULL as a standalone restore point while removing its incrementals and owned WAL.

When a timeline history file becomes orphaned, cleanup SHALL also consider all otherwise unreferenced WAL on that timeline, even before the full backup starts. This exception SHALL never remove WAL needed by a surviving recovery path. All additional segments SHALL be included in the protection decision before the first removal batch.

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
- **AND** after clearance only unreferenced segments can be removed

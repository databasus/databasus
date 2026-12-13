# Spec Delta

## Purpose

Keep a backup restorable while any affected copy is protected and make delayed removal of its files visible to operators.

## ADDED Requirements

### Requirement: Protection is checked before removing history

Before catalog removal Databasus SHALL check every owned version, including hidden ones, in the removal set. This set includes all stored copies of a logical backup, all affected artifacts and copies of a physical cascade, or one Databasus archive in one destination. Each set SHALL wait for its latest deadline, release of all holds and resolution of unknown protection.

#### Scenario: An older version is protected

- **WHEN** the current version is unlocked but a hidden version of the same owned key remains protected
- **THEN** manual deletion is refused and retention keeps the whole backup without issuing deletion calls

#### Scenario: Copies finish at different times

- **WHEN** a local copy is unprotected and two S3 copies expire on different dates
- **THEN** all three remain available until the later date, including when a copy was added after the original backup

#### Scenario: An administrator extends a lock

- **WHEN** the recorded date has passed but the provider reports a later date or a legal hold
- **THEN** the whole deletion waits for the extension or release and the backup remains restorable

#### Scenario: A backup predates the upgrade

- **WHEN** cleanup selects an older backup without recorded protection
- **THEN** Databasus checks actual provider protection before removal and retains the backup if that check fails

### Requirement: A refused manual deletion changes nothing

After authorization and existing conflicts, a protected deletion SHALL return 409 with `backup_protected` and the latest UTC `protectedUntil` when expiry is known. A hold SHALL take precedence over uncertainty and return 409 `backup_protected` without a date. Otherwise uncertainty SHALL override dates with 409 `backup_protection_unknown` without a date. Neither refusal SHALL remove records, interrupt work, queue deletion or schedule the user's request for later.

#### Scenario: Twenty days remain

- **WHEN** an authorized member tries to delete a backup protected for another 20 days
- **THEN** the interface disables known blocked deletion, shows the local expiry date and time and preserves existing restore or download actions
- **AND** a direct request receives the same protection decision even if the screen is stale

#### Scenario: An indefinite hold or an unavailable check

- **WHEN** deletion depends on an indefinite hold or unreadable protection
- **THEN** the interface distinguishes a hold from a failed check, explains the next step and shows no invented date

#### Scenario: A timed copy, a held copy and an unreadable copy

- **WHEN** a request includes all three copies
- **THEN** the interface shows a hold and the response is 409 `backup_protected` without `protectedUntil`
- **AND** after release of the hold, unresolved inspection gives 409 `backup_protection_unknown` and a retry message without a date
- **AND** once inspection succeeds only the latest active deadline is shown and returned with `backup_protected`

#### Scenario: Manual deletion after expiry

- **WHEN** protection has ended and other deletion guards allow a fresh manual request
- **THEN** deletion can proceed even before the automatic retention period ends

### Requirement: Released holds restore the delete action

Databasus SHALL recheck published files on indefinite hold independently of policy expiry with bounded work and a retry interval capped at one hour. The next refreshed view after confirmed release SHALL enable eligible deletion without automatically executing a refused request.

#### Scenario: The administrator releases a hold before expiry

- **WHEN** the administrator lifts the only hold on a backup still within ordinary retention
- **THEN** reinspection restores the delete action on refresh while the backup stays listed and no deletion is scheduled

### Requirement: Protection details obey existing access boundaries

Protection checks SHALL respect existing workspace and role rules before contacting storage or reporting a deadline. Neither the interface nor errors SHALL expose provider credentials, raw errors or inaccessible storage identities. Databasus SHALL never request a protection override.

#### Scenario: Another workspace requests deletion

- **WHEN** a nonmember without instance administrator rights supplies a protected backup ID
- **THEN** the ordinary 404 response reveals no protection information and no storage request occurs

#### Scenario: Instance administrator outside the workspace

- **WHEN** an instance administrator without membership tries to remove a protected backup
- **THEN** the same protection conflict applies as for an authorized member

### Requirement: Administrative removal preserves deferred cleanup

Deleting a database or changing storage assignments SHALL remain possible after a warning, subject to existing guards. These operations SHALL NOT wait for provider availability or lock expiry. Each removed file SHALL retain a durable cleanup obligation. A locked file alone SHALL NOT make an unpublished or cancelled upload appear as a restorable backup.

#### Scenario: Cleanup outlives the source database

- **WHEN** a database is deleted while a file is protected and Databasus restarts
- **THEN** the database stays deleted and cleanup waits for protection to end before permanently removing the file
- **AND** an ordinary storage deletion still reports pending work until completion or explicit abandonment

# databasus-backup-alerts Specification

## Purpose
Warns the instance owner when Databasus backups fail, become incomplete or stale, or are disabled by removing all destinations, using the existing system mail service and the in-app incident state.

## Requirements

### Requirement: Protection health includes failures and missing execution

Databasus SHALL take into account the delivery results and the age of the last successful snapshot for each current destination. If the dump failed or no copy was delivered, health shows failure. If copies reached only some of the destinations, health shows partial protection. Each destination SHALL keep the earliest scheduled run that is not yet covered by a successful copy whose snapshot time is no earlier than that run. The overdue deadline is the time of that run plus 15 minutes, including when the job did not start or got stuck. Later runs, polls, retries and schedule edits SHALL NOT move or erase this deadline. A successful delivery covers every run up to its snapshot time, and a later run becomes the next outstanding one if it is already due. A destination that is still waiting for its first copy, as well as a pending first or resumed backup, SHALL NOT be considered protected. The first deadline of a new destination SHALL depend on how it appeared. A destination added by saving settings and the first destination of the installation get a deadline 15 minutes after they appear, together with an immediate backup. A storage that became a destination later in every-storage mode gets a deadline 15 minutes after the first scheduled run since Databasus saw it as a destination. Schedule edits affect future runs and do not erase outstanding deadlines or the age of past successful copies.

#### Scenario: Scheduler never starts a due backup

- **WHEN** a scheduled run has no successful copy after the 15-minute window
- **THEN** the installation shows an overdue backup, even if no job failed

#### Scenario: Only one destination succeeds

- **WHEN** the backup was saved to one destination out of two
- **THEN** health shows partial protection and names the storage without a copy, without claiming that all copies failed

#### Scenario: Root admin adds a destination in settings

- **WHEN** root admin saves settings that add a storage to the destinations
- **THEN** a backup is requested immediately, and the deadline of this destination comes 15 minutes after the save

#### Scenario: A storage appears later in every-storage mode

- **WHEN** every-storage mode is on, destinations already exist, the schedule is daily at 04:00 UTC, and a member creates a storage at 03:20
- **THEN** the first deadline of the new storage is 04:15, and until that time it is not overdue

#### Scenario: Five-minute schedule never starts a backup

- **WHEN** a five-minute schedule first becomes due at 12:00, and this destination has no successful copy
- **THEN** the overdue deadline stays 12:15 despite the runs at 12:05, 12:10 and 12:15
- **AND** at 12:15 the destination becomes overdue rather than getting a new window

#### Scenario: A fresh copy covers several outstanding occurrences

- **WHEN** this destination accepts a copy with snapshot time 12:12
- **THEN** the runs at 12:00, 12:05 and 12:10 are covered, and the due run at 12:15 gets the deadline 12:30
- **AND** late delivery of a snapshot taken before 12:00 does not clear the 12:00 deadline

### Requirement: Removing the last destination immediately reports stopped protection

If a saved settings change left zero destinations while there was at least one destination before it, a stopped-protection incident SHALL open immediately. Such a change is deselecting the last selected storage, excluding the last storage that is not excluded, or turning every-storage mode off with an empty manual selection. The incident opens bypassing the initial setup condition, the "no more than a third" threshold and the ordinary overdue window. A failed or rolled-back save SHALL NOT open the incident. An installation that never had destinations SHALL NOT receive the stopped-protection email. When a destination appears again, Databasus immediately requests a backup and keeps a resuming incident until at least one new copy is saved. Failures of the remaining destinations are still evaluated independently.

#### Scenario: Final selected destination is removed

- **WHEN** root admin successfully removes the last destination
- **THEN** stopped protection is visible immediately, and an email can be sent if everything mail needs is in place

#### Scenario: Final storage is excluded in every-storage mode

- **WHEN** every-storage mode is on, one storage remains not excluded, and root admin adds it to the exclusions
- **THEN** a stopped-protection incident opens immediately

#### Scenario: Every-storage mode is switched off with an empty manual selection

- **WHEN** every-storage mode is on, destinations exist, the manual selection is empty, and root admin turns the mode off
- **THEN** a stopped-protection incident opens immediately

#### Scenario: Final removal cannot be saved

- **WHEN** saving the removal of the last destination failed
- **THEN** the previous settings stay in effect, and no stopped-protection notification is created

### Requirement: System mail supplements the persistent in-app incident

With system SMTP configured and a usable address on the root-admin account, each new backup incident SHALL request a system email to that account. Without either prerequisite, it SHALL remain visible in-app and SHALL NOT be reported as emailed. No workspace notifier or recipient selection SHALL be required. Emails SHALL carry the condition, last successful snapshot time when known and safe destination identifiers, but no credentials, key, signed links or raw provider output. SMTP acceptance SHALL be recorded separately from backup success. Mail failure SHALL not change a successful archive result or suppress the in-app warning.

#### Scenario: SMTP is absent

- **WHEN** a backup incident starts without system SMTP
- **THEN** root admin sees the incident and missing-SMTP guidance, and no email is recorded as sent

#### Scenario: Mail server rejects delivery

- **WHEN** the mail server rejects an incident email
- **THEN** the backup incident remains visible with a mail-delivery failure and successful storage copies remain successful

### Requirement: Incident delivery survives restarts without flooding the owner

The first email SHALL be eligible immediately after incident creation. Repeated failures, retries, status polling and restarts SHALL update the existing incident rather than request an email for every event. Continuing incidents SHALL request at most one successfully accepted reminder per 24 hours. Failed mail attempts SHALL retry with bounded backoff and a recorded next attempt rather than on every poll. A newly eligible SMTP configuration or root-admin address SHALL allow an unresolved unsent incident to be delivered. Recovery SHALL clear the resolved condition and stale pending mail; a later genuine recurrence SHALL be eligible for a new initial email. At-least-once delivery around an interrupted SMTP acknowledgment SHALL be documented rather than claimed as exactly once.

#### Scenario: Storage retries and application restarts

- **WHEN** repeated delivery failures and a restart occur during one already emailed incident
- **THEN** no additional reminder is accepted before the 24-hour reminder window

#### Scenario: SMTP becomes available during an incident

- **WHEN** an unresolved incident has never been emailed and system SMTP becomes configured
- **THEN** its initial email becomes eligible without requiring another backup failure

### Requirement: Overdue deadlines follow the schedule in UTC

A destination's due times and overdue deadlines SHALL follow the schedule's slots in UTC, the same slots the backup runs at. The time zone the server runs in SHALL NOT move a due time, so a backup that ran on schedule SHALL NOT be reported as overdue and SHALL NOT cause an incident email.

#### Scenario: A backup on schedule on a server west of UTC

- **WHEN** the server runs in the America/Sao_Paulo time zone, system SMTP is configured, root admin has an email address, a daily schedule at 04:00 UTC makes a successful copy at 04:00 UTC, and the incident check runs at 07:16 UTC
- **THEN** the destination is healthy, no overdue incident opens, and no incident email reaches root admin

#### Scenario: The next deadline after a copy on schedule

- **WHEN** the server runs in a time zone other than UTC, a daily schedule at 04:00 UTC makes a successful copy at 04:00 UTC, no other copy is made, and root admin reads the backup status at 04:01 UTC on the following day
- **THEN** the destination's overdue time is 04:15 UTC on that following day

### Requirement: An incident opens only when no more than a third of the destinations have a fresh copy

An incident of failure, partial protection or overdue backup SHALL open only when there are more than zero counted destinations and no more than a third of them are healthy. Healthy and overdue destinations are counted. A destination whose last attempt failed is not counted until its deadline, and neither is one waiting for its first copy: a retry or the next run may still cover it. When more than a third become healthy, such an incident SHALL close.

#### Scenario: One of two storages fails

- **WHEN** of two destinations, one is healthy and the other is overdue
- **THEN** no incident opens, and neither an email nor a floating notification appears
- **AND** the status block in the section shows partial protection and the error of the failed storage

#### Scenario: Two of three storages fail

- **WHEN** of three destinations, one is healthy and two are overdue
- **THEN** a partial-protection incident opens, and root admin receives an email if mail is configured

#### Scenario: Six storages, four of them failing

- **WHEN** of six destinations, two are healthy and four are overdue
- **THEN** a partial-protection incident opens

#### Scenario: Six storages, three of them failing

- **WHEN** of six destinations, three are healthy and three are overdue
- **THEN** no incident opens

#### Scenario: The only storage is overdue

- **WHEN** the only destination is overdue
- **THEN** an overdue incident opens

#### Scenario: A short network failure

- **WHEN** a delivery attempt to the only destination failed because of a network drop, and the next attempt a minute later succeeds before the deadline
- **THEN** no incident opens, and no email is sent
- **AND** until the retry succeeds, the status block in the section shows the error of the last attempt

#### Scenario: Retries keep failing until the deadline

- **WHEN** delivery attempts to the only destination fail one after another, and its deadline has passed
- **THEN** the destination becomes overdue, and an overdue incident opens

#### Scenario: New storages wait for their first copy

- **WHEN** three destinations are healthy, and members have just created six more storages whose deadline has not come yet
- **THEN** no incident opens, because waiting storages are not counted

#### Scenario: New storages keep failing their first copy

- **WHEN** three destinations are healthy, and six new storages never received a copy by their deadline
- **THEN** nine destinations are counted, exactly a third of them are healthy, and a partial-protection incident opens

#### Scenario: A failed dump

- **WHEN** the dump failed, and the last attempt of every destination is a failure, but their deadline has not passed yet
- **THEN** no incident opens until the deadline comes, and the status block shows the failure

#### Scenario: Every destination waits for its first copy

- **WHEN** every destination is waiting for its first copy or the next attempt, and none has passed its deadline
- **THEN** no incident of failure, partial protection or overdue backup opens

#### Scenario: A failing storage recovers

- **WHEN** an incident is open with two overdue destinations out of three, and one of these storages receives a fresh copy
- **THEN** the incident closes

#### Scenario: Resuming is not closed by the threshold

- **WHEN** a stopped-protection incident is open, root admin added a destination again, and it has not received a copy yet
- **THEN** the incident stays open until a new copy is saved, regardless of the threshold

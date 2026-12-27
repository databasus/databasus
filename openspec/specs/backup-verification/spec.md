# Backup Verification Specification

## Purpose

Defines the relationship between on-demand backup verification and the configuration that controls automatic verification runs.

## Requirements

### Requirement: Manual verification is independent of automatic scheduling

The system SHALL allow an authorized user to enqueue and run a manual backup verification while automatic verification is disabled.

#### Scenario: Enqueue manual verification while automatic verification is disabled

- **WHEN** an authorized user requests manual verification of an eligible backup whose automatic verification is disabled and no other manual verification for that database is pending or running
- **THEN** the system accepts the request and keeps the manual verification pending for an agent

#### Scenario: Disable automatic verification while a manual verification is pending

- **WHEN** automatic verification is disabled for a database with a pending manual verification
- **THEN** the manual verification remains pending

#### Scenario: Disable automatic verification while a manual verification is running

- **WHEN** automatic verification is disabled for a database with a running manual verification
- **THEN** the manual verification remains running and can reach its normal terminal status

### Requirement: Disabling automatic verification cancels only automatic runs

The system SHALL cancel non-terminal automatic verification runs when automatic verification is disabled without canceling manual verification runs for the same database.

#### Scenario: Disable automatic verification with a time-based run

- **WHEN** automatic verification is disabled for a database with a pending or running time-based verification
- **THEN** the system cancels that automatic verification

#### Scenario: Disable automatic verification with an after-backup run

- **WHEN** automatic verification is disabled for a database with a pending or running after-backup verification
- **THEN** the system cancels that automatic verification

#### Scenario: Manual and automatic runs coexist when scheduling is disabled

- **WHEN** automatic verification is disabled for a database with both manual and automatic non-terminal verifications
- **THEN** the system cancels the automatic verifications and leaves the manual verifications unchanged

### Requirement: A verification accepts only ignorable errors that say nothing about the backup

An ignorable error is an error that the PostgreSQL restore tool reported and skipped, and that still lets the restore count as successful. When the restore tool of a verification exits with an error, the verification agent SHALL count the restore as successful only if two conditions hold. First, the tool reports how many errors it skipped, and it listed exactly that many errors. Second, every listed error is an ignorable error of a verification: the `public` schema that already exists in the restore target, or an extension that the verification environment cannot create, together with the comment on that extension. The agent SHALL judge by the tool's whole error output, however long it is.

When the restore tool fails because the restore ran out of the job's disk budget, the agent SHALL report the failure without the tool's exit code, so the backend retries the verification instead of rejecting the backup, as before this change. Any other failure that is not made only of ignorable errors, a count that does not match the listed errors, or a missing count SHALL fail the verification with the tool's exit code.

A missing extension is an ignorable error of a verification because the verification environment does not carry the extensions of the source. A restore into the user's database does not treat it as ignorable, as the `database-tool-failure-output` spec states.

#### Scenario: Only extensions the environment lacks

- **WHEN** the restore tool of a verification exits with an error, reports 4 skipped errors and lists two extensions that are not available, each with the failed comment on it
- **THEN** the verification completes and collects the statistics of the restored database

#### Scenario: Only the existing public schema

- **WHEN** the restore tool of a verification exits with an error, reports 1 skipped error and lists only that the `public` schema already exists
- **THEN** the verification completes

#### Scenario: A missing extension that the data depends on

- **WHEN** the restore tool reports that an extension is not available, and then that a type from it and a table using that type do not exist
- **THEN** the verification fails with the tool's exit code

#### Scenario: The count does not match the listed errors

- **WHEN** the restore tool reports 3 skipped errors but lists only 2, both about an extension that is not available
- **THEN** the verification fails with the tool's exit code

#### Scenario: Ignorable errors that make the output long

- **WHEN** the restore tool lists more than 8 KiB of errors about extensions that are not available and reports their exact count
- **THEN** the verification completes

#### Scenario: A non-zero exit without a count

- **WHEN** the restore tool exits with an error and does not report how many errors it skipped
- **THEN** the verification fails with the tool's exit code

#### Scenario: The restore runs out of the job's disk budget

- **WHEN** the restore tool exits with an error that reports no space left on the device of the restore container
- **THEN** the agent reports the failure without the tool's exit code, and the backend retries the verification instead of rejecting the backup

### Requirement: Removing a backup removes its verifications

Whenever a logical backup is removed, whether a member deletes it, retention drops it, its database's backup config moves to another storage or its database is deleted, its verifications SHALL be removed in the same step, whatever their status, a running one included. When that removal is refused, the backup and all its verifications SHALL stay. Deleting a database SHALL also remove its verification config.

#### Scenario: A member deletes a verified backup

- **WHEN** a member deletes a logical backup that has a completed verification, a running one and a pending one
- **THEN** the response is `204`, and none of the three verifications is listed for the database any more

#### Scenario: Retention drops a verified backup

- **WHEN** a database's retention no longer keeps a backup that has a verification
- **THEN** after the next retention check the backup is not listed, and its verification is no longer listed for the database

#### Scenario: The storage of a verified backup changes

- **WHEN** a member saves a database's backup config with another storage while one of its backups has a verification
- **THEN** the save succeeds, the backup is not listed, and its verification is no longer listed for the database

#### Scenario: A database with verifications is deleted

- **WHEN** a member deletes a database that has a verification config and verified backups
- **THEN** the response is `204`, and no verification or verification config of the database remains

#### Scenario: A refused deletion keeps the verifications

- **WHEN** a member deletes a database while one of its logical backups is in progress, and another backup of it has a verification
- **THEN** the response is `409` with `code` `in_use`, the backup is still listed, the verification is still listed for the database, and the database's verification config is still returned

### Requirement: Only an instance admin manages verification agents

Creating, listing, rotating the token of and deleting verification agents SHALL be allowed only to an instance admin authenticated under `api-http-server`. Any other signed-in user SHALL get `403` with `code` `permission_denied`, an unauthenticated request SHALL get `401` with `code` `unauthenticated`, and neither SHALL change anything. Creating an agent and rotating its token SHALL return the agent's token once, in that response only. No other response SHALL carry that token or its hash. After a rotation the previous token SHALL stop authenticating the agent. A deleted agent SHALL no longer be listed, its token SHALL stop authenticating it, and a verification it was running SHALL be handed back for another agent while attempts remain, as when an agent goes silent. Agents SHALL be listed newest first, one page at a time, and a cursor the list did not issue SHALL get `400` with `code` `invalid_request`.

#### Scenario: An admin creates an agent

- **WHEN** an instance admin creates an agent with a name
- **THEN** the response is `201` with the agent and its token, and the agent is listed without a token

#### Scenario: Paging the agents

- **WHEN** an admin lists three agents two per page
- **THEN** the first page holds the two newest and a cursor, and the second page holds the oldest and no cursor

#### Scenario: A request without a session

- **WHEN** a request with neither a valid session nor a valid personal token creates or lists agents
- **THEN** each response is `401` with `code` `unauthenticated`, and no agent is added

#### Scenario: A workspace owner manages agents

- **WHEN** a workspace owner who is not an instance admin creates, lists, rotates the token of or deletes an agent
- **THEN** each response is `403` with `code` `permission_denied`, the list an admin reads is unchanged, and the agent's heartbeat with its current token still succeeds

#### Scenario: A rotated token

- **WHEN** an admin rotates an agent's token and the agent then sends a heartbeat with the previous token and with the new one
- **THEN** the heartbeat with the previous token is refused with `401`, and the one with the new token succeeds

#### Scenario: A deleted agent

- **WHEN** an admin deletes an agent that is running a verification
- **THEN** the agent is no longer listed, its next heartbeat is refused with `401`, and after the scheduler's next pass the verification is pending again with one more attempt

#### Scenario: An unknown agent

- **WHEN** an admin rotates the token of or deletes an agent that does not exist or was deleted
- **THEN** the response is `404` with `code` `not_found`

### Requirement: Any signed-in user sees whether agents exist

Any signed-in user SHALL be able to read how many verification agents exist, so the interface can say whether a verification can run. The answer SHALL carry only the number, and nothing that identifies an agent.

#### Scenario: A member reads the number of agents

- **WHEN** a member who is not an instance admin reads the number of agents while two agents exist and a third was deleted
- **THEN** the answer is `200` with the number 2 and no agent's ID, name or token

### Requirement: A database has one verification config

Reading the verification config of a database SHALL return the saved config, or the default when none was saved. The default of a logical database is: automatic verification off, run after each backup, a weekly interval schedule on Sunday at 04:00, an empty list of physical backup kinds, and only the failure notification. The default of a physical PostgreSQL database is: automatic verification off, the interval type, a daily interval schedule at 04:00, FULL as the only backup kind that starts a verification after a backup, and only the failure notification.

Saving SHALL replace every editable field: whether automatic verification is on, whether it runs after each backup or on an interval schedule, the schedule, the physical backup kinds that start a verification after a backup, and which outcomes send a notification. A save with automatic verification on and the interval type SHALL need a valid schedule. The physical backup kinds SHALL be only FULL and INCREMENTAL. A save of a physical database with automatic verification on and the after-each-backup type SHALL need at least one backup kind. The INCREMENTAL kind SHALL be accepted also for a physical database whose backup type does not currently include INCREMENTAL: such a kind starts a verification only when the database makes an INCREMENTAL backup. A save of a logical database with a non-empty list of physical backup kinds SHALL be rejected. A save with an invalid schedule, schedule type, backup kind or notification SHALL get `400` with `code` `invalid_request` and the field in `errors`, and SHALL change nothing.

#### Scenario: A database without a saved config

- **WHEN** a member reads the verification config of a logical database whose config was never saved
- **THEN** the answer is the default config of a logical database, including an empty list of physical backup kinds

#### Scenario: Saving a config

- **WHEN** a member saves a config of a logical database with automatic verification on, the interval type with a weekly schedule and both notifications, and reads it again
- **THEN** the save answers `200` with the saved config, and the read returns the same values

#### Scenario: An invalid schedule

- **WHEN** a member saves a config with automatic verification on, the interval type and a cron schedule whose expression does not parse
- **THEN** the response is `400` with `code` `invalid_request` and the schedule in `errors`, and the config is unchanged

#### Scenario: The default of a physical database

- **WHEN** a member reads the verification config of a physical PostgreSQL database whose config was never saved
- **THEN** the answer is: automatic verification off, the interval type, daily at 04:00, the FULL backup kind, and only the failure notification

#### Scenario: A physical database after each FULL and INCREMENTAL

- **WHEN** a member saves a config of a physical database with automatic verification on, the after-each-backup type and the kinds FULL and INCREMENTAL, and reads it again
- **THEN** the save answers `200`, and the read returns the after-each-backup type and the kinds FULL and INCREMENTAL

#### Scenario: INCREMENTAL for a database with FULL only

- **WHEN** a member saves a config of a physical database whose backup type is FULL only, with the after-each-backup type and the kinds FULL and INCREMENTAL
- **THEN** the save answers `200` with both kinds

#### Scenario: A physical database after each backup without kinds

- **WHEN** a member saves a config of a physical database with automatic verification on, the after-each-backup type and an empty list of kinds
- **THEN** the response is `400` with `code` `invalid_request` and the backup kinds in `errors`, and the config is unchanged

#### Scenario: An invalid backup kind

- **WHEN** a member saves a config of a physical database with the after-each-backup type and a list of kinds that contains WAL or an unknown value
- **THEN** the response is `400` with `code` `invalid_request` and the backup kinds in `errors`, and the config is unchanged

#### Scenario: A logical database with physical backup kinds

- **WHEN** a member saves a config of a logical database with a list of kinds that contains FULL
- **THEN** the response is `400` with `code` `invalid_request` and the backup kinds in `errors`, and the config is unchanged

### Requirement: A manual verification starts only for a completed backup

Starting a manual verification of a logical backup SHALL answer `202` with the verification pending, without waiting for an agent. A backup that is not completed SHALL get `409` with `code` `backup_not_completed`. A second manual verification of a database while one is pending or running SHALL get `409` with `code` `already_running`. Neither refusal SHALL create a verification.

#### Scenario: Starting a verification

- **WHEN** a member starts a verification of a completed backup
- **THEN** the response is `202` with a pending manual verification of that backup, and reading it returns the same

#### Scenario: A backup that is not completed

- **WHEN** a member starts a verification of a failed backup
- **THEN** the response is `409` with `code` `backup_not_completed`, and the database's list of verifications is unchanged

#### Scenario: A manual verification is already pending

- **WHEN** a member starts a manual verification of a database that already has a pending manual one
- **THEN** the response is `409` with `code` `already_running`, and only the first verification is listed

### Requirement: A pending or running verification can be cancelled

Cancelling a pending or running verification SHALL answer `200` with the verification cancelled. When an agent runs it, the agent's next heartbeat that reports it as current SHALL list it among the verifications to abort. Cancelling a verification that is completed, failed or cancelled SHALL get `409` with `code` `not_running` and SHALL change nothing.

#### Scenario: Cancelling a running verification

- **WHEN** a member cancels a verification that an agent is running
- **THEN** the response is `200` with the verification cancelled, and the agent's next heartbeat that reports the verification as current lists it among the verifications to abort

#### Scenario: Cancelling a finished verification

- **WHEN** a member cancels a completed verification
- **THEN** the response is `409` with `code` `not_running`, and the verification is still completed

### Requirement: The verifications of a database are listed newest first

The verifications of a database SHALL be listed newest first, one page at a time, with a cursor that leads to the next page and is absent on the last one. A list entry SHALL carry the verification's status, trigger, attempts, times, durations and results, without the row counts of its tables. Reading one verification SHALL also return the row count of each table the agent counted. A cursor the list did not issue SHALL get `400` with `code` `invalid_request`.

#### Scenario: Paging the verifications

- **WHEN** a member lists the verifications of a database that has three, two per page
- **THEN** the first page holds the two newest and a cursor, and the second page holds the oldest and no cursor

#### Scenario: Table counts of one verification

- **WHEN** a member reads a completed verification after its agent reported two tables
- **THEN** the answer holds both tables with their row counts, and the list entry of the same verification holds none

#### Scenario: A foreign cursor

- **WHEN** a member lists the verifications of a database with a cursor the list did not issue
- **THEN** the response is `400` with `code` `invalid_request`

### Requirement: A verification agent authenticates with its own token

Every agent operation SHALL name the agent in its path and SHALL carry that agent's current token as a bearer token. The operation SHALL run only when the token belongs to the named agent and the agent is not deleted. A missing token, a token of another agent, a user's session token, a token replaced by a rotation, a deleted agent, an unknown agent and an agent ID that is not a UUID SHALL each get `401` with `code` `unauthenticated` and the same `detail`, so the response does not reveal which check failed, and SHALL change nothing. The server SHALL log each refusal with its reason and the client's address, and SHALL NOT log the token.

Agent requests SHALL be limited per agent: within one second the eleventh and later requests for the same agent ID SHALL get `429` with `code` `rate_limited`.

#### Scenario: Credentials that do not belong to the agent

- **WHEN** a heartbeat for an agent is sent without a token, with an invalid token, with an instance admin's session token and with the token of another agent
- **THEN** each response is `401` with `code` `unauthenticated` and the same `detail`, and the agent's last seen time does not change

#### Scenario: An unknown agent

- **WHEN** a heartbeat is sent with a token to the path of an agent ID that no agent has
- **THEN** the response is `401` with `code` `unauthenticated` and the same `detail`

#### Scenario: An agent ID that is not a UUID

- **WHEN** a heartbeat is sent to an agent path whose ID is not a UUID
- **THEN** the response is `401` with `code` `unauthenticated`

#### Scenario: Too many requests for one agent

- **WHEN** eleven heartbeats with valid credentials go to one agent within one second
- **THEN** the first ten succeed, and the eleventh gets `429` with `code` `rate_limited`

### Requirement: A verification agent reports its memory in megabytes

A heartbeat SHALL include the required nonnegative integer `maxRamMb` with the memory the agent may use in megabytes, as given to the agent. The server SHALL store that value and SHALL return it in megabytes in the list of verification agents. An explicit zero SHALL remain valid. The agents list in the interface SHALL show the memory of any agent that reported more than zero, with the unit that fits the value, such as "512 MB" or "4 GB". Stored memory SHALL survive upgrades without being reset or converted again.

A heartbeat without `maxRamMb`, including one that supplies memory only in whole gigabytes, SHALL get 400 with code `invalid_request`. The server SHALL neither infer memory from another unit nor replace a missing value with zero. Rejection SHALL leave the stored capacity and last-seen timestamp unchanged.

#### Scenario: An agent with less than one gigabyte of memory

- **WHEN** an agent started with 512 MB of memory sends a heartbeat
- **THEN** the list of verification agents returns that agent with `512` as its memory in megabytes, and the agents list shows "512 MB RAM" for it

#### Scenario: An agent with whole gigabytes of memory

- **WHEN** an agent started with 4096 MB of memory sends a heartbeat
- **THEN** the list of verification agents returns `4096` as its memory in megabytes, and the agents list shows "4 GB RAM" for it

#### Scenario: Memory is explicitly zero

- **WHEN** a valid agent sends a heartbeat with `maxRamMb` equal to zero
- **THEN** the heartbeat succeeds and stores zero megabytes

#### Scenario: Memory is omitted or reported only in gigabytes

- **WHEN** a valid agent sends a heartbeat without `maxRamMb`, with or without a gigabyte memory value
- **THEN** the response is 400 with code `invalid_request`
- **AND** the stored capacity and last-seen timestamp stay unchanged

#### Scenario: Persisted memory survives the upgrade

- **WHEN** the instance upgrades with an agent whose stored memory is 2048 megabytes
- **THEN** the list of verification agents still returns 2048 megabytes before the next heartbeat

### Requirement: New assignments require a fresh accepted heartbeat

For an authenticated, non-deleted agent with an otherwise valid claim request, the server SHALL assign new verification work only if it has previously accepted a heartbeat from that agent and that heartbeat is no more than five minutes old. A heartbeat exactly five minutes old SHALL remain eligible; one older than five minutes SHALL be expired. An agent without an accepted heartbeat or with an expired heartbeat SHALL receive an empty `204` response, even when pending work fits the capacity in its claim.

Withholding an assignment SHALL leave pending verification status, ownership and attempt count unchanged and SHALL NOT refresh the agent's last-seen time or capacity. Another eligible agent SHALL be able to claim that pending work. An agent SHALL regain eligibility when the server accepts a new heartbeat, using the same registration and current token.

This rule SHALL govern new assignments only. An agent SHALL remain listed and included in the registered-agent count while it exists, regardless of assignment eligibility. A user SHALL still be able to enqueue a verification while no agent is eligible. Existing ownership, cancellation and lifecycle rules SHALL continue to govern streams and reports for previously assigned work.

#### Scenario: A registered agent has never sent an accepted heartbeat

- **WHEN** an authenticated agent with no accepted heartbeat claims work and a pending verification fits its claimed capacity
- **THEN** the response is an empty `204`
- **AND** the verification stays pending with no assigned agent and the same attempt count
- **AND** the agent's last-seen time and stored capacity do not change

#### Scenario: A fresh accepted heartbeat allows an assignment

- **WHEN** an agent claims fitting pending work less than five minutes after an accepted heartbeat
- **THEN** it receives the assignment through the normal claim response

#### Scenario: The accepted heartbeat is exactly five minutes old

- **WHEN** an agent claims fitting pending work exactly five minutes after its last accepted heartbeat
- **THEN** it remains eligible and receives the assignment

#### Scenario: The accepted heartbeat has expired

- **WHEN** an agent claims fitting pending work more than five minutes after its last accepted heartbeat
- **THEN** the response is an empty `204`
- **AND** the verification stays pending with no assigned agent and the same attempt count
- **AND** repeated claims do not refresh the accepted heartbeat or consume attempts

#### Scenario: A healthy agent takes work withheld from an expired agent

- **WHEN** an expired agent receives no assignment and another agent with a fresh accepted heartbeat claims the same fitting pending verification
- **THEN** the healthy agent receives the assignment with no attempt consumed by the refused claim

#### Scenario: A recovered agent sends a valid heartbeat

- **WHEN** an agent without an accepted heartbeat or with an expired heartbeat sends a valid heartbeat and then claims fitting pending work
- **THEN** the heartbeat is accepted and the claim receives an assignment without new registration or token rotation

### Requirement: Rejected heartbeats do not establish or extend assignment eligibility

A rejected heartbeat SHALL NOT establish or refresh the last accepted heartbeat used for assignment eligibility. Its rejection SHALL preserve the previously accepted timestamp and stored capacity. If there is no previously accepted heartbeat, the agent SHALL remain ineligible. If one exists, its original five-minute window SHALL continue to determine eligibility: a rejected request SHALL neither extend that window nor revoke it early.

#### Scenario: Only an incompatible heartbeat has been sent

- **WHEN** the server rejects an agent's heartbeat that supplies memory only in gigabytes and the agent has no previously accepted heartbeat
- **THEN** a subsequent otherwise valid claim receives an empty `204` and fitting pending work remains unassigned

#### Scenario: Rejected heartbeats do not renew an earlier accepted heartbeat

- **WHEN** an agent sends an accepted heartbeat, later sends rejected heartbeats, and claims fitting pending work more than five minutes after the accepted heartbeat
- **THEN** the response is an empty `204`, even if a rejected heartbeat was sent recently
- **AND** the stored capacity and last-seen timestamp remain those of the accepted heartbeat

#### Scenario: A rejected request does not revoke a fresh accepted heartbeat

- **WHEN** an agent sends an accepted heartbeat, later sends a rejected heartbeat and claims fitting pending work within the original five-minute window
- **THEN** the agent remains eligible based on the accepted heartbeat
- **AND** the rejected heartbeat changes neither stored capacity nor the accepted timestamp

### Requirement: An agent's capacity and report are checked before they are used

A heartbeat or a claim with a negative capacity value SHALL get `400` with `code` `invalid_request`. A refused heartbeat SHALL leave the stored capacity unchanged, and a refused claim SHALL assign no verification. A report with a status other than completed or failed, or with a table statistic that lacks its schema name or its table name, SHALL get `400` with `code` `invalid_request` and SHALL change nothing.

#### Scenario: A heartbeat with a negative capacity

- **WHEN** an agent sends a heartbeat with a negative memory value
- **THEN** the response is `400` with `code` `invalid_request`, and the agent's stored capacity does not change

#### Scenario: A claim with a negative capacity

- **WHEN** an agent claims a verification with a negative disk capacity while a pending verification would fit a valid capacity
- **THEN** the response is `400` with `code` `invalid_request`, and the verification is still pending

#### Scenario: A report with an unknown status

- **WHEN** an agent reports a verification it runs with a status that is neither completed nor failed
- **THEN** the response is `400` with `code` `invalid_request`, and the verification is still running

#### Scenario: A report with an unnamed table

- **WHEN** an agent reports completion of a verification it runs with a table statistic whose table name is empty
- **THEN** the response is `400` with `code` `invalid_request`, and the verification is still running

### Requirement: An agent is told a verification is gone only when it no longer owns it

The backup stream and the report of a verification SHALL answer `410` with `code` `verification_gone` when the verification does not exist, is no longer running, or is assigned to another agent. For a verification of a logical backup, the same SHALL happen when its backup has been deleted. For a physical verification, the stream SHALL answer the same way in three cases: the database has no restorable restore set for an automatic verification; the backup chosen for a manual verification, or a backup it is built on, no longer exists; or the moment fixed for a manual verification of a WAL range is no longer restorable. In these cases the server first marks the verification failed without a retry. Deleting physical backups after the agent has received the restore set SHALL NOT make the report of a physical verification answer `410`. After a `410`, the agent SHALL drop the verification without retrying. When the server fails for a reason the agent did not cause, such as an unreadable stored backup file, the operation SHALL answer `500` with `code` `internal`, and the agent SHALL retry it as it retries any other server failure. An agent operation SHALL answer no error code other than `invalid_request`, `unauthenticated`, `rate_limited`, `verification_gone` and `internal`.

#### Scenario: A report after the verification was cancelled

- **WHEN** an agent reports completion of a verification that a user cancelled after the agent claimed it
- **THEN** the response is `410` with `code` `verification_gone`, and the verification stays cancelled

#### Scenario: A report for an unknown verification

- **WHEN** an agent reports completion of a verification ID that does not exist
- **THEN** the response is `410` with `code` `verification_gone`

#### Scenario: The backup stream after the verification was cancelled

- **WHEN** an agent requests the backup stream of a verification that a user cancelled after the agent claimed it
- **THEN** the response is `410` with `code` `verification_gone`, and the verification stays cancelled

#### Scenario: A verification reclaimed by another agent

- **WHEN** an agent claims a verification, goes silent until the verification is handed to a second agent that claims it, and then requests its backup stream and reports it
- **THEN** both responses are `410` with `code` `verification_gone`, and the verification is still running and assigned to the second agent

#### Scenario: The stored backup cannot be read

- **WHEN** an agent requests the backup stream of a verification it claimed, and the backup's stored file is missing
- **THEN** the response is `500` with `code` `internal`, and the verification is still running and assigned to the agent

#### Scenario: The restore set of a physical verification disappeared before the stream started

- **WHEN** an agent requests the stream of an automatic physical verification it claimed, and the database no longer has a restorable restore set
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The chosen backup of a manual physical verification was deleted before the stream started

- **WHEN** an agent requests the stream of a manual physical verification it claimed, and the chosen backup has already been deleted
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The FULL under the chosen INCREMENTAL was deleted before the stream started

- **WHEN** an agent requests the stream of a manual verification of an INCREMENTAL backup it claimed, and the FULL under that INCREMENTAL has already been deleted, although the database has another restorable chain
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The moment of a WAL range verification is no longer restorable

- **WHEN** an agent requests the stream of a manual verification of a WAL range it claimed, and the FULL under the fixed moment has already been deleted, although the database has a newer chain
- **THEN** the response is `410` with `code` `verification_gone`, and the verification has failed without a new attempt

#### Scenario: The report of a physical verification after its FULL was deleted

- **WHEN** the agent has received the restore set of a physical verification, retention deleted the FULL of that restore set, and the agent reports success
- **THEN** the response is `204`
- **AND** the verification completes successfully from the report, instead of staying running or failing

### Requirement: The agent screen ends its loads recoverably

Loading the verification agents for the first time SHALL end in the list or in translated feedback with an explicit retry, and a failed first load SHALL never read as an empty list. While that failure is shown, the periodic refresh SHALL send no request, only the retry SHALL reload, and creating an agent SHALL be disabled. Creating an agent SHALL also be disabled while a deletion or any load of the list runs, including the reload after a deletion, so no create dialog can be open when the failure appears. A failed background refresh SHALL keep the shown agents and show no feedback, and the next refresh SHALL try again. A refresh while a dialog is open SHALL leave the dialog and its entered values as they are. A confirmed deletion SHALL reload the list, so the deleted agent leaves at once and a refresh already running cannot bring it back. A failed reload SHALL show its reason with a retry, as a failed first load does. A refused creation SHALL keep the dialog open with the entered name. A refused rotation SHALL keep its dialog open and reveal no token. A refused deletion SHALL keep the agent in the list. Each refusal SHALL show its reason once, and none of these failures SHALL use a blocking alert.

#### Scenario: The first load fails

- **WHEN** an admin opens the agent screen and the request for the agents fails
- **THEN** the screen shows the translated reason with a retry instead of an empty list
- **AND** a refresh tick while the reason is shown sends no request for the agents, and creating an agent is disabled
- **AND** a successful retry shows the agents and enables creating, and a failed retry keeps the reason and the retry

#### Scenario: The first load is running

- **WHEN** the first load, a retry or the reload after a deletion of the agents is running
- **THEN** creating an agent is disabled

#### Scenario: The server becomes unreachable

- **WHEN** the agents are shown and the periodic refreshes keep failing
- **THEN** the agents stay on the screen and no message appears
- **AND** a later refresh that succeeds shows the current agents

#### Scenario: A dialog is open

- **WHEN** a refresh tick occurs while a dialog is open
- **THEN** the list refreshes, and the dialog and its entered values stay as they are

#### Scenario: A refused creation

- **WHEN** the server refuses to create an agent
- **THEN** the dialog stays open with the entered name, and the reason appears once

#### Scenario: A refused rotation

- **WHEN** the server refuses to rotate an agent's token
- **THEN** the rotate dialog stays open, the reason appears once, and no token is revealed

#### Scenario: A confirmed deletion

- **WHEN** the server confirms an agent's deletion, including while a refresh is running or refreshes are failing
- **THEN** the agent leaves the list at once, and a refresh that was already running does not bring it back
- **AND** creating an agent is disabled from the deletion request until the reload succeeds
- **AND** a successful reload shows the remaining agents, and a failed one shows the reason with a retry

#### Scenario: A refused deletion

- **WHEN** the server refuses to delete an agent
- **THEN** the agent stays in the list and the reason appears once

### Requirement: The agent token appears once in the interface

The interface SHALL show an agent's token only in the dialog that follows its creation or rotation. Closing that dialog SHALL remove the token from the screen, and the interface SHALL not store it in the browser. Install commands opened later SHALL use a placeholder in place of the token.

#### Scenario: The token dialog closes

- **WHEN** an admin closes the dialog that shows a token from a creation or a rotation
- **THEN** the token text is absent from the page and from `localStorage` and `sessionStorage`

#### Scenario: Install commands opened later

- **WHEN** an admin opens the install commands of an existing agent
- **THEN** the commands show a placeholder in place of the token

### Requirement: A failed verification reports its underlying diagnostic

When the verification agent reports a failed verification, it SHALL include the available underlying failure diagnostic separately from the short failure summary. A rejected restore SHALL include the database restore tool's error output. A failure before restoration, or during the subsequent check, SHALL include the underlying error available to the agent. The agent SHALL deliver this diagnostic with the result report, before removing the temporary environment; viewing it later SHALL require neither a running agent nor that environment.

An absent diagnostic SHALL remain absent. The system SHALL NOT fabricate tool output for a failure detected by the server or for a run whose agent did not deliver a diagnostic. Diagnostics SHALL NOT change verification verdicts, exit-code classification, retry decisions or the evaluation of ignorable restore errors.

#### Scenario: Restore fails with a specific extension error

- **WHEN** the restore tool reports an unavailable extension followed by dependent type or table errors, and the agent reports the failed verification
- **THEN** the saved details include the available tool errors separately from the short failure summary, subject to diagnostic sanitization and size limits
- **AND** the verification remains failed under the existing verdict rules

#### Scenario: The agent fails before restoration starts

- **WHEN** the agent cannot download the backup or prepare its temporary environment and has an underlying error
- **THEN** its failure report includes that diagnostic without inventing a restore exit code
- **AND** the existing retry policy still applies

#### Scenario: The check fails after a successful restore

- **WHEN** restoration succeeds but the agent's subsequent database check fails with an underlying error
- **THEN** the failure diagnostic describes the check failure rather than presenting successful restore output as its cause

#### Scenario: Diagnostics are viewed after cleanup

- **WHEN** an authorized user opens a failed verification whose agent reported a diagnostic and has since removed the temporary environment or stopped
- **THEN** the saved diagnostic remains available

#### Scenario: No diagnostic was delivered

- **WHEN** a failed verification predates diagnostic reporting or its agent disappeared before delivering a report
- **THEN** the existing short failure reason remains available and the detailed diagnostic is absent

#### Scenario: The restore fails without captured stderr

- **WHEN** the restore tool fails and the agent has only a generic restore failure summary with no captured stderr
- **THEN** the report preserves that summary and omits the detailed diagnostic
- **AND** report sanitization does not manufacture diagnostic output from the summary

#### Scenario: Sanitization removes all diagnostic output

- **WHEN** the agent's captured diagnostic becomes empty after sanitization
- **THEN** the diagnostic is omitted and remains absent through subsequent report processing

### Requirement: Verification diagnostics have a bounded and explicit representation

A saved diagnostic SHALL contain at most 65,536 bytes of valid UTF-8 output. Sanitized output within this limit SHALL be preserved in full. Longer sanitized output SHALL retain its beginning and end, with an omission marker between them and an explicit truncation indicator. The marker SHALL count toward the limit, and truncation SHALL NOT split a UTF-8 character. Sanitization SHALL happen before truncation, so slicing cannot expose part of a credential that would otherwise be masked.

The report receiver SHALL reject diagnostic output exceeding this byte limit with `400` and `code` `invalid_request`, without changing the verification. Detailed diagnostics SHALL be optional, and an omitted diagnostic SHALL be accepted. A supplied diagnostic SHALL have nonempty output and an explicit truncation indicator. A completed report SHALL NOT carry a failure diagnostic; such a report SHALL be rejected without changing the verification.

#### Scenario: Short output

- **WHEN** a failed verification produces sanitized output within the byte limit
- **THEN** its saved diagnostic contains all that output and indicates that it was not truncated

#### Scenario: Long multilingual output

- **WHEN** a failed verification produces sanitized output exceeding the byte limit, including multibyte characters
- **THEN** its saved diagnostic retains the beginning and end within the limit, remains valid UTF-8 and indicates the omitted middle
- **AND** truncation does not change the verification's verdict

#### Scenario: An oversized diagnostic is submitted

- **WHEN** an agent submits diagnostic output exceeding 65,536 UTF-8 bytes
- **THEN** the response is `400` with `code` `invalid_request` and no verification fields change

#### Scenario: A completed report includes a failure diagnostic

- **WHEN** an agent submits a completed verification report with a failure diagnostic
- **THEN** the response is `400` with `code` `invalid_request` and no verification fields change

### Requirement: Verification diagnostics protect credentials and recognizable row excerpts

Before transmitting diagnostics, the agent SHALL mask credentials it knows and credential patterns covered by the application's existing log redaction. Before persisting them, the server SHALL also apply the application's redaction. Both boundaries SHALL suppress recognized PostgreSQL `DETAIL`, `CONTEXT` and `Command was:` sections, including their multiline bodies, because those sections can contain row values or executable SQL bodies. Primary error records and their object identifiers before the first sensitive section SHALL remain available after this filtering. When the text supplies no trusted section-end boundary, the rest of the stream SHALL be omitted with that section; record-looking lines within it SHALL NOT restart output. The short failure summary SHALL receive the same applicable masking and section filtering, so it cannot bypass these protections.

User interfaces SHALL render diagnostic output as literal text and SHALL NOT interpret HTML, terminal control sequences or interpolated translation markup from it. Diagnostics SHALL NOT be appended to verification lists, notifications or audit events. These rules do not claim to remove arbitrary application values embedded in primary error messages; access remains restricted to users who can view the verification's database.

#### Scenario: Output contains credentials and a row excerpt

- **WHEN** a diagnostic includes a credential-bearing connection URL, a credential known to the agent and multiline PostgreSQL sections containing sample row values or SQL
- **THEN** the agent's transmitted diagnostic and summary contain neither those credentials nor those section bodies
- **AND** a diagnostic supplied directly to the server receives the same pattern masking and section filtering before persistence
- **AND** the primary failure remains readable

#### Scenario: A sensitive body contains record-looking lines

- **WHEN** a sensitive PostgreSQL section contains SQL or row values whose lines look like errors, restore records or sanitization markers
- **THEN** those lines and the remainder of the ambiguous body are omitted at both sanitization boundaries
- **AND** primary error records preceding the section remain readable

#### Scenario: Output contains markup

- **WHEN** saved output contains angle brackets, braces or terminal control sequences
- **THEN** viewing or copying it does not execute markup, expand translation expressions or execute terminal commands

### Requirement: Verification diagnostics follow the final attempt and existing ownership rules

The server SHALL store an accepted failed report's diagnostic atomically with its verification outcome. Only the agent currently owning a running verification SHALL be able to write its diagnostic. A refused report SHALL change neither the outcome nor the diagnostic. Requeueing SHALL clear the previous attempt's diagnostic, and completion, cancellation or a server-detected failure without a diagnostic SHALL leave no diagnostic from an earlier attempt. The system SHALL NOT keep an attempt history as part of this feature. Removing a verification SHALL remove its diagnostic with it.

#### Scenario: An infrastructure failure is retried

- **WHEN** an agent reports an infrastructure failure with a diagnostic and the server requeues the verification
- **THEN** the pending run has no diagnostic from the failed attempt
- **AND** a later terminal failure exposes only the diagnostic of its final attempt, if delivered

#### Scenario: A stale agent reports after cancellation or reassignment

- **WHEN** a verification is canceled or reassigned before the previous agent's report is accepted
- **THEN** that report is refused under the existing ownership rules and cannot overwrite the verification's status or diagnostic

#### Scenario: A failed report is committed

- **WHEN** the server accepts a final failed report with a diagnostic
- **THEN** the failed outcome and diagnostic become visible together, or neither is written if the transaction fails

### Requirement: Verification diagnostic access matches detail access

Only a user authenticated under `api-http-server` and authorized to view the verification's database SHALL be able to retrieve its diagnostic, through the existing verification detail operation. Verification list responses SHALL omit diagnostics. A user outside the workspace SHALL receive the existing `404` response without diagnostic content; an unauthenticated request SHALL receive `401`.

#### Scenario: An authorized member opens details

- **WHEN** a member who can view the database requests a failed verification's details
- **THEN** the response includes the saved diagnostic when present
- **AND** listing the same verification does not include that diagnostic

#### Scenario: A user cannot view the workspace

- **WHEN** a signed-in user outside the workspace requests verification details
- **THEN** the response is `404` and reveals no diagnostic output

### Requirement: The verification sidebar separates the summary from expandable error details

For a failed verification, the sidebar SHALL keep its short failure summary visible and, when diagnostic output was recorded, provide an initially collapsed "Error details" section immediately below it. Expanding the section SHALL display the saved diagnostic in readable monospace text with preserved line breaks and a copy action. Copying SHALL copy the displayed sanitized output, including an omission marker when present, and report clipboard success or failure accurately. The section SHALL distinguish truncated output from complete output. When no diagnostic was recorded, the sidebar SHALL omit the entire error-details section and its copy action.

The section SHALL support keyboard expansion and collapse, narrow screens, both themes and live language switching. Labels and feedback SHALL follow the selected interface language; diagnostic output SHALL keep its literal content. Opening another verification SHALL reset the section to collapsed and SHALL NOT show output from the previously selected verification. Verifications that are not failed SHALL NOT show this failure-diagnostic section.

#### Scenario: A user investigates a failed verification

- **WHEN** a user opens a failed verification with recorded diagnostic output
- **THEN** the short failure summary is visible and the error-details section is collapsed
- **AND** expanding the section reveals the diagnostic and allows copying it

#### Scenario: Output was truncated

- **WHEN** the user expands the details of a failed verification
- **THEN** truncated output has a visible truncation notice

#### Scenario: No diagnostic was recorded

- **WHEN** a user opens a failed verification without recorded diagnostic output
- **THEN** the short failure summary remains visible and no error-details section or copy action is shown

#### Scenario: Language changes while details are open

- **WHEN** a user changes the interface language with error details expanded
- **THEN** labels and active feedback update without changing the diagnostic or collapsing the section

#### Scenario: The selected verification changes

- **WHEN** a user opens a different verification while an earlier detail request or copy action is pending
- **THEN** the new verification starts collapsed, and late work from the previous verification cannot replace its diagnostic or show stale copy feedback

### Requirement: A verification restores into the PostgreSQL minor its agent release names

Each release of the verification agent SHALL name one exact PostgreSQL minor release for every PostgreSQL major version it verifies. For a PostgreSQL backup, the agent SHALL request the restore image by the tag of the minor its own release names for the backup's major version, from the Databasus verification image repository, from an image repository the agent's owner configured, or from the official PostgreSQL repository it falls back to. An image the agent obtained earlier under the major version alone or under another minor SHALL NOT be used instead. When a newer agent release names a newer minor, the agent SHALL obtain the image of that minor on its next verification without anyone removing the old image from its host.

When the image of the named minor cannot be obtained from the Databasus or the configured repository, the agent SHALL fall back to the official PostgreSQL image of the same minor. When the configured repository is the official PostgreSQL repository itself, there is no fallback and the job fails as a setup failure. A physical backup verification SHALL NOT fall back to the official image, because it needs `zstd`, which that image lacks. When its verification image is unavailable, the official PostgreSQL repository is configured, or the obtained image lacks `zstd`, the attempt SHALL fail as a setup failure that names the image and the reason.

The published Databasus verification image for a minor SHALL contain a server of exactly that minor. The content of an image in a repository the agent's owner configured is that owner's responsibility; the agent only requests the tag of the named minor from it.

This requirement does not apply to TimescaleDB backups, which keep using the image of their extension version.

#### Scenario: A backup is restored into the named minor

- **WHEN** an agent whose release names PostgreSQL 18.7 for major version 18 verifies a PostgreSQL 18 backup with the default image repository
- **THEN** the restore runs on a PostgreSQL 18.7 server

#### Scenario: An older image on the host is not reused

- **WHEN** the agent's host holds `databasus/verification-postgres:18` or `databasus/verification-postgres:18.6`, both with a PostgreSQL 18.6 server, and the agent's release names 18.7
- **THEN** the agent obtains `databasus/verification-postgres:18.7` and restores into it

#### Scenario: An agent upgrade moves verification to a newer minor

- **WHEN** an agent that verified PostgreSQL 18 backups on 18.6 upgrades to a release that names 18.7
- **THEN** its next PostgreSQL 18 verification restores into 18.7 without any manual action on the host

#### Scenario: The Databasus image is unavailable

- **WHEN** `databasus/verification-postgres:18.7` cannot be obtained, the agent's release names 18.7, and a logical backup is verified
- **THEN** the agent restores into the official `postgres:18.7` image, not into an image of the major version alone

#### Scenario: A configured repository is asked for the named minor

- **WHEN** the agent's owner configured another image repository and it publishes the tag `18.7`
- **THEN** the agent requests and uses the `18.7` image from that repository

#### Scenario: A configured repository has no tag for the named minor

- **WHEN** the agent's owner configured an image repository that publishes only the tag `18` and no tag `18.7`, and a logical backup is verified
- **THEN** the agent falls back to the official `postgres:18.7` image and restores into it

#### Scenario: The official repository is configured and its minor is unavailable

- **WHEN** the agent's owner configured the official PostgreSQL repository and `postgres:18.7` cannot be obtained
- **THEN** the job fails as a setup failure without trying another image

#### Scenario: A verification image with another server minor is not published

- **WHEN** a release builds the Databasus verification image for a minor and the server installed in it is a different minor
- **THEN** the build fails and no image is published under that minor

#### Scenario: The verification image of a physical backup is unavailable

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, `databasus/verification-postgres:17.12` cannot be obtained, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the agent does not use the official `postgres:17.12` image
- **AND** the attempt fails as a setup failure that names the unavailable image

#### Scenario: The official repository is configured for a physical verification

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, the agent's owner configured the official PostgreSQL repository, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the agent does not obtain `postgres:17.12`
- **AND** the attempt fails as a setup failure that names the image and the reason

#### Scenario: A verification image without `zstd`

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, the agent's owner configured a repository whose `17.12` image does not contain `zstd`, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the attempt fails as a setup failure that names the image and the missing `zstd`

### Requirement: A release covers every eligible TimescaleDB HA version pair

Each agent release SHALL document its inventory cutoff and include every supported PostgreSQL major and exact TimescaleDB version pair with an eligible official HA image at that cutoff. For each pair it SHALL pin the highest eligible PostgreSQL minor by digest. Eligible images are stable, exact, single-major full releases with Toolkit, PostGIS and both Linux amd64 and arm64 manifests that meet the project's image publication age policy at the cutoff.

#### Scenario: Several majors and patches have eligible images

- **WHEN** eligible images exist for PostgreSQL 16 and 17 and several TimescaleDB patches, with two eligible PostgreSQL minors for one pair
- **THEN** the release includes every eligible pair, selecting the higher eligible minor for the pair with two choices

#### Scenario: Ineligible tags do not establish coverage

- **WHEN** a pair has only floating aliases, OSS-only, builder, multi-major, staging or prerelease images, or no release with both architectures, both extensions and the required publication age
- **THEN** that pair has no HA entry and the release documents the exclusion

### Requirement: TimescaleDB verification prefers an exact HA image

For a logical TimescaleDB backup on a supported PostgreSQL major, the agent SHALL use the official TimescaleDB HA image its release lists for the backup's PostgreSQL major and exact TimescaleDB version. If the release lists no match, it SHALL use the standard TimescaleDB image for that exact pair. The choice SHALL apply to manual, scheduled and after-backup runs, regardless of the source image, other installed extensions or configured PostgreSQL image repository.

#### Scenario: An existing backup after a database upgrade

- **WHEN** a member verifies a PostgreSQL 16 backup made before the agent update, the database now runs PostgreSQL 17 and the agent release lists an HA image for the backup's PostgreSQL 16 and TimescaleDB version
- **THEN** the agent uses that PostgreSQL 16 HA image even if a standard image for the same pair is already cached

#### Scenario: A scheduled verification of an ordinary TimescaleDB database

- **WHEN** the database uses neither Toolkit nor PostGIS, the agent has a custom PostgreSQL image repository and its release lists a matching HA image
- **THEN** the scheduled verification uses that HA image and restores the hypertable and its rows

#### Scenario: An unsupported PostgreSQL major

- **WHEN** the backup's PostgreSQL major is outside the agent release's supported majors
- **THEN** the attempt fails during setup before requesting any image or creating a container, with the existing unsupported-major reporting and retry policy

#### Scenario: No exact HA match on a supported major

- **WHEN** the release has HA images only for a different TimescaleDB patch or a different PostgreSQL major
- **THEN** the agent requests only the standard TimescaleDB image for the backup's exact pair

#### Scenario: The selected image cannot be obtained

- **WHEN** the selected HA or standard TimescaleDB image is absent locally and the agent cannot download it
- **THEN** the attempt fails during agent setup before the restore and remains subject to the existing retry policy
- **AND** the agent neither tries another image nor rejects the backup

#### Scenario: The selected HA image is cached

- **WHEN** an agent restarts with a local copy of the exact selected HA image and the registry is unreachable
- **THEN** the agent keeps and uses that image without refreshing it

### Requirement: An incompatible HA environment fails during setup

Before restoring into an HA image the agent SHALL check the running PostgreSQL major, installed TimescaleDB version, availability of PostGIS and Toolkit, and whether it can measure the cluster's disk usage. If a check fails, the agent SHALL report an agent setup failure and remove the temporary container without attempting a restore.

#### Scenario: An unexpected TimescaleDB patch

- **WHEN** the server starts with a different TimescaleDB patch than the backup requires
- **THEN** the agent reports a setup failure without rejecting the backup and removes the container

#### Scenario: The HA environment lacks a required extension or a measurable data directory

- **WHEN** the image lacks PostGIS or Toolkit, or the cluster lies outside the measured directories
- **THEN** setup fails before restoration and the agent removes the container

### Requirement: TimescaleDB HA verification restores objects that need PostGIS and Toolkit

A matching HA image SHALL allow a compatible backup to restore PostGIS geography columns, spatial indexes and objects that require TimescaleDB Toolkit. Verification SHALL still fail if a dependency prevents an object or its data from restoring.

#### Scenario: GPS data on PostgreSQL 16

- **WHEN** an after-backup verification restores a PostgreSQL 16 TimescaleDB backup with a populated hypertable containing PostGIS geography points, a spatial index and a view using Toolkit into a matching HA image
- **THEN** the table, its rows, index and view restore successfully and the verification reports the restored rows

#### Scenario: An unresolved dependency

- **WHEN** a restore reports an unavailable extension and also fails to create a table because a type is missing
- **THEN** verification fails with the restore exit code

### Requirement: TimescaleDB HA verification enforces the restore disk budget

The agent SHALL count the HA database cluster and the staged backup against the assigned disk budget. It SHALL stop the restore at the same limit and report the same disk budget failure as for other logical backups.

#### Scenario: The restored cluster crosses the limit

- **WHEN** the initial cluster and staged backup together fit the budget and the cluster grows during the restore until their combined size reaches the limit
- **THEN** the agent stops the restore and reports the disk budget and one restore job

### Requirement: TimescaleDB HA verification preserves container isolation

The agent SHALL apply the isolation requirements of `verification-container-resources` to the HA image throughout startup, restore and inspection.

#### Scenario: A backup executes database code

- **WHEN** the agent restores into an HA image
- **THEN** the container and its commands run as the unprivileged database user with no capabilities, no host directory mounts, no published ports and only loopback networking

### Requirement: The agent removes only its own superseded verification images

At startup, the verification agent SHALL remove every local image tag of its verification image repository that is not a version its release names: the Databasus verification repository, or the repository its owner configured. It SHALL NOT remove any image when the configured repository is the official PostgreSQL repository, the standard TimescaleDB repository or the TimescaleDB HA repository, including equivalent names for each, and SHALL NOT remove images of any other repository, including official PostgreSQL images it fell back to and TimescaleDB images. It SHALL NOT force a removal: an image that a container uses SHALL stay, and an image that carries another tag SHALL keep that tag. A removal that fails, or a cleanup that cannot run, SHALL be logged as a warning and SHALL NOT stop the agent or fail a verification.

#### Scenario: Superseded images are removed after an upgrade

- **WHEN** an agent whose release names 18.7 starts on a host that holds `databasus/verification-postgres:18`, `databasus/verification-postgres:18.6` and `databasus/verification-postgres:18.7`
- **THEN** the agent removes the `18` and `18.6` tags and keeps `18.7`

#### Scenario: Images of other repositories are kept

- **WHEN** the agent starts on a host that holds `postgres:18.6`, `timescale/timescaledb:2.17.0-pg17` and an image of an unrelated repository
- **THEN** the agent removes none of them

#### Scenario: The official repository is configured

- **WHEN** the agent's owner configured the official PostgreSQL repository and the host holds `postgres:18.6`
- **THEN** the agent removes no image

#### Scenario: A TimescaleDB repository is configured

- **WHEN** the configured repository is `timescale/timescaledb`, `timescale/timescaledb-ha` or an equivalent name such as `docker.io/timescale/timescaledb` or `docker.io/timescale/timescaledb-ha`
- **THEN** startup removes no images, including cached extension tags that differ from the agent's pinned PostgreSQL versions

#### Scenario: An image in use stays

- **WHEN** a superseded verification image is used by a container at agent startup
- **THEN** the image stays, the agent logs a warning and starts normally

#### Scenario: A shared image keeps its other tag

- **WHEN** a superseded verification tag points to an image that also carries another tag
- **THEN** only the superseded tag is removed

#### Scenario: A configured repository is cleaned by the same rule

- **WHEN** the agent's owner configured `example/pg`, the agent's release names 18.7, and the host holds `example/pg:18`, `example/pg:18.7` and `databasus/verification-postgres:18`
- **THEN** the agent removes only `example/pg:18`

#### Scenario: The images cannot be listed

- **WHEN** the agent cannot list the images of its verification image repository at startup
- **THEN** it logs a warning, removes nothing and starts normally

### Requirement: Logical and physical verifications share the agent's disk capacity

For a known estimate E, the server SHALL assign a disk budget of `min(free, max(E, share))` only if E fits and free is positive. Capacity is the claim's disk in GB times 1024. Free is capacity minus active reservations. Share is capacity divided by the claim's maximum concurrent verifications (at least one), rounded down. All four sizes use whole MB of 1048576 bytes. Parallel jobs within one restore SHALL NOT divide the share.

#### Scenario: An estimate can exceed one share

- **WHEN** an idle 24 GB agent with two concurrent verifications claims a verification estimated at 15000 MB
- **THEN** the assignment allows 15000 MB, leaving 9576 MB for other work

#### Scenario: The share rounds down

- **WHEN** an idle 10 GB agent with three concurrent verifications claims a verification estimated at 2000 MB
- **THEN** the assignment allows 3413 MB

#### Scenario: Zero reported concurrency

- **WHEN** an idle 10 GB agent reports zero concurrent verifications and claims a logical verification estimated at 2000 MB
- **THEN** the assignment allows 10240 MB and one parallel job

#### Scenario: No disk remains

- **WHEN** an agent claims work with capacity equal to or below its running reservations and only restorable backups pending
- **THEN** the server returns an empty `204` and leaves the pending attempts and running limits unchanged

### Requirement: A verification restores with the most parallel jobs that fit the agent's free disk

When the server assigns an agent a verification of a logical backup, the assignment SHALL carry a number of parallel restore jobs and a disk budget. The disk budget is the disk the verification may use on its agent. The restore peak for N jobs is the most disk the restore is expected to occupy at once. It SHALL be the size of the backup file, plus the estimated database size, plus a fixed reserve of 1536 MB for the write-ahead log and the empty database cluster, plus the sizes of the N largest indexes the backup recorded, rounded up to a whole megabyte. When the backup recorded fewer than N indexes, the restore peak SHALL count all of them. The spec `physical-backup-verification` defines the physical restore estimate.

The per-job CPU budget of an agent SHALL be its CPU capacity divided by its number of concurrent jobs, rounded down, and SHALL be at least 1, also when the agent reports zero CPUs or zero concurrent jobs. The agent's free disk SHALL be its disk capacity in gigabytes multiplied by 1024, in megabytes, minus the disk budgets of the verifications it runs.

The number of jobs SHALL be the largest N from 1 up to the per-job CPU budget, and at most 8, whose restore peak is no more than the agent's free disk. A backup made with TimescaleDB SHALL get 1 job. The server SHALL use the restore peak for the chosen number of jobs as the estimate in the shared disk budget rule.

When the restore peak for 1 job is more than the agent's free disk, the server SHALL NOT assign that verification to that agent. The verification SHALL stay pending with its attempt count unchanged, and the server SHALL consider the next pending verification for the same claim.

The agent SHALL restore with exactly the number of jobs the assignment names, and SHALL stop the restore when it reaches the assignment's disk budget.

#### Scenario: All of the per-job CPU budget fits

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and whose largest indexes are 3000, 2000, 1000, 500 and 100 MB
- **THEN** the assignment names 4 parallel jobs and a disk budget of 102400 MB for a restore peak of 38036 MB

#### Scenario: The free disk fits fewer jobs than the CPU allows

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 36 GB of disk, which is 36864 MB, claims a verification of the same backup
- **THEN** the assignment names 2 parallel jobs and a disk budget of 36864 MB for a restore peak of 36536 MB

#### Scenario: Not even one job fits

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 33 GB of disk, which is 33792 MB, claims work while the only pending verification is of the same backup
- **THEN** the response is an empty `204`
- **AND** the verification stays pending with no assigned agent and the same attempt count

#### Scenario: The per-job CPU budget comes from the agent's concurrency

- **WHEN** an agent with 8 CPUs, 2 concurrent jobs and 100 GB of disk claims a verification of the same backup
- **THEN** the assignment names 4 parallel jobs and a disk budget of 51200 MB

#### Scenario: Fewer CPUs than concurrent jobs

- **WHEN** an agent with 1 CPU, 2 concurrent jobs and 100 GB of disk claims a verification of the same backup
- **THEN** the assignment names 1 parallel job and a disk budget of 51200 MB for a restore peak of 34536 MB

#### Scenario: More CPU than the largest number of jobs

- **WHEN** an agent with 16 CPUs, 1 concurrent job and 100 GB of disk claims a verification of the same backup
- **THEN** the assignment names 8 parallel jobs and a disk budget of 102400 MB for a restore peak of 38136 MB, counting all five recorded indexes

#### Scenario: A TimescaleDB backup

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a TimescaleDB backup with the same sizes
- **THEN** the assignment names 1 parallel job and a disk budget of 102400 MB for a restore peak of 34536 MB

#### Scenario: The agent restores with the assigned jobs

- **WHEN** an agent whose per-job CPU budget is 8 receives an assignment that names 2 parallel jobs
- **THEN** the restore tool runs with 2 parallel jobs

### Requirement: A backup without recorded index sizes or database size is verified with one job

A verification of a logical backup that recorded no index sizes, or whose estimated database size is unknown, SHALL get 1 parallel job. A backup records no index sizes when it was made before index sizes were recorded or when they could not be read. Its restore estimate SHALL be the size of the backup file, plus the estimated database size, plus a gap of half the estimated database size that is at least 1536 MB and at most 5120 MB, rounded up to a whole megabyte. When the estimated database size is unknown, it SHALL count as 0 and the gap SHALL be 5120 MB. Such a verification SHALL be assigned only when that estimate fits the agent's free disk. Its limit SHALL follow the shared disk budget rule.

A backup that recorded that it has no indexes SHALL count as a backup with recorded index sizes, all of them zero.

#### Scenario: A backup made before index sizes were recorded

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and which recorded no index sizes
- **THEN** the assignment names 1 parallel job and a disk budget of 102400 MB for an estimate of 35120 MB

#### Scenario: A backup whose database size is unknown

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose estimated database size is unknown and whose largest indexes are 3000 and 2000 MB
- **THEN** the assignment names 1 parallel job and a disk budget of 102400 MB for an estimate of 15120 MB

#### Scenario: A backup with no indexes

- **WHEN** an agent with 4 CPUs, 1 concurrent job and 100 GB of disk claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and which recorded that it has no indexes
- **THEN** the assignment names 4 parallel jobs and a disk budget of 102400 MB for an estimate of 31536 MB

### Requirement: A running verification keeps its disk budget reserved

The exact disk budget sent to the agent for either method SHALL count against its agent's free disk from the moment it is assigned until it is no longer running on that agent. A verification that completes, fails, is cancelled or is returned to pending SHALL stop counting. A verification that was running when the server was upgraded to this behavior SHALL count with the disk budget it was assigned. The disk budgets of the verifications an agent runs SHALL never add up to more than the disk capacity it reported in the claim that received the latest of them. This limit SHALL hold even when claims for the same agent overlap.

#### Scenario: A second verification gets the disk that remains

- **WHEN** an agent with 8 CPUs, 2 concurrent jobs and 100 GB of disk runs a verification with a disk budget of 65000 MB, and claims a verification of a backup whose file is 10000 MB, whose database is 20000 MB and whose largest indexes are 3000, 2000, 1000, 500 and 100 MB
- **THEN** the assignment names 2 parallel jobs and a disk budget of 37400 MB for a restore peak of 36536 MB

#### Scenario: A second verification waits for the disk

- **WHEN** the same agent runs a verification with a disk budget of 70000 MB and claims a verification of the same backup
- **THEN** the response is an empty `204`, and the verification stays pending
- **AND** after the running verification completes, the next claim of the agent receives the pending verification with 4 parallel jobs

#### Scenario: A cancelled verification releases its disk budget

- **WHEN** the same agent runs a verification with a disk budget of 70000 MB, a pending verification of the same backup waits, and a member cancels the running verification
- **THEN** the next claim of the agent receives the pending verification with 4 parallel jobs and a disk budget of 51200 MB

#### Scenario: A logical restore can exceed its estimate

- **WHEN** a logical restore estimated at 5937 MB on an idle 24 GB agent with one concurrent verification uses 6212 MB
- **THEN** the agent lets it continue and stops it if its usage reaches the assigned 24576 MB

#### Scenario: Both methods consume the same capacity

- **WHEN** a 24 GB agent with two concurrent verifications has a physical verification assigned 12288 MB for an estimate of 5937 MB and claims a logical verification whose smallest estimate is 13000 MB
- **THEN** the logical verification stays pending without consuming an attempt
- **AND** after the physical verification returns to pending, its reservation no longer counts against the agent

#### Scenario: Overlapping claims cannot spend the same free disk twice

- **GIVEN** two eligible verifications are pending on different databases and each has a disk estimate of 15000 MB
- **WHEN** an idle 24 GB agent configured for two concurrent verifications makes two overlapping claims for that work
- **THEN** exactly one claim receives an assignment with a budget of 15000 MB and the other receives an empty `204`
- **AND** the unassigned verification remains pending with its attempt count unchanged

### Requirement: A verification that ran out of its disk budget says what to change

When a restore of a logical backup reaches its disk budget, the agent SHALL report the failure with a message that names the disk budget in megabytes and the number of parallel jobs, and says that raising `--max-disk-gb` or lowering `--max-cpu` of the agent gives the restore more room. The message of a physical verification, which has no parallel jobs, is defined by the spec `physical-backup-verification`.

#### Scenario: The restore reaches its disk budget

- **WHEN** a restore of a logical backup with 2 parallel jobs and a disk budget of 36536 MB writes more than 36536 MB
- **THEN** the agent reports the failure with a message that contains `36536 MB`, `2 parallel jobs`, `--max-disk-gb` and `--max-cpu`

### Requirement: PostgreSQL 19 backups are verified

The verification agent SHALL verify backups of PostgreSQL 19 like those of every other accepted PostgreSQL major, and its release SHALL name a PostgreSQL 19 minor. An extension that the PostgreSQL 19 verification image lacks SHALL count as an ignorable error of the verification, as for every other major.

#### Scenario: Verify a PostgreSQL 19 backup

- **WHEN** an agent whose release names PostgreSQL 19.0 verifies a completed backup of a PostgreSQL 19 database with the default image repository
- **THEN** the restore runs on a PostgreSQL 19.0 server and the verification completes

#### Scenario: A curated extension without a PostgreSQL 19 build

- **WHEN** a PostgreSQL 19 backup creates an extension the verification image carries for older majors but that has no PostgreSQL 19 build, such as `rum`, and nothing in the backup depends on it
- **THEN** the verification treats the missing extension as an ignorable error and completes

#### Scenario: VectorChord is available on PostgreSQL 19

- **WHEN** a PostgreSQL 19 backup creates the `vchord` extension
- **THEN** the restore creates it in the verification image, and the extension is not reported as missing

### Requirement: Verification images restore VectorChord backups

The Databasus verification images for PostgreSQL 14 to 19 SHALL carry the `vchord` extension, so a logical backup that creates it and builds vector indexes on it restores completely. The image of each major SHALL restore backups made with its own VectorChord version or an older one. PostgreSQL 12 and 13 images carry no `vchord`.

#### Scenario: Verify a PostgreSQL 19 backup with VectorChord indexes

- **WHEN** a PostgreSQL 19 database uses VectorChord 1.5.0 with a table indexed by a VectorChord index, and an agent verifies its completed backup in the Databasus verification image for 19
- **THEN** the restore creates the extension, the table and its index without errors
- **AND** the verification completes and reports the table with all its rows

#### Scenario: A backup made with an older VectorChord version

- **WHEN** a PostgreSQL 18 database uses VectorChord 1.1.1 with a table indexed by a VectorChord index, and its backup is verified in the Databasus verification image for 18
- **THEN** the restore creates the extension in the image's VectorChord version and restores the table and its index without errors
- **AND** the verification completes

#### Scenario: A backup that uses an index feature of a newer VectorChord version

- **WHEN** a PostgreSQL 18 database uses VectorChord 1.5.0 with a VectorChord index that also filters by an integer column, which VectorChord 1.1.1 does not support, and its backup is verified in the Databasus verification image for 18
- **THEN** the restore creates the index without errors and the verification completes

### Requirement: The agent performs a verification image refresh on the first use of a tag after a start

A verification image refresh is the agent's single download of a verification image tag from its verification image repository on the first use of that tag after the agent starts, even when a local copy exists. The agent SHALL perform it for the Databasus repository or a repository its owner configured. It SHALL NOT perform it when the official PostgreSQL repository is configured, nor for official images it fell back to or TimescaleDB images. Later uses in the same run SHALL use the local copy.

#### Scenario: A republished image reaches an agent that holds the old copy

- **WHEN** the agent's host holds `databasus/verification-postgres:19.0` without `vchord`, the repository now publishes `19.0` with `vchord`, and the agent starts and verifies a PostgreSQL 19 backup that uses VectorChord
- **THEN** the agent performs a verification image refresh of `databasus/verification-postgres:19.0` before the restore and restores into the published image
- **AND** the verification completes

#### Scenario: An upgrade starts a new run

- **WHEN** an agent upgrades itself to a newer release and then verifies a PostgreSQL 18 backup
- **THEN** it performs a verification image refresh of the tag of the PostgreSQL 18 minor its new release names before that restore, as on any start

#### Scenario: Later verifications in the same run use the local copy

- **WHEN** the agent has already performed a verification image refresh of `databasus/verification-postgres:18.7` since it started and verifies another PostgreSQL 18 backup
- **THEN** the agent restores into its local copy without downloading the tag again

#### Scenario: The replaced image is removed

- **WHEN** a verification image refresh moves the tag to a different image and no container uses the previous image and no other tag points to it
- **THEN** the agent removes the previous image from the host

#### Scenario: The replaced image is still in use

- **WHEN** a verification image refresh moves the tag to a different image and a container still uses the previous image or another tag points to it
- **THEN** the previous image stays, the agent logs a warning, and the verification proceeds

#### Scenario: The refresh fails while a local copy exists

- **WHEN** the agent starts, its host holds `databasus/verification-postgres:18.7`, the repository cannot be reached, and the agent verifies a PostgreSQL 18 backup
- **THEN** the agent restores into the local copy, logs a warning that names the image and the reason, and the verification proceeds
- **AND** later verifications in the same run use the local copy without trying the download again

#### Scenario: The refresh fails without a local copy

- **WHEN** the agent's host holds no `databasus/verification-postgres:18.7`, the repository cannot be reached, and the agent verifies a logical PostgreSQL 18 backup
- **THEN** the agent falls back to the official `postgres:18.7` image as before
- **AND** a later verification in the same run tries to obtain `databasus/verification-postgres:18.7` again, because no local copy exists, and falls back the same way if it still fails

#### Scenario: Images of other repositories are not refreshed

- **WHEN** the agent restores into an official PostgreSQL image it fell back to, into an image while the official PostgreSQL repository is configured, or into a TimescaleDB image, and its host already holds that image
- **THEN** the agent uses the local image without downloading it again

#### Scenario: A physical verification image without `zstd` after the refresh

- **WHEN** the agent's release names 17.12 for PostgreSQL 17, the image `17.12` it refreshed on first use still has no `zstd`, and the agent runs a verification of a PostgreSQL 17 physical backup
- **THEN** the attempt fails as a setup failure that names the image and the missing `zstd`, without downloading the tag a second time

### Requirement: An agent explains a PostgreSQL major its release cannot verify

When an agent's release names no minor for a backup's PostgreSQL major, the agent SHALL fail that attempt as an agent-side setup failure without starting a restore, so the attempt policy can hand the verification to another agent. When the attempts run out, the verification's short failure summary SHALL name the backup's major and the majors this agent release verifies, and say that a newer agent release may add that major.

#### Scenario: A backup of a major the agent release does not name

- **WHEN** an agent whose release names minors for PostgreSQL 12 to 19 is assigned a verification of a PostgreSQL 20 backup
- **THEN** the attempt fails as an agent-side setup failure without a restore container being started
- **AND** when the verification's attempts run out, its short failure summary says that this agent release cannot verify PostgreSQL 20 backups, lists 12 to 19 as the verified versions, and says that a newer agent release may add PostgreSQL 20

#### Scenario: A major the agent release covers

- **WHEN** the same agent is assigned a verification of a PostgreSQL 19 backup
- **THEN** the agent restores it into the PostgreSQL minor its release names for 19

### Requirement: A logical backup is verified on the major it was taken from

A verification of a logical PostgreSQL backup SHALL restore it on the PostgreSQL major the backup was taken from, not on the major currently recorded for its database. A TimescaleDB backup SHALL use the image of its extension version for that major. This SHALL hold for scheduled, after-backup and manual verifications. Every completed logical backup has the version it was taken from, as the `database-version-support` spec states, so a verification always has a major to restore on.

#### Scenario: An earlier backup after an upgrade

- **WHEN** a backup was taken while the database ran PostgreSQL 18, the database now runs PostgreSQL 19, and a member starts a manual verification of that backup
- **THEN** the agent restores the backup on the PostgreSQL 18 minor its release names

#### Scenario: A newer backup after a downgrade

- **WHEN** a backup was taken while the database ran PostgreSQL 19, the database was then downgraded to 18, and the backup is verified
- **THEN** the claimed assignment names major 19, and the agent restores the backup on the PostgreSQL 19 minor its release names

#### Scenario: A TimescaleDB backup after an upgrade

- **WHEN** a TimescaleDB backup was taken while the database ran PostgreSQL 16 with a TimescaleDB version that has no build for PostgreSQL 17, the database now runs PostgreSQL 17, and the backup is verified
- **THEN** the agent requests the image of the backup's TimescaleDB version for PostgreSQL 16

### Requirement: Logical verification excludes PostgreSQL row-level security

When a successful listing of a PostgreSQL logical backup includes a row-level security (RLS) policy or a separate instruction to enable row security, manual and automatic verification SHALL omit both kinds of entries and all object comments from the disposable restore. Verification SHALL check the remaining schema and data under the existing failure rules, regardless of the backup's age.

#### Scenario: An existing backup names a missing role in a policy

- **WHEN** a member verifies an otherwise restorable backup whose commented policy names a role absent from the verification database
- **THEN** verification completes without creating that role for the policy
- **AND** the disposable database contains all backed-up rows, including rows the policy would hide from that role

#### Scenario: Statistics are available for a small table

- **WHEN** verification restores a single two-row table with an RLS policy and collects its table statistics successfully
- **THEN** the report shows an estimated row count of two for that table

#### Scenario: The policy applies to everyone

- **WHEN** automatic verification restores an otherwise valid backup containing a policy for all users and a second table with row security enabled but no policy
- **THEN** both tables and their data restore without their policies or row security activation
- **AND** the verification completes

#### Scenario: An unrelated object has a name containing POLICY

- **WHEN** a backup contains an RLS policy and a table named "audit POLICY history" with data and a table comment
- **THEN** the verification restore retains that table and its rows but skips its comment and all other object comments

#### Scenario: Only row security activation is present

- **WHEN** a logical backup contains a commented table with row security enabled and no policies anywhere in the archive
- **THEN** verification restores the table and its data without enabling row security or restoring the comment

#### Scenario: An archive has no RLS entries

- **WHEN** a logical backup contains a commented table named "audit POLICY history" and no RLS policies or row security activation
- **THEN** verification restores the table, its rows and its comment

#### Scenario: A missing role also prevents data from loading

- **WHEN** a backup contains an RLS policy and a stored role reference that cannot load because its role is absent
- **THEN** verification fails with the restore tool's exit code and the available sanitized diagnostic

### Requirement: Archive preparation preserves the normal restore verdict

If the archive listing returns an error exit code, the agent SHALL discard any partial listing and use the normal unfiltered restore verdict. If the agent cannot run the listing or write the selection, it SHALL report a setup failure without a restore exit code.

#### Scenario: The initial listing exits unsuccessfully

- **WHEN** the archive listing exits with an error after returning partial output
- **THEN** the agent runs the ordinary unfiltered restore and judges the backup by that restore's result
- **AND** a failure to create a policy for a missing role still fails that restore

#### Scenario: The agent cannot prepare the selection

- **WHEN** the listing succeeds but the agent cannot write the selected entries
- **THEN** the agent reports a setup failure without starting the restore or supplying a restore exit code

### Requirement: RLS and comment exclusions stay inside the disposable verification database

Logical verification SHALL leave the stored backup intact. The exclusions SHALL NOT apply to a restore into a user's database or change the source database's row security or comments.

#### Scenario: A member restores the same backup after verification

- **WHEN** a member restores the verified backup into a compatible database where the required roles exist
- **THEN** the backup still restores the original policies, row security activation and comments on policies and tables
- **AND** the source retains its original policies, comments and row security settings

### Requirement: Required PostgreSQL reads retry connection timeouts after restore

For each required read after physical or logical restore the agent SHALL allow 30 seconds per connection attempt and at most three attempts including the first. Only a confirmed timeout establishing the connection SHALL trigger another attempt, after two seconds. The agent SHALL retain the restored data, prior results and the full query time limit. Cancellation or an earlier job deadline SHALL stop the wait or attempt and prevent further attempts.

#### Scenario: A connection succeeds on the third attempt

- **WHEN** the first two connections for a required read time out and the third succeeds
- **THEN** the agent waits two seconds after each timeout and runs the read once with its full query time limit
- **AND** verification continues in the same job without another download or restore

#### Scenario: Another failure follows a timeout

- **WHEN** the first connection times out and the second fails authentication
- **THEN** the agent handles the authentication error without a third attempt

#### Scenario: A failure gives no evidence of a connection timeout

- **WHEN** the database is missing, denies access, refuses the connection, reports a statement timeout or returns an ambiguous error
- **THEN** the agent does not repeat the read

#### Scenario: The job stops during a connection or a wait

- **WHEN** the agent receives cancellation or reaches the job deadline during an attempt or between attempts
- **THEN** the agent stops waiting immediately and starts no further attempt

### Requirement: Logical verification retries only the required database size read

Logical verification SHALL apply the required read policy to the restored database size check. After a final failure it SHALL use the existing health probe to classify the failure when the job is active and within its disk budget. The policy SHALL exclude startup checks, restore operations, optional statistics and the health probe.

#### Scenario: The size check recovers

- **WHEN** the first size check connection times out and the next succeeds
- **THEN** the agent uses the returned size and proceeds to optional statistics without a failure probe

#### Scenario: Three timeouts exhaust the size check

- **WHEN** all three connections for the size check time out while the job remains active and within budget
- **THEN** the agent probes the database once without another size check
- **AND** a responsive database leads to backup rejection and an unresponsive database leads to an agent failure subject to the server's retry limit

#### Scenario: An optional connection times out

- **WHEN** the schema count connection times out after a successful size check
- **THEN** the agent skips that statistic without retrying it and continues verification

### Requirement: Connection retry logs protect verification credentials

For each logical or physical retry the agent SHALL log the job ID, job name, verification ID, database, attempt number, connection timeout reason and elapsed time of the failed attempt. Retry records SHALL exclude credentials, SQL and raw command output.

#### Scenario: A retry leaves a safe diagnostic

- **WHEN** a required connection times out once and the second attempt succeeds
- **THEN** one retry record identifies the database, attempt 2, the connection timeout and the duration of attempt 1
- **AND** its job ID, job name and verification ID match the job that issued the read
- **AND** the record contains no password, statement or raw error output

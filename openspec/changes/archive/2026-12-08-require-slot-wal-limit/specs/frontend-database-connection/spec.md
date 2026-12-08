# Spec Delta

## ADDED Requirements

### Requirement: A missing slot WAL limit opens a dialog for a reader new to replication slots

When a connection test run from the connection form fails with `NO_SLOT_WAL_LIMIT`, or the form's save is refused with `code` `slot_wal_limit_missing`, the form SHALL open the slot WAL limit dialog by itself and keep the entered values. The dialog SHALL explain, in the interface language, that without a limit a long Databasus outage lets kept WAL fill the source's disk and stop the database. It SHALL explain every technical term at its first use and SHALL offer no way past the requirement.

#### Scenario: A test fails for a missing limit

- **WHEN** a user tests the settings of a physical database and the test fails with `NO_SLOT_WAL_LIMIT`
- **THEN** the slot WAL limit dialog opens over the form
- **AND** it explains what a replication slot and WAL are, and that without a limit the database can stop when its disk fills up while Databasus is down
- **AND** neither the dialog nor the form offers saving or continuing

#### Scenario: Editing a saved database whose source has no limit

- **WHEN** an editor tests the connection section of a saved physical database whose source has no slot WAL limit
- **THEN** the same dialog opens, and its check and its button use the saved database's stored secrets at its unchanged address

#### Scenario: The limit disappears between the test and the save

- **WHEN** an editor saves the connection section of a saved physical database after a successful test, and the save is refused with `code` `slot_wal_limit_missing`
- **THEN** the form stays open with the entered values and the dialog opens
- **AND** no message says that the database could not be reached

#### Scenario: The language changes while the dialog is open

- **WHEN** the dialog is open and the user changes the language
- **THEN** the dialog's text changes language, and the commands and the selected platform stay as they were

### Requirement: The slot WAL limit dialog can be closed and opened again

Closing the dialog SHALL leave the form's test failure in place as one translated sentence with an action "How to set the limit" that opens the dialog again. The form SHALL still offer neither saving nor continuing.

#### Scenario: Reopening the dialog

- **WHEN** the user closes the dialog and then uses "How to set the limit"
- **THEN** the dialog opens again with a new slot WAL limit check

### Requirement: The dialog recommends a limit and says why that size

After the check, the dialog SHALL recommend the proposed limit and say how Databasus sized it: a quarter of the size of the databases, at least 10 GB. It SHALL say what reaching the limit costs: PostgreSQL deletes the oldest WAL instead of filling the disk, the backup that needed it fails, and the next one starts from a full backup.

#### Scenario: The recommendation

- **WHEN** the check proposes a limit of 25 GB
- **THEN** the dialog recommends 25 GB and says that it is a quarter of the size of the databases, at least 10 GB
- **AND** it says that past the limit the oldest WAL is deleted, the backup that needed it fails and the next one starts from a full backup

### Requirement: The dialog waits for the slot WAL limit check

When the dialog opens, it SHALL check the slot WAL limit with the tested settings. Until this first check answers with no limit set, the dialog SHALL show only why the limit is needed and one status line: a loading indicator while pending, the translated reason of a failed check, or a sentence that the server now has a limit when the check finds one. The last two SHALL point to "Check again".

#### Scenario: The check is pending

- **WHEN** the dialog opens and the slot WAL limit check has not answered yet
- **THEN** the dialog shows why the limit is needed and a loading indicator
- **AND** it shows no limit value, no platform choice, no commands and no set button

#### Scenario: The limit was set after the test

- **WHEN** the dialog opens and the slot WAL limit check reports that a limit is already set
- **THEN** the dialog says that the server now has a limit and to use "Check again"
- **AND** it shows no proposed limit, no platform choice, no commands and no set button

#### Scenario: The check fails

- **WHEN** the slot WAL limit check itself fails
- **THEN** the dialog shows the translated reason and says to use "Check again"
- **AND** it shows no limit value, no platform choice, no commands and no set button

### Requirement: The slot WAL limit instructions follow where PostgreSQL runs

The dialog SHALL let the user choose where PostgreSQL runs among four cards with a radio indicator, one per row. The cloud provider choice SHALL be preselected when the check reports a managed PostgreSQL service, and the regular PostgreSQL choice otherwise. Each choice SHALL show how to set `max_slot_wal_keep_size` to the proposed limit there, with commands verbatim in every language, and SHALL say to use "Check again" afterwards.

#### Scenario: The platform cards

- **WHEN** the check answers
- **THEN** the cards read "Regular PostgreSQL", "Patroni", "CloudNativePG (CNPG)" and "Cloud provider (Amazon RDS, Google Cloud SQL, Azure, Aiven)", with the product names unchanged in every language

#### Scenario: A self-managed source

- **WHEN** the check reports no managed PostgreSQL service and a proposed limit of 25 GB
- **THEN** the regular PostgreSQL choice is selected and shows `ALTER SYSTEM SET max_slot_wal_keep_size = '25GB';` and `SELECT pg_reload_conf();`

#### Scenario: A managed PostgreSQL service

- **WHEN** the check reports a managed PostgreSQL service and a proposed limit of 25 GB
- **THEN** the cloud provider choice is selected and says to set `max_slot_wal_keep_size` to `25GB` in the provider's server parameters

#### Scenario: Patroni

- **WHEN** the user chooses Patroni and the proposed limit is 25 GB
- **THEN** the dialog shows `patronictl edit-config -p 'max_slot_wal_keep_size=25GB'` and says that the setting then applies to every node of the cluster

#### Scenario: CloudNativePG

- **WHEN** the user chooses CloudNativePG and the proposed limit is 25 GB
- **THEN** the dialog shows the `max_slot_wal_keep_size: "25GB"` entry under `spec.postgresql.parameters` of the cluster

### Requirement: Check again reruns the connection test

"Check again" SHALL rerun the connection test of the dialog's owner, the connection form or the settings screen. While it runs, the dialog SHALL keep its content and selected platform and disable "Check again" and the set button. A passing test SHALL close the dialog. A test still failing with `NO_SLOT_WAL_LIMIT` SHALL keep the content and add one line that the server still has no limit. Another failure SHALL close the dialog and show where the owner reports test failures.

#### Scenario: The limit was set by hand

- **WHEN** the user sets the limit on the source by hand and uses "Check again"
- **THEN** the connection test passes, the dialog closes and the form offers saving or continuing

#### Scenario: The limit is still missing

- **WHEN** the user uses "Check again" and the source still has no limit
- **THEN** the dialog stays open with the same platform and instructions and one line below them that the server still has no limit
- **AND** it shows no loading indicator in place of the instructions

#### Scenario: A repeated Check again click

- **WHEN** the user clicks "Check again" twice while the first test is pending
- **THEN** exactly one test request is sent, and the set button is disabled while it is pending

#### Scenario: Another failure

- **WHEN** the user uses "Check again" and the test fails because the password is wrong
- **THEN** the dialog closes and the form shows the wrong password failure

### Requirement: The regular PostgreSQL choice offers a button that sets the slot WAL limit

The regular PostgreSQL choice SHALL offer a button that sets the proposed limit only when the user may set it and no other slot holds more than that limit. While shown, it SHALL be the dialog's only primary action, and "Check again" SHALL be secondary. Otherwise the choice SHALL show the commands to run as a superuser, and "Check again" SHALL be primary. A successful set SHALL run the connection test as "Check again" does, and a pending set SHALL prevent another one.

#### Scenario: Setting the limit from the dialog

- **WHEN** the check reports that the user may set the limit and no other slot holds more than the proposed limit, and the user clicks the button
- **THEN** Databasus sets the limit and tests the connection again
- **AND** the dialog closes and the form offers saving or continuing

#### Scenario: The only primary action

- **WHEN** the regular PostgreSQL choice shows the button
- **THEN** the button follows the sentence that Databasus runs the commands, a divider labelled "or" separates it from the commands to run manually, and "Check again" is shown as a secondary action

#### Scenario: A non-superuser with the parameter privilege on a self-managed source

- **WHEN** the check reports no managed PostgreSQL service and that the user may set the limit, for a user who is not a superuser
- **THEN** the regular PostgreSQL choice is selected and shows the button

#### Scenario: A user without the privilege

- **WHEN** the check reports that the user may not set the limit
- **THEN** the regular PostgreSQL choice shows no button and shows the commands to run as a superuser

#### Scenario: A repeated click

- **WHEN** the user clicks the button twice while the first set is pending
- **THEN** exactly one set request is sent

#### Scenario: The limit is set in the creation wizard before the replication-only user

- **WHEN** a user creating a physical database sets the limit from the dialog at the connection step with administrator credentials and then creates the suggested replication-only user
- **THEN** the wizard completes and creates the database with the replication-only user's credentials

### Requirement: A failed set keeps the instructions

A set refused with `409` and `code` `slot_wal_limit_not_settable` SHALL replace the regular PostgreSQL instructions with one sentence saying that Databasus could not set the limit and that the commands must be run as a superuser, followed by the commands. The button SHALL stay hidden until the dialog is closed, whatever a later check reports. Any other failed set SHALL show its translated reason and keep the button available.

#### Scenario: The set is refused

- **WHEN** the user clicks the button and the answer is `409` with `code` `slot_wal_limit_not_settable`
- **THEN** the dialog says that Databasus could not set the limit and that the commands must be run as a superuser, and shows the commands without the button

#### Scenario: A later check allows the set after a refusal

- **WHEN** a set was refused with `409` and `code` `slot_wal_limit_not_settable`, and the user uses "Check again" and the new check reports that the user may set the limit and no other slot holds more than the proposed limit
- **THEN** the regular PostgreSQL choice still shows the commands to run as a superuser without the button

#### Scenario: The source cannot be reached during the set

- **WHEN** the user clicks the button and the answer is `400` with `code` `database_connection_failed`
- **THEN** the dialog shows the translated reason, keeps the instructions and offers the button again

### Requirement: The replica warning appears only when the source has other slots

The dialog SHALL warn that the limit applies to every replication slot on the source, so a replica that falls further behind than the limit loses its connection and must be rebuilt, only when the check reports other slots. When another slot already holds more than the proposed limit, the dialog SHALL instead say, in one sentence, that this limit would cut off a replica already that far behind and that the replica must be checked first.

#### Scenario: A source with a replica

- **WHEN** the check reports other replication slots, none above the proposed limit of 25 GB
- **THEN** the dialog warns that a replica more than 25 GB behind will lose its connection and must be rebuilt

#### Scenario: A replica holds more than the proposed limit

- **WHEN** the check reports that another slot holds more than the proposed limit of 25 GB
- **THEN** the dialog says that a replica is already more than 25 GB behind, that this limit would cut it off and that it must be checked first
- **AND** the general replica warning is not shown, and the regular PostgreSQL choice shows no button

#### Scenario: A regular PostgreSQL server

- **WHEN** the check reports no other replication slots
- **THEN** the dialog shows no warning about replicas

## MODIFIED Requirements

### Requirement: A connection failure keeps the input and explains itself in the form

A failed test or refused submission SHALL keep every entered value and SHALL show its reason inside the form, without a browser dialog. A failure the server classifies for a physical PostgreSQL database SHALL show its steps, except `NO_SLOT_WAL_LIMIT`, which opens the slot WAL limit dialog and leaves one sentence with "How to set the limit" in the form. A failure the server classifies for a logical PostgreSQL database because it stores DocumentDB collections SHALL explain that the database must be added as MongoDB through the address of its MongoDB-compatible gateway, and the form's own explanation SHALL NOT contain `FerretDB`, `pg_dump`, `pg_restore` or `psql`. A refused save SHALL show the server's reason inside the translated connection failure text, as for any other refused save, except `slot_wal_limit_missing`, which opens the slot WAL limit dialog. An unclassified failed test of any database variant other than physical PostgreSQL, SQLite and Files SHALL also show the hint about the allowed IP list. A failed test of a SQLite or Files database SHALL show the translated name of the step that failed next to the server's literal error text; only an SSH sign-in failure with the class `CONNECTION_FAILED` SHALL show the hint about the allowed IP list. Changing any connection setting, including an SSH setting, SHALL remove the feedback of a failed test. While a submission is pending, the form SHALL accept no input and SHALL prevent another submission. The form's own failure text and classified steps SHALL follow the selected language at render time, and the server's reason SHALL stay as the server wrote it.

#### Scenario: A test cannot reach the server

- **WHEN** a connection test answers that the database could not be reached
- **THEN** the form shows the server's reason inline with the allowed IP list hint, every value stays and no browser dialog opens

#### Scenario: A physical test fails and the SSH host changes

- **WHEN** a physical database's test shows a classified failure and the user changes the SSH host
- **THEN** the failure and its steps disappear

#### Scenario: A logical PostgreSQL test finds DocumentDB collections

- **WHEN** a logical PostgreSQL database's test fails with the reason code `DOCUMENTDB_COLLECTIONS`
- **THEN** the form shows a translated explanation that the database must be added as MongoDB through the address of its MongoDB-compatible gateway, without the allowed IP list hint, the explanation contains none of `FerretDB`, `pg_dump`, `pg_restore` and `psql`, and every value stays

#### Scenario: The language changes while a failure is visible

- **WHEN** a failed test is visible and the user changes the language
- **THEN** the form's text around the failure changes language, the server's reason stays literal and every value stays

#### Scenario: A save is refused

- **WHEN** the server refuses a save of the connection section
- **THEN** the section stays open with every value and shows the translated reason

#### Scenario: A test or a save meets a missing slot WAL limit

- **WHEN** a physical database's test fails with `NO_SLOT_WAL_LIMIT`, or its save is refused with `code` `slot_wal_limit_missing`
- **THEN** every value stays, the form shows no steps and no connection failure text, and the slot WAL limit dialog opens

#### Scenario: A repeated click during a pending save

- **WHEN** a user clicks the save control twice while the first save is pending
- **THEN** exactly one update request is sent

#### Scenario: A SQLite test could not read the file

- **WHEN** a test of a SQLite database answers with the class `FILE_NOT_READABLE` and the text `cannot read /srv/app.db: permission denied`
- **THEN** the form shows a translated explanation that the SSH user cannot read the database file and, next to it, the literal error text, without the allowed IP list hint, and every value stays

#### Scenario: A SQLite test did not reach the SSH server

- **WHEN** a test of a SQLite database answers with the class `CONNECTION_FAILED`
- **THEN** the form shows a translated explanation, the server's error text and the allowed IP list hint

#### Scenario: The language changes while a SQLite test failure is visible

- **WHEN** a failed test of a SQLite database is visible, and the user changes the language
- **THEN** the name of the step changes language, and the server's error text stays literal

#### Scenario: The path changes after a SQLite test failure

- **WHEN** a failed test of a SQLite database is visible, and the user changes the file path or any SSH setting
- **THEN** the failure and the name of the step disappear

#### Scenario: A Files test found no SFTP

- **WHEN** a test of a Files database answers with the class `SFTP_UNAVAILABLE`
- **THEN** the form shows a translated explanation that the server does not offer SFTP and, next to it, the literal error text, without the allowed IP list hint, and every value stays

#### Scenario: A Files test could not find a path

- **WHEN** a test of a Files database answers with the class `FILE_NOT_FOUND` and the text that names `/srv/missing`
- **THEN** the form shows a translated explanation that a path does not exist on the server and, next to it, the literal error text with `/srv/missing`

#### Scenario: The paths change after a Files test failure

- **WHEN** a failed test of a Files database is visible, and the user changes a path or any SSH setting
- **THEN** the failure and the name of the step disappear

#### Scenario: The server refuses a path the form accepted

- **WHEN** the user enters `/srv/app/../etc` in the paths field and tests the connection, and the server answers `400` with `code` `invalid_request` naming that path
- **THEN** the form shows the translated text for an invalid request inside the form, without a browser dialog, and every value stays, `/srv/app/../etc` included

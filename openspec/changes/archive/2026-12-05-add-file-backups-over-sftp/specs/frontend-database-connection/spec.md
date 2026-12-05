# Spec Delta

## MODIFIED Requirements

### Requirement: A connection failure keeps the input and explains itself in the form

A failed test or refused submission SHALL keep every entered value and SHALL show its reason inside the form, without a browser dialog. A failure the server classifies for a physical PostgreSQL database SHALL show its steps. A failure the server classifies for a logical PostgreSQL database because it stores DocumentDB collections SHALL explain that the database must be added as MongoDB through the address of its MongoDB-compatible gateway, and the form's own explanation SHALL NOT contain `FerretDB`, `pg_dump`, `pg_restore` or `psql`. A refused save SHALL show the server's reason inside the translated connection failure text, as for any other refused save. An unclassified failed test of any database variant other than physical PostgreSQL, SQLite and Files SHALL also show the hint about the allowed IP list. A failed test of a SQLite or Files database SHALL show the translated name of the step that failed next to the server's literal error text; only an SSH sign-in failure with the class `CONNECTION_FAILED` SHALL show the hint about the allowed IP list. Changing any connection setting, including an SSH setting, SHALL remove the feedback of a failed test. While a submission is pending, the form SHALL accept no input and SHALL prevent another submission. The form's own failure text and classified steps SHALL follow the selected language at render time, and the server's reason SHALL stay as the server wrote it.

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

## ADDED Requirements

### Requirement: The Files form shows the SSH connection, the paths and the exclusion patterns

The Files form SHALL show the SSH host, port, user name, sign-in method, its secret, the key passphrase, the paths and the exclusion patterns in its main part, without an SSH switch or an advanced settings section. Adding a Files database SHALL require the SSH fields except the passphrase, at least one path and a successful connection test. Stored SSH secrets SHALL follow the `secret-handling` spec.

#### Scenario: A new Files database

- **WHEN** the user chooses the Files type while creating a database
- **THEN** the form shows the SSH fields, the paths and the exclusion patterns at once, and it has no SSH tunnel switch and no advanced settings section

#### Scenario: No paths

- **WHEN** the user fills every SSH field and leaves every path row empty or blank
- **THEN** the connection test control is unavailable, and the form cannot be saved

#### Scenario: A relative path

- **WHEN** the user enters `srv/app` in a path row
- **THEN** the form marks the row with a translated message that a path must be absolute, and the connection test is unavailable until it is fixed

#### Scenario: Only the paths change

- **WHEN** the user changes only the paths of a saved Files database
- **THEN** the secret stays shown as stored, and the connection test is available

### Requirement: Paths are rows and exclusion patterns are chips, both sent as typed

The form SHALL show each path as a row with a remove control and an add control below. Pasting text with several lines into a row SHALL make one row per line. Exclusion patterns SHALL be chips; Enter or a paste with several lines SHALL add one chip per line. A whitespace-only entry SHALL be dropped. Every other path SHALL be sent exactly as typed, spaces included. A chip SHALL keep the spaces inside its pattern and drop the spaces at its ends. Entries SHALL be sent in the shown order.

#### Scenario: A pasted list of paths

- **WHEN** the user pastes `/srv/app`, an empty line and `/etc/nginx` into an empty path row, adds the chip `*.log`, and tests the connection
- **THEN** the form shows two path rows, and the test request carries the two paths in that order and the one pattern

#### Scenario: A path that ends with a space

- **WHEN** the user enters `/srv/old ` with a trailing space in a path row
- **THEN** the request carries `/srv/old ` with the space

#### Scenario: A pasted list of patterns

- **WHEN** the user pastes `node_modules` and `*.log` on two lines into the exclusion field
- **THEN** the field shows two chips, `node_modules` and `*.log`

### Requirement: The exclusion field offers common patterns and explains the syntax

Focusing the exclusion field SHALL open a dropdown of common patterns, each with a translated description: `node_modules`, `.git`, `*.log`, `.cache`, `tmp` and `__pycache__`. Choosing one SHALL add it as a chip, and a pattern already added SHALL NOT be offered. A help control next to the field SHALL explain name patterns, whole-path patterns and `**` with an example of each.

#### Scenario: Choosing a common pattern

- **WHEN** the user opens the exclusion dropdown and chooses `node_modules`
- **THEN** the field shows the chip `node_modules`, and the dropdown no longer offers it

#### Scenario: The syntax help

- **WHEN** the user opens the help next to the exclusion field
- **THEN** it shows, in the selected language, an example of a name pattern, of a whole-path pattern and of `**`

### Requirement: An invalid exclusion pattern is marked on its chip

A chip whose pattern the server would refuse by the `file-backups` spec SHALL be marked as invalid, with a translated reason and the corrected forms where they exist. While any chip is invalid, the connection test and saving SHALL be unavailable.

#### Scenario: A relative pattern with a slash

- **WHEN** the user adds the chip `app/cache`
- **THEN** the chip is marked as invalid, the reason suggests `cache` or an absolute path such as `/srv/app/cache`, and the connection test is unavailable

### Requirement: A Files connection test approves the settings the scan reads

The scan that follows a connection test of a Files database reads the paths, the exclusion patterns and the SSH settings. A change to any of them SHALL withdraw the test's approval, remove a shown scan result and cancel a running scan, so the form asks for a new test before saving. A test that answers after such a change SHALL start no scan.

#### Scenario: A path changes after a successful test

- **WHEN** a test of a Files database succeeds, and the user adds a path
- **THEN** the form asks for a new test before saving

#### Scenario: A pattern added after a scan

- **WHEN** a scan has finished, and the user adds the exclusion pattern `*.log`
- **THEN** the result disappears, and the form asks for a new test before saving

#### Scenario: A path changed during a scan

- **WHEN** a scan is running, and the user changes a path
- **THEN** the scan is cancelled, its counters disappear, and the form asks for a new connection test

#### Scenario: A pattern added during a scan

- **WHEN** a scan is running, and the user adds the exclusion pattern `*.log`
- **THEN** the scan is cancelled, its counters disappear, and the form asks for a new connection test

#### Scenario: A test answers after a pattern was added

- **WHEN** the user starts a test, adds the exclusion pattern `*.log` before it answers, and then tests again
- **THEN** only the second test starts a scan, and that scan uses `*.log`

### Requirement: A file scan with live counters follows a successful test

After a successful connection test of a Files database, the form SHALL start a file scan by itself and show its file count, its size and the directory being read, refreshed about every second, with a stop control. Saving or continuing SHALL stay available and SHALL end the scan, as leaving the form does. Stopping SHALL keep the last counters and say that they are incomplete.

#### Scenario: Counters grow during a scan

- **WHEN** a test of a Files database succeeds, and its scan runs for several seconds
- **THEN** the form shows the file count and the size growing, and the directory being read

#### Scenario: Saving during a scan

- **WHEN** a scan is running, and the user saves the database
- **THEN** the database is saved, and the scan is cancelled

#### Scenario: Stopping a scan

- **WHEN** the user stops a running scan
- **THEN** the counters stop, and the form says that the scan was stopped and the numbers are incomplete

### Requirement: The scan result shows only what the user acts on

A finished scan SHALL show, one number per line, the size and the file count of the backup and, when anything is excluded, the excluded size, files and folders. It SHALL name the exclusion patterns that matched nothing and list the unreadable entries with their count. It SHALL NOT show the total under the paths, the sums of each pattern, skipped special files or a compression note. A failed scan SHALL show its reason and a control that scans again, and saving SHALL stay available.

#### Scenario: The result of a scan

- **WHEN** a scan finishes with 48.6 GB in 80,000 files to back up out of 104.2 GB in 310,000 files and 5,000 folders, 900 of them backed up, the pattern `node_modules` leaving out 13.9 GB and the pattern `.svn` matching nothing
- **THEN** the form shows 48.6 GB and 80,000 files to back up, 55.6 GB, 230,000 files and 4,100 folders excluded, names `.svn` as matching nothing, and shows nothing about `node_modules` alone

#### Scenario: Nothing is excluded

- **WHEN** a scan finishes with the same totals before and after the exclusions
- **THEN** the form shows only the size and the file count to back up

#### Scenario: A failed scan

- **WHEN** a scan ends `FAILED`
- **THEN** the form shows the reason, saving stays available, and a control starts the scan again

### Requirement: Unreadable files are excluded in one click only where a pattern matches exactly that file

A control SHALL add the shown unreadable paths as whole-path chips, except a listed path and a path that contains `[`, `\`, `*` or `?`, which no pattern excludes exactly. The control SHALL be absent when no shown path can be added this way. Adding chips changes the patterns, so the form SHALL ask for a new test, whose scan shows what is still unreadable.

#### Scenario: Excluding unreadable files in one click

- **WHEN** a scan finds the unreadable file `/srv/app/config/master.key`, and the user chooses to exclude the unreadable files
- **THEN** the field gets the chip `/srv/app/config/master.key`, the result disappears, and the form asks for a new test

#### Scenario: More than 20 unreadable files

- **WHEN** a scan reports 50 unreadable entries with 20 of their paths, and the user chooses to exclude them
- **THEN** the field gets 20 chips, and the form asks for a new test

#### Scenario: Paths a pattern cannot match exactly

- **WHEN** the unreadable entries are the listed path `/srv/secrets` and the file `/srv/app/a*b.key`
- **THEN** the form lists both and offers no control that excludes them

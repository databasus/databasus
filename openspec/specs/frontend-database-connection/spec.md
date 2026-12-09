# frontend-database-connection Specification

## Purpose
Make the database connection form predictable in every scenario, so it asks only for what the scenario uses, never treats a secret as stored unless it is, and lets a database be saved only with settings a test approved.

## Requirements

### Requirement: The connection form asks for what its scenario uses

Adding a database SHALL require the connection fields of its engine, including the password, and a successful connection test before the user continues. Editing a saved database SHALL require the same fields and test, except that a stored secret MAY stay empty while the address that secret is used at stays the saved one, as the `secret-handling` spec defines the resource address. A restore target SHALL require the same fields as adding a database, SHALL have no connection test and SHALL offer its start once those fields are filled. Every connection option of every engine SHALL remain available when adding and editing, and the PostgreSQL logical, PostgreSQL physical, MySQL, MariaDB and MongoDB variants SHALL keep their own options.

#### Scenario: A new database without a password

- **WHEN** a user fills every other required field of a new database and leaves its password empty
- **THEN** the connection test control is disabled

#### Scenario: A saved database without a new password

- **WHEN** a user changes the user name of a saved database and leaves its password empty
- **THEN** the test control is enabled and the test uses the stored password

#### Scenario: A saved database at another port

- **WHEN** a user changes the port of a saved database and leaves its password empty
- **THEN** a message under the password field says the address changed and the password must be entered again, and the test control is disabled

#### Scenario: A filled restore target

- **WHEN** a user fills every required field of a restore target
- **THEN** the form offers the start control and shows no connection test control

#### Scenario: MariaDB options

- **WHEN** a user opens the advanced settings of a MariaDB database
- **THEN** the event exclusion and Galera options are offered, and they are not offered for a MySQL database

### Requirement: The connection form presents a value as stored only while the saved database still holds it

The form SHALL show a secret, certificate or SSH credential as stored only while editing the saved database that holds it. In every other case the form SHALL show the value the user typed. A saved client certificate SHALL appear as stored only while the form still holds that saved certificate. Turning SSL off or choosing to replace the certificates SHALL remove them from the form, and the form SHALL then show empty editable certificate fields, also after SSL is turned on again. A save SHALL send the certificates the form shows, so an empty client or root certificate is removed from the saved database. A secret left empty while editing, including the client key, SHALL be omitted from the request and keep its stored value, as long as the address that secret is used at stays the saved one. While that address differs from the saved one, as the `secret-handling` spec defines the resource address, the form SHALL require the secret where the settings use it, and SHALL show under its empty field a message that the address changed and the secret must be entered again. The SSH credentials of a tunnel that was disabled in the saved database SHALL be required without that message, because the form never showed them as stored, while the database password SHALL still get it. The SSH credentials SHALL leave their stored state for empty editable fields. A saved client certificate that the form still holds SHALL stay shown as stored, because it is not a secret and is still sent, and an empty required client key field SHALL appear with it, the root certificate unchanged. When the address returns to the saved value, the message SHALL disappear, the stored states SHALL return and the additional client key field SHALL go away while it is empty. A value the user typed SHALL stay, and a typed client key SHALL keep its field visible, so the save never sends a value the form does not show. Each secret SHALL follow its own address, so a database password follows the database's address and its SSH tunnel, and the SSH credentials follow only the tunnel. This is a security rule: a stored secret must not appear available, or be sent to a server, outside the database it belongs to, and the form must not show a certificate as kept while the save removes it.

#### Scenario: A certificate typed in the wizard

- **WHEN** a user types a client certificate for a new database, continues and goes back to the connection step
- **THEN** the form shows the typed certificate as editable text and offers no replace control

#### Scenario: A saved database with a client certificate

- **WHEN** a user edits the connection of a saved database with a client certificate
- **THEN** the form shows the certificate as stored and offers a replace control

#### Scenario: SSL is turned off and on again

- **WHEN** a user turns SSL off and on again for a saved database with a client certificate, tests the connection and saves
- **THEN** the form shows empty certificate fields with no replace control, and the update request contains no certificate and no client key

#### Scenario: Replace is left empty

- **WHEN** a user chooses to replace the certificates of a saved database and leaves the fields empty
- **THEN** the fields stay empty and editable, and the update request contains no certificate and no client key

#### Scenario: An empty secret on save

- **WHEN** a user saves a saved database with its password left empty at the same host and port
- **THEN** neither the test nor the update request contains a password

#### Scenario: The SSH tunnel moved to another host

- **WHEN** a user changes the SSH tunnel host of a saved database with stored SSH credentials
- **THEN** the form shows editable empty SSH credential fields instead of the stored state, and the test control is disabled until the credential and the database password are entered

#### Scenario: The address returned to the saved value

- **WHEN** a user changes the host of a saved database and then restores its saved value
- **THEN** the message under the password field disappears, and the test control is enabled

#### Scenario: The SSH tunnel turned off

- **WHEN** a user turns off the enabled SSH tunnel of a saved database and leaves the password empty
- **THEN** the SSH fields disappear, the message appears under the password field, and the test control is disabled

#### Scenario: The MongoDB SRV flag changed

- **WHEN** a user changes the SRV flag of a saved MongoDB database and leaves the password empty
- **THEN** the message appears under the password field, and the test control is disabled

#### Scenario: A database moved behind the same tunnel

- **WHEN** a user changes the host of a saved database behind an unchanged enabled SSH tunnel with stored credentials and leaves the password empty
- **THEN** the message appears under the password field, the SSH credentials stay in their stored state, and the test control is disabled until the password is entered

#### Scenario: A moved host with a saved client certificate

- **WHEN** a user changes the host of a saved PostgreSQL database with a client certificate and enters the password
- **THEN** the certificate stays shown as stored, an empty client key field with the message appears, and the test control is disabled until the key is entered

#### Scenario: The host returned with a saved client certificate

- **WHEN** a user changes the host of a saved PostgreSQL database with a client certificate and then restores its saved value
- **THEN** only the stored certificate with its replace control is shown

#### Scenario: The host returned with a typed client key

- **WHEN** a user changes the host of a saved PostgreSQL database with a client certificate, types a client key and then restores the saved host
- **THEN** the client key field stays visible with the typed key, and the message is not shown

#### Scenario: A disabled SSH tunnel turned on

- **WHEN** a user turns on the disabled SSH tunnel of a saved database and leaves the secrets empty
- **THEN** the SSH credential fields are empty and show no message, the message appears under the database password, and the test control is disabled

#### Scenario: Replace at a moved host

- **WHEN** a user changes the host of a saved PostgreSQL database with a client certificate, enters the password and chooses to replace the certificates, leaving them empty
- **THEN** no client key is required, and the test control is enabled

### Requirement: A connection test approves only the settings it tested

When adding or editing a database, the form SHALL offer saving or continuing only after a successful test of the current connection settings. Any change to a connection setting SHALL withdraw that approval, even if the value later returns to the tested one. A setting that does not affect the connection, such as a schema or table selection, SHALL keep the approval. An answer to a test SHALL be ignored if the connection settings changed after the test began, if the form closed or if the session changed. A test already pending SHALL prevent another test.

#### Scenario: A password changes during a test

- **WHEN** a user changes the password while a test is pending and the test then succeeds
- **THEN** the form does not offer saving and asks for a new test

#### Scenario: A failure answers after a change

- **WHEN** a user changes the password while a test is pending and the test then fails
- **THEN** the form shows no failure from that test

#### Scenario: A value returns to the tested one

- **WHEN** a test succeeds and the user changes the port and changes it back
- **THEN** the form asks for a new test

#### Scenario: A table selection changes after a test

- **WHEN** a test succeeds and the user adds an excluded table
- **THEN** the form still offers saving

#### Scenario: Leaving during a test

- **WHEN** the form closes while a test is pending and the test then answers
- **THEN** no feedback appears and the answer changes nothing

#### Scenario: The session changes during a test

- **WHEN** the session changes while a test is pending and the test then answers
- **THEN** no feedback appears and the form does not offer saving

#### Scenario: A repeated test click

- **WHEN** a user clicks the test control twice while the first test is pending
- **THEN** exactly one test request is sent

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

### Requirement: The SSL mode follows the host until the user chooses it

For a new PostgreSQL database or restore target, the form SHALL derive the SSL mode from the host as it is typed, until the user chooses a mode or imports a connection string. A host starting with `https://` SHALL give `require`. A host starting with `http://`, the host `localhost` and an IPv4 address SHALL give `disable`. Any other host SHALL leave the mode unchanged. A choice SHALL remain while the user moves between wizard steps of the same database type, and a new database type SHALL derive its mode again. For a saved database the form SHALL treat the stored mode as chosen, and only a host entered with `https://` SHALL change it, by turning on SSL if it is off. Turning SSL off, whether chosen or derived, SHALL clear the entered certificates.

#### Scenario: A new database on localhost

- **WHEN** a user types `localhost` as the host of a new database without choosing an SSL mode
- **THEN** the SSL mode is `disable`

#### Scenario: A new database on an IPv4 address

- **WHEN** a user types `10.0.0.5` as the host of a new database without choosing an SSL mode
- **THEN** the SSL mode is `disable`

#### Scenario: A new database on a remote hostname

- **WHEN** a user types `db.example.com` as the host of a new database whose SSL mode is `require` without having chosen it
- **THEN** the SSL mode stays `require`

#### Scenario: A choice survives going back

- **WHEN** a user chooses an SSL mode and certificates, continues, goes back and changes the host to `localhost`
- **THEN** the chosen SSL mode and the certificates stay

#### Scenario: A saved database with a new host

- **WHEN** a user changes the host of a saved database to `localhost`
- **THEN** the stored SSL mode stays

#### Scenario: A saved database with an https host

- **WHEN** a user enters a host with `https://` for a saved database whose SSL mode is `disable`
- **THEN** the SSL mode becomes `require`

#### Scenario: A derived mode turns SSL off

- **WHEN** a user has typed certificates for a new database without choosing an SSL mode and then types `localhost` as the host
- **THEN** the SSL mode is `disable` and the certificates are cleared

### Requirement: A connection string fills the form of its own engine

The form SHALL import a connection string from the clipboard. When the clipboard API is unavailable, the form SHALL offer a manual paste. When reading the clipboard fails, the form SHALL show a translated error and change nothing. An accepted string SHALL fill its engine's fields and withdraw test approval. A string the engine does not accept SHALL show a translated error and SHALL change nothing. MariaDB SHALL accept `mariadb://`, `mysql://`, `jdbc:mariadb://`, `jdbc:mysql://` and the key-value format. MySQL SHALL accept `mysql://`, `jdbc:mysql://` and the key-value format, and SHALL refuse the MariaDB schemes.

#### Scenario: A MariaDB string in a MariaDB form

- **WHEN** a user imports `mariadb://user:secret@db.example.com:3306/shop` into a MariaDB form
- **THEN** the host, port, user, password and database name are filled and a new test is required

#### Scenario: A MariaDB string in a MySQL form

- **WHEN** a user imports `mariadb://user:secret@db.example.com:3306/shop` into a MySQL form
- **THEN** the form shows a format error and every field keeps its value

#### Scenario: The clipboard API is unavailable

- **WHEN** a user starts the import where the clipboard API is unavailable
- **THEN** the form offers a manual paste, and a pasted string is imported

#### Scenario: Reading the clipboard fails

- **WHEN** a user starts the import and reading the clipboard fails
- **THEN** the form shows a translated error, opens no manual paste and every field keeps its value

### Requirement: The connection form works by label and keyboard

Every field of the form SHALL be identified by its visible label, and the connection string import SHALL be reachable and usable by keyboard.

#### Scenario: Finding the password field

- **WHEN** an assistive technology lists the form's controls
- **THEN** the password field is announced with its visible label

#### Scenario: Importing by keyboard

- **WHEN** a keyboard user moves focus to the import control and activates it
- **THEN** the import starts as it does with a pointer

### Requirement: An imported PostgreSQL string avoids transaction-mode poolers

A transaction-mode pooler may hand a client to another server process between transactions, while backups and restores depend on settings made once per session. When a PostgreSQL connection string is imported in any accepted format, URI, JDBC or key-value, the form SHALL therefore fill the address of a direct or session-mode connection to the same database instead of a known transaction-mode pooler, and SHALL show no message about the replacement.

- A Neon pooler host, whose first label ends with `-pooler` under `neon.tech`, SHALL be filled as the same host without the `-pooler` suffix of its first label. The port, user, password, database name and SSL mode SHALL be filled as the string gives them.
- A Supabase pooler host under `pooler.supabase.com` with port 6543 SHALL be filled with port 5432 on the same host. Every other field SHALL be filled as the string gives it.
- Every other host and port SHALL be filled unchanged. This includes a Supabase pooler host on port 5432, a host outside `neon.tech` whose first label ends with `-pooler`, and a host outside `pooler.supabase.com` on port 6543.
- A host or port the user types into the fields by hand SHALL be kept as typed.

#### Scenario: A Neon pooler string

- **WHEN** a user imports `postgresql://owner:secret@ep-young-dew-123456-pooler.c-8.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require`
- **THEN** the host is `ep-young-dew-123456.c-8.us-east-2.aws.neon.tech`, the port 5432, the user `owner`, the database `neondb` and the SSL mode `require`
- **AND** the form shows no message about the host

#### Scenario: A Neon pooler string in the key-value format

- **WHEN** a user imports `host=ep-young-dew-123456-pooler.c-8.us-east-2.aws.neon.tech port=5432 dbname=neondb user=owner password=secret sslmode=require`
- **THEN** the host is `ep-young-dew-123456.c-8.us-east-2.aws.neon.tech` and every other field is filled as the string gives it

#### Scenario: A direct Neon string

- **WHEN** a user imports a Neon string whose host is `ep-young-dew-123456.c-8.us-east-2.aws.neon.tech`
- **THEN** the host is filled unchanged

#### Scenario: A pooler-named host outside Neon

- **WHEN** a user imports a string whose host is `db-pooler.example.com`
- **THEN** the host is filled unchanged

#### Scenario: A Supabase transaction pooler string

- **WHEN** a user imports `postgres://postgres.abcdef:secret@aws-0-eu-central-1.pooler.supabase.com:6543/postgres`
- **THEN** the host is `aws-0-eu-central-1.pooler.supabase.com` and the port 5432
- **AND** the user is `postgres.abcdef`

#### Scenario: A Supabase session pooler string

- **WHEN** a user imports a Supabase pooler string on port 5432
- **THEN** the host and port are filled unchanged

#### Scenario: Port 6543 outside Supabase

- **WHEN** a user imports a string whose host is `pooler.example.com` on port 6543
- **THEN** the host and port are filled unchanged

#### Scenario: A pooler host typed by hand

- **WHEN** a user types `ep-young-dew-123456-pooler.c-8.us-east-2.aws.neon.tech` into the host field
- **THEN** the field keeps the typed host

### Requirement: The SQLite form shows the SSH connection as the main one

The form of a SQLite database SHALL show the SSH host, the port, the user name, the sign-in method, its secret, the key passphrase and the file path in its main part, without an SSH switch and without an advanced settings section. Adding a SQLite database SHALL require these fields, except the optional passphrase, and a successful connection test. Stored SSH secrets SHALL follow the address from the `secret-handling` spec.

#### Scenario: A new SQLite database

- **WHEN** the user chooses the SQLite type while creating a database
- **THEN** the form shows the SSH fields and the file path at once, and it has no SSH tunnel switch and no advanced settings section

#### Scenario: The SSH host of a saved SQLite database with key sign-in changes

- **WHEN** the user changes the SSH host of a saved SQLite database that signs in with a key and a passphrase
- **THEN** the key and passphrase fields become empty and editable, a message under the key field says that the address changed and the key must be entered again, the passphrase field stays optional and without a message, and the connection test is unavailable until a key is entered

#### Scenario: The SSH port of a saved SQLite database changes

- **WHEN** the user changes the SSH port of a saved SQLite database with password sign-in
- **THEN** the password field becomes empty with a message that the address changed, and the connection test is unavailable until a password is entered

#### Scenario: The sign-in method changes

- **WHEN** the user switches a saved SQLite database from key sign-in to password sign-in
- **THEN** the form shows an empty required password field without the address-change message, and the connection test is unavailable until a password is entered

#### Scenario: The file path changes

- **WHEN** the user changes only the file path of a saved SQLite database
- **THEN** the secret stays shown as stored, and the connection test is available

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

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

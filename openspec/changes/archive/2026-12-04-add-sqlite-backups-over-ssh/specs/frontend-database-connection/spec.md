# Spec Delta

## MODIFIED Requirements

### Requirement: A connection failure keeps the input and explains itself in the form

A failed test or refused submission SHALL keep every entered value and SHALL show its reason inside the form, without a browser dialog. A failure the server classifies for a physical PostgreSQL database SHALL show its steps. A failure the server classifies for a logical PostgreSQL database because it stores DocumentDB collections SHALL explain that the database must be added as MongoDB through the address of its MongoDB-compatible gateway, and the form's own explanation SHALL NOT contain `FerretDB`, `pg_dump`, `pg_restore` or `psql`. A refused save SHALL show the server's reason inside the translated connection failure text, as for any other refused save. An unclassified failed test of any database variant other than physical PostgreSQL and SQLite SHALL also show the hint about the allowed IP list. A failed test of a SQLite database SHALL show the translated name of the step that failed next to the server's literal error text; only an SSH sign-in failure with the class `CONNECTION_FAILED` SHALL show the hint about the allowed IP list. Changing any connection setting, including an SSH setting, SHALL remove the feedback of a failed test. While a submission is pending, the form SHALL accept no input and SHALL prevent another submission. The form's own failure text and classified steps SHALL follow the selected language at render time, and the server's reason SHALL stay as the server wrote it.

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

## ADDED Requirements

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

# sqlite-databases Specification

## Purpose
Describes the SQLite databases that Databasus backs up through SSH access to the server that holds the database file: their settings and connection test, the SQLite reader on that server, the consistency and integrity of the copy, cancellation and the healthcheck.

## Requirements

### Requirement: Databasus connects to a SQLite database only over SSH

The settings of a SQLite database SHALL consist of an SSH host, a port, a user name, a sign-in method (a password, or a private key with an optional passphrase) and the absolute path to the database file. The SSH connection SHALL be required and SHALL have no disabled state. An empty or relative path and a missing host SHALL get `400` with `code` `invalid_request` and the field name, without connecting anywhere. The `secret-handling` spec decides when the secret of the sign-in method is required.

#### Scenario: A relative file path

- **WHEN** a member creates a SQLite database with the path `data/app.db`
- **THEN** the response is `400` with `code` `invalid_request` and an error on the path field, the database is not created, and no SSH connection is opened

#### Scenario: Creation without a secret

- **WHEN** a member creates a SQLite database with password sign-in and sends no password
- **THEN** the response is `400` with `code` `invalid_request` and an error on the password field, and no SSH connection is opened

#### Scenario: Sign-in with a private key and a passphrase

- **WHEN** a member tests SQLite settings with a private key protected by a passphrase and the correct passphrase
- **THEN** the test signs in to the server with the key and reports a successful connection

### Requirement: A SQLite connection test names the step that failed

A test of a SQLite database SHALL go through these steps in order: the SSH sign-in; the server's operating system and architecture; the start of the SQLite reader; the existence of the file; the right to read it; the right to read the `-wal` and `-shm` files of a database in WAL mode; the SQLite 3 format. A failed test SHALL report the class of the step that failed and the error text the server or the reader returned.

#### Scenario: The file does not exist

- **WHEN** a member tests SQLite settings, and the server has no file at the given path
- **THEN** the test reports a failure with the class `FILE_NOT_FOUND`, and the error text contains the path

#### Scenario: No right to read the file

- **WHEN** the file exists, but the SSH user cannot read it
- **THEN** the test reports a failure with the class `FILE_NOT_READABLE`, and the error text contains `permission denied` and the path

#### Scenario: No right to read `-wal` or `-shm` of a database in WAL mode

- **WHEN** the database is in WAL mode, the application keeps it open, and the SSH user can read the database file but cannot read the `-wal` or `-shm` file
- **THEN** the test reports a failure with the class `WAL_SHM_NOT_ACCESSIBLE`, and the error text contains the path to the inaccessible file

#### Scenario: No right to write `-shm` is needed

- **WHEN** the database is in WAL mode, the application keeps it open, and the SSH user can read the database file, `-wal` and `-shm` but cannot write to them
- **THEN** the test passes, and the backup contains the changes that exist only in `-wal`

#### Scenario: The file is not a SQLite database

- **WHEN** a member gives the path to a text file
- **THEN** the test reports a failure with the class `NOT_SQLITE_DATABASE`

#### Scenario: The server does not run Linux

- **WHEN** the SSH sign-in succeeded, but the server reports an operating system other than Linux or an architecture other than amd64 and arm64
- **THEN** the test reports a failure with the class `HOST_PLATFORM_UNSUPPORTED`, and the error text names the system and architecture it found

#### Scenario: Running the reader is not allowed

- **WHEN** the SSH user's home directory is mounted so that files in it cannot be executed
- **THEN** the test reports a failure with the class `READER_NOT_STARTED`

### Requirement: SQLite settings never run on the server as a command

The file path and the other settings of a SQLite database SHALL reach the user's server only as values. No value SHALL make the server run a command, or read, create, change or delete another file. A path with a control character SHALL get `400` with `code` `invalid_request`. Spaces, quotes, `$`, `;` and other characters in the path SHALL stay allowed and SHALL be used as part of the file name. This is a security rule.

#### Scenario: A path that tries to run a command

- **WHEN** a member tests SQLite settings with the path `/srv/app.db; touch /tmp/pwned`
- **THEN** the test looks for a file with that whole name and reports a failure with the class `FILE_NOT_FOUND`, and the file `/tmp/pwned` does not appear on the server

#### Scenario: A path with spaces and quotes

- **WHEN** the database is in the file `/srv/my app/'data'.db`, and a member gives that path
- **THEN** the test and the backup work with that file

#### Scenario: A path with a line break

- **WHEN** a member creates a SQLite database with a path that contains a line break
- **THEN** the response is `400` with `code` `invalid_request` and an error on the path field, and no SSH connection is opened

### Requirement: Nothing is installed on or left behind on the user's server

The server SHALL need only SSH access, a POSIX shell, the utilities `uname`, `mktemp`, `head`, `chmod`, `rm` and `find`, which both GNU coreutils with findutils and busybox provide, and a home directory where files may be executed. `sqlite3` SHALL NOT be required. The SQLite reader SHALL NOT stay on the server after an operation, including after a lost connection. Databasus SHALL NOT raise the privileges of the SSH user.

#### Scenario: The server has no sqlite3

- **WHEN** the server has no `sqlite3` program, and a backup of a SQLite database starts
- **THEN** the backup completes successfully

#### Scenario: No Databasus files remain on the server after a backup

- **WHEN** a backup of a SQLite database has finished
- **THEN** the SSH user's home directory has no files or directories that Databasus created

#### Scenario: The connection is lost in the middle of a backup

- **WHEN** the SSH connection is lost while the SQLite reader is sending the copy of the database
- **THEN** neither a process nor a file of the reader remains on the server

#### Scenario: A directory left behind by a killed process

- **WHEN** the home directory holds a `.databasus-*` directory older than one day, and an operation with this server starts
- **THEN** that directory is gone after the operation

### Requirement: The reader is chosen by the server's architecture

The Databasus image SHALL contain the SQLite reader for amd64 and for arm64, whatever the architecture of Databasus itself. Databasus SHALL deliver the arm64 build to a server that reports the architecture `aarch64` or `arm64`, and the amd64 build to a server that reports `x86_64` or `amd64`.

#### Scenario: A server on arm64

- **WHEN** the server reports the architecture `aarch64`
- **THEN** Databasus delivers the arm64 build to it

#### Scenario: A server on amd64

- **WHEN** the server reports the architecture `x86_64`
- **THEN** Databasus delivers the amd64 build to it

### Requirement: A SQLite backup is a consistent copy of the database at one moment

A backup of a SQLite database SHALL contain the database exactly as it was when the SQLite reader's read transaction began: with every transaction committed by that moment, including those not yet moved from the WAL journal into the main file, and without changes committed later. This SHALL hold also when the application writes to the database during the backup. The file from the backup SHALL pass `PRAGMA integrity_check`.

#### Scenario: Writes during a backup

- **WHEN** an application keeps inserting rows with sequential numbers into a SQLite database in WAL mode while its backup runs
- **THEN** the downloaded file passes `PRAGMA integrity_check`, its rows form a gapless prefix of the numbers, and their count is no less than the row count before the backup began and no more than the row count after it ended

#### Scenario: Changes only in the WAL journal

- **WHEN** the last committed transactions still exist only in the WAL journal, and a backup starts
- **THEN** the downloaded file contains the data of those transactions

#### Scenario: A database in rollback mode

- **WHEN** a backup of a SQLite database in rollback journal mode starts
- **THEN** the backup completes successfully, and the downloaded file passes `PRAGMA integrity_check`

#### Scenario: An old file format

- **WHEN** the database was created by SQLite 3.7.17 with schema format 1 and a rollback journal
- **THEN** the connection test passes, and the downloaded backup file passes `PRAGMA integrity_check` and contains the same rows

### Requirement: A backup of a database in WAL mode does not block the application

While a backup of a SQLite database in WAL mode runs, the application SHALL keep reading the database and committing transactions to it without waiting for the backup to end.

#### Scenario: A transaction during a backup

- **WHEN** an application with a zero lock wait time commits a transaction to a database in WAL mode while its backup runs
- **THEN** the transaction commits without a database-busy error

### Requirement: The copy keeps the database as SQLite sees it

The file from a backup SHALL be the same SQLite database, not a rebuild of it: it SHALL keep the application's schema version number (`user_version`), the application identifier (`application_id`), the page size, the row identifiers and the content of virtual tables, such as full-text indexes.

#### Scenario: The application's schema version number

- **WHEN** an application has set its database's `user_version` to 42, and a backup is taken
- **THEN** the downloaded file's `user_version` is 42

#### Scenario: The application identifier and the page size

- **WHEN** the database was created with `application_id` 1234 and a page size of 8192 bytes, and a backup is taken
- **THEN** the downloaded file's `application_id` is 1234, and its page size is 8192

#### Scenario: Row identifiers

- **WHEN** rows were deleted from a table without an explicit primary key, and a backup is taken
- **THEN** the row identifiers in the downloaded file match the identifiers in the database

#### Scenario: A full-text index

- **WHEN** the database has an FTS5 table with indexed text, and a backup is taken
- **THEN** a full-text search over the downloaded file finds the same rows as over the database

### Requirement: An incomplete copy never becomes a successful backup

A SQLite backup SHALL end as `COMPLETED` only when Databasus received the compressed stream of the copy to its end, the checksum of its content matched, and the SQLite reader exited successfully. In any other case the backup SHALL end as `FAILED` with a reason, and its file SHALL be deleted the way the file of any failed backup is deleted.

#### Scenario: The reader is killed in the middle of the transfer

- **WHEN** the SQLite reader on the server is forcibly terminated before it has sent the whole copy
- **THEN** the backup is recorded as `FAILED`, and its file is deleted from the storage

#### Scenario: A lost connection

- **WHEN** the network between Databasus and the server disappears in the middle of a backup
- **THEN** the backup is recorded as `FAILED` with a reason that names the lost connection, and the next backup starts under the config's retry rules

### Requirement: Cancelling or stopping a backup releases the database on the server

When a SQLite backup is cancelled, stopped together with Databasus, exceeds its time limit or loses its connection, the SQLite reader on the server SHALL exit and SHALL stop holding the database, so that in WAL mode moving the journal into the main file resumes, and in rollback mode writes are possible again. The outcome of the backup SHALL then follow the `logical-backup-outcome` spec.

#### Scenario: Cancelling a backup of a database in rollback mode

- **WHEN** a member cancels a running backup of a SQLite database in rollback mode
- **THEN** the backup is recorded as `CANCELED`, no process of the reader remains on the server, and the application can commit transactions to the database again

### Requirement: A SQLite healthcheck does not run a program on the server

The healthcheck of a SQLite database SHALL record an attempt with the result `AVAILABLE` when the SSH sign-in succeeded and the file at the given path exists and the SSH user can read it, and with the result `UNAVAILABLE` otherwise. It SHALL NOT deliver the SQLite reader to the server.

#### Scenario: The file was deleted

- **WHEN** the database file was deleted from the server, and a healthcheck runs
- **THEN** the attempt is recorded with the result `UNAVAILABLE`

#### Scenario: A healthcheck leaves nothing behind

- **WHEN** a healthcheck of a SQLite database runs
- **THEN** no file is sent to the server, and nothing new appears in the SSH user's home directory

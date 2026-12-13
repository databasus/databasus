# host-console-commands Specification

## Purpose

Describes the console commands of the Databasus binary that the operator runs on the host or inside the container: which ones exist, what each does and does not do, so that access recovery and startup checks work the same way from version to version.

## Requirements

### Requirement: The binary offers a stable set of console commands

The Databasus binary SHALL accept these commands with these flags:

- the `healthcheck` subcommand checks that the running server answers the version request;
- `--test-storage` saves and deletes a probe file through local storage;
- `--new-password` with `--email` changes an account's password;
- `--create-user` with `--email`, `--password`, `--role` and an optional `--name` creates an account;
- `--disable-2fa` turns off the second factor at sign-in;
- `--reset-2fa` with `--email` removes one account's authenticator app and its recovery codes;
- `--list-admins` prints the addresses of all administrators.

The usage text of `--disable-2fa`, `--reset-2fa` and `--email` SHALL describe both second-factor methods and both commands that take an address. What each command does with accounts and settings is described by the `root-admin-account`, `two-factor-authentication` and `authenticator-app` specs. The names of the commands and flags SHALL NOT change, because the user documentation and the container startup script record them. For the same reason the binary in the image SHALL stay available as `/app/main`, that is as `./main` from the container's working directory, and as `databasus` on `PATH`.

#### Scenario: Operator resets a password following the README

- **WHEN** the operator runs `docker exec -it databasus ./main --new-password=<password> --email=<address>` for an existing account
- **THEN** the command prints that the password was reset and exits with code 0
- **AND** the account signs in with the new password

#### Scenario: Operator creates an account

- **WHEN** the operator runs `docker exec -it databasus ./main --create-user --email=<address> --password=<password> --role=member`
- **THEN** the command prints the result and exits with code 0
- **AND** the account signs in with that address and password

#### Scenario: Operator disables the second factor

- **WHEN** the operator runs `docker exec -it databasus ./main --disable-2fa` on an instance that requires a code at sign-in
- **THEN** the command prints that the second factor is off and exits with code 0
- **AND** the next password sign-in of an account without an authenticator app needs no code

#### Scenario: Operator resets an account's authenticator app

- **WHEN** the operator runs `docker exec -it databasus ./main --reset-2fa --email=<address>` for an account with a connected authenticator app
- **THEN** the command prints that the app was reset and exits with code 0
- **AND** the account's next password sign-in no longer asks for a code from that app

#### Scenario: Operator looks up an administrator's address

- **WHEN** the operator runs `docker exec -it databasus ./main --list-admins`
- **THEN** the command prints the addresses of all administrators unmasked and exits with code 0

### Requirement: A console command does only its own work and exits

A console command SHALL perform its action and end the process. It SHALL NOT open an HTTP port and SHALL NOT start background work: backups, restores, health checks, cleanups and telemetry. On success the command SHALL exit with code 0. On failure it SHALL exit with a non-zero code, report the reason and SHALL NOT change any account or any instance setting. Migrations the command applied before its action stay applied.

The binary SHALL refuse before reading the connection string and before connecting to the internal database in four cases:

- `--create-user` is passed together with `--new-password`: the message explains that the new account's password goes in `--password`;
- `--create-user` is passed without `--email`;
- `--new-password` is passed without `--email`;
- `--reset-2fa` is passed without `--email`.

The account creation command checks the values of `--password`, `--role` and `--name` as the `root-admin-account` spec requires, after connecting to the database, and on refusal also changes no account. When several command flags are passed, the binary SHALL run only the first command in the order `--test-storage`, `--list-admins`, `--create-user`, `--new-password`, `--disable-2fa`, `--reset-2fa`, and the other command flags SHALL NOT run.

#### Scenario: Command inside a running container

- **WHEN** the operator opens a shell in a running container and runs a password reset there
- **THEN** the command finds this container's internal database, resets the password and exits with code 0
- **AND** the command's process opens no listening port and starts no backups, restores, health checks, cleanups or telemetry
- **AND** the running server answers 200 on `GET /api/v1/system/version` the whole time

#### Scenario: Password reset for an unknown address

- **WHEN** the operator runs a password reset with an address the instance does not have
- **THEN** the command exits with a non-zero code, reports the error and changes no account

#### Scenario: Password reset without an address

- **WHEN** the operator runs `--new-password=<password>` without `--email`, and the connection string to the internal database is neither set nor published
- **THEN** the command exits with a non-zero code and says that the address goes in `--email`
- **AND** the output has no message about a missing connection string, because the command never got that far

#### Scenario: Authenticator reset without an address

- **WHEN** the operator runs `--reset-2fa` without `--email`, and the connection string to the internal database is neither set nor published
- **THEN** the command exits with a non-zero code, says that the address goes in `--email` and changes no account
- **AND** the output has no message about a missing connection string, because the command never got that far

#### Scenario: Disable and reset passed together

- **WHEN** the operator runs `--disable-2fa --reset-2fa --email=<address>`
- **THEN** only the second factor requirement is switched off, and the account's authenticator app stays connected

#### Scenario: Account creation with the password reset flag

- **WHEN** the operator runs `--create-user` together with `--new-password`
- **THEN** the command refuses, explains that the password goes in `--password`, exits with a non-zero code and changes no account

### Requirement: Commands write the same audit records as before

Creating an account, resetting a password, disabling the second factor and resetting an authenticator app from the console SHALL write the same audit events as these actions do outside the console: the record of the created account that the `root-admin-account` spec requires, the record of the password change, the record of disabling the second factor that the `two-factor-authentication` spec requires, and the record of the app reset that the `authenticator-app` spec requires. A console command SHALL NOT skip an audit record because it runs without the server.

#### Scenario: Account created from the console

- **WHEN** the operator creates an account from the console
- **THEN** the audit log holds a record with its address and role saying that it was created from the host console

#### Scenario: Password reset from the console

- **WHEN** the operator resets an account's password from the console
- **THEN** the audit log holds a record of that account's password change

#### Scenario: Second factor disabled from the console

- **WHEN** the operator disables the second factor from the console
- **THEN** the audit log holds a record saying that the second factor was disabled from the host

#### Scenario: Authenticator app reset from the console

- **WHEN** the operator resets an account's authenticator app from the console
- **THEN** the audit log holds a record naming that account and saying that its app was reset from the host

### Requirement: Commands work with the schema of the current version

A command that works with accounts or settings SHALL apply the migrations of the internal database that are not applied yet before its action, the same way a server start does.

#### Scenario: New version command on an old version database

- **WHEN** the operator runs a password reset with a new version binary on a database where that version's migrations are not applied
- **THEN** the command applies the migrations, resets the password and exits with code 0

### Requirement: The storage probe and the `healthcheck` subcommand need no internal database

`--test-storage` SHALL work before the internal database has started: it SHALL NOT require a connection string to it, connect to it or apply migrations. The `healthcheck` subcommand SHALL NOT require any setting and SHALL exit with code 0 only when the running server answers the version check.

#### Scenario: Storage probe at container startup

- **WHEN** the container startup script runs `--test-storage` before the internal database starts and without a connection string
- **THEN** the command saves and deletes the probe file and exits with code 0

#### Scenario: `healthcheck` subcommand without a server

- **WHEN** `databasus healthcheck` runs through the link on `PATH` while the server does not listen on its port
- **THEN** the command prints that the check failed and exits with a non-zero code

### Requirement: Asking for help succeeds

Starting the program with `-h`, `-help` or `--help` SHALL print the usage text and exit with code 0, without reading settings or opening the internal database. An unknown flag SHALL still print the usage text and exit with code 2.

#### Scenario: Help is requested

- **WHEN** an operator runs the program with `--help`, where the connection string is neither set nor published
- **THEN** the usage text is printed and the program exits with code 0
- **AND** the output has no message about a missing connection string

#### Scenario: An unknown flag

- **WHEN** an operator runs the program with a flag it does not know
- **THEN** the usage text is printed and the program exits with code 2

### Requirement: Database-opening console commands run outside recovery

Operators SHALL run console commands that open the internal database outside recovery. Concurrent execution is unsupported, and the product SHALL NOT promise exclusion or safe failure for such overlap. Mounted-file recovery targets SHALL defer account creation until recovery succeeds. Ordinary console commands beside a running server remain supported outside recovery.

#### Scenario: Command beside a running server outside recovery

- **WHEN** an operator runs a password reset beside a running server with no recovery in progress
- **THEN** the command retains its ordinary behavior and the server remains available

### Requirement: Console commands leave recovery state intact

A command that opens the internal database SHALL check the journal before initialization. It SHALL leave recorded operations and staged inputs unchanged whether it succeeds or fails. An absent journal permits normal initialization. If an existing journal cannot be read or decoded, the command SHALL exit nonzero with a journal error before initialization, migrations or key creation.

#### Scenario: The installation has no recovery journal

- **WHEN** an ordinary command finds no recovery journal
- **THEN** the command can initialize normally without creating a recovery operation

#### Scenario: The journal cannot be read or decoded

- **WHEN** a command finds an unreadable or malformed journal
- **THEN** it exits nonzero with a journal error before initialization, migrations, key creation or command execution
- **AND** it preserves the journal and staged inputs

### Requirement: Console commands refuse recorded unfinished publication

After argument validation and before initialization, migrations or command execution, a database-opening command SHALL read the journal. Publication is unfinished when the current operation has an accepted Apply, is publishing or is completed but awaiting cleanup. In any such case the command SHALL exit nonzero and direct the operator to start the server to finish recovery. Storage probes and healthchecks retain their existing behavior.

#### Scenario: Apply was accepted before publication started

- **WHEN** a command finds an accepted Apply still waiting for publication
- **THEN** it exits nonzero before initialization and directs the operator to start the server to finish recovery

#### Scenario: Publication is in progress

- **WHEN** a database-opening command reads a journal with publication in progress
- **THEN** it exits nonzero before application initialization, migrations or account and settings changes
- **AND** its diagnostic directs the operator to start the server to finish recovery

#### Scenario: A completed operation still needs cleanup

- **WHEN** the current operation is completed but cleanup has not finished
- **THEN** the command exits nonzero before initialization and directs the operator to start the server to finish recovery

#### Scenario: The new key is installed before completion is recorded

- **WHEN** publication is unfinished and the live key differs from the previously recorded key
- **THEN** the command reports unfinished publication and directs the operator to start the server without reporting a key mismatch

#### Scenario: Unaccepted preparation permits a command

- **WHEN** a command reads a journal containing only an unaccepted UI preparation and the published-key check passes
- **THEN** the command can initialize normally and leaves the operation and its staged archive and key unchanged
- **AND** the operator must still keep the command outside recovery

### Requirement: Console startup verifies the recorded published key

Only after the unfinished-publication check passes SHALL a database-opening command verify the live key against any recorded published key before initialization. A missing, unreadable or different key SHALL cause a nonzero exit with a key diagnostic. When no published key is recorded, this check SHALL permit ordinary initialization.

#### Scenario: Published key differs from the live key

- **WHEN** no publication is unfinished and the live key is missing, unreadable or differs from the recorded published key
- **THEN** it reports the key error before initialization, migrations or key creation

#### Scenario: No publication has recorded a key

- **WHEN** no published key is recorded and no unfinished publication prevents initialization
- **THEN** the command can initialize normally

### Requirement: The Desktop storage probe needs only a data directory

In Desktop mode `--test-storage` SHALL use the default profile or the directory selected by `--desktop-profile <directory>`. It SHALL NOT read `desktop.json` or the profile's `.env`, load database settings or require the UI or clients.

#### Scenario: Default profile

- **WHEN** an operator runs only `--test-storage` with a writable default profile and no settings
- **THEN** the command saves and deletes its probe file there and exits successfully.

#### Scenario: Empty profile

- **WHEN** an operator runs `--desktop-profile <directory> --test-storage` with a writable profile, no `desktop.json` and no running PostgreSQL
- **THEN** the command saves and deletes its file in that profile and succeeds without a database connection.

#### Scenario: Damaged settings

- **WHEN** the selected directory is writable but `desktop.json` is unreadable or malformed
- **THEN** `--test-storage` successfully writes and deletes a file without reading settings.

### Requirement: Account commands use the selected Desktop profile

After validating arguments, account and settings commands SHALL use the same database, master key and recovery journal as the backend. The current user's profile is the default. `--desktop-profile <directory>` selects another directory. Command priority, recovery checks and shutdown order SHALL stay unchanged. Commands SHALL ignore the profile's `.env`. Help SHALL require no profile.

#### Scenario: Explicit selection

- **WHEN** an administrator runs `--desktop-profile <directory> --list-admins` and the default profile has different administrators
- **THEN** the command lists only the selected installation's administrators and leaves the default profile unchanged.

#### Scenario: List administrators without application resources

- **WHEN** an administrator runs `--list-admins` with a valid default profile, no recovery in progress and no clients or UI
- **THEN** the command lists the installation's administrators and succeeds without opening a port or starting background jobs.

#### Scenario: Unreadable telemetry settings

- **WHEN** an administrator runs `--list-admins` with an otherwise valid profile and an unreadable `.env`
- **THEN** the command lists administrators and succeeds without a telemetry warning.

#### Scenario: Unfinished recovery

- **WHEN** a password reset targets a profile where Apply was accepted but database and key replacement is unfinished
- **THEN** the command fails before initialization, instructs the operator to start the server and leaves accounts, journal and key intact.

#### Scenario: Missing arguments

- **WHEN** an operator selects an unreadable profile and requests an authenticator reset without an email address
- **THEN** the command reports the missing email before loading the profile.

#### Scenario: Help request

- **WHEN** an operator requests help with an unreadable profile
- **THEN** help explains `--desktop-profile` and the program exits successfully.

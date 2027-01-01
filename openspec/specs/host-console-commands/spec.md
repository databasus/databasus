# host-console-commands Specification

## Purpose

Describes the console commands of the Databasus binary that the operator runs on the host or inside the container: which ones exist, what each does and does not do, so that access recovery and startup checks work the same way from version to version.

## Requirements

### Requirement: The binary offers a stable set of console commands

The Databasus binary SHALL accept these commands with these flags:

- the `healthcheck` subcommand checks that the running server answers the version request;
- `--test-storage` saves and deletes a probe file through local storage;
- `--new-password` with `--email` changes an account's password;
- `--create-user` requires `--email` and `--role` and accepts optional `--name` and `--password`;
- `--create-api-token` needs only `--email` to issue a personal token;
- `--disable-2fa` turns off the instance-wide requirement, but connected authenticator apps still require codes;
- `--reset-2fa` with `--email` removes one account's authenticator app and its recovery codes;
- `--list-admins` prints the addresses of all administrators.

The usage text SHALL explain both second-factor methods, both recovery commands and every command that takes `--email`. The `root-admin-account`, `personal-api-tokens`, `two-factor-authentication` and `authenticator-app` specs govern these actions. Existing command and flag names SHALL stay stable for documented examples and container startup. The binary in the image SHALL stay available as `/app/main`, as `./main` from the container's working directory and as `databasus` on `PATH`.

#### Scenario: Operator resets a password following the README

- **WHEN** the operator runs `docker exec -it databasus ./main --new-password=<password> --email=<address>` for an existing account
- **THEN** the command prints that the password was reset and exits with code 0
- **AND** the account signs in with the new password

#### Scenario: Operator creates an account

- **WHEN** the operator runs `docker exec -it databasus ./main --create-user --email=<address> --password=<password> --role=member` on an instance that already has an administrator, using an email address not yet registered
- **THEN** the command prints the result and exits with code 0
- **AND** the account signs in with that address and password

#### Scenario: A script obtains a token for the owner

- **WHEN** the operator runs `docker exec databasus databasus --create-api-token --email=ops@example.com` for an active account
- **THEN** the command exits with code 0 and stdout contains just the new `dbs_` token on one line

#### Scenario: Operator disables the second factor

- **WHEN** the operator runs `docker exec -it databasus ./main --disable-2fa` on an instance that requires a code at sign-in
- **THEN** the command prints the result and exits with code 0
- **AND** the next password sign-in of an account without an authenticator app needs no code

#### Scenario: Operator resets an account's authenticator app

- **WHEN** the operator runs `docker exec -it databasus ./main --reset-2fa --email=<address>` for an account with a connected authenticator app
- **THEN** the command prints the result and exits with code 0
- **AND** the account's next password sign-in no longer asks for a code from that app

#### Scenario: Operator looks up an administrator's address

- **WHEN** the operator runs `docker exec -it databasus ./main --list-admins`
- **THEN** the command prints the addresses of all administrators unmasked and exits with code 0

### Requirement: A console command does only its own work and exits

A console command SHALL perform its action and end the process. It SHALL NOT open an HTTP port and SHALL NOT start background work: backups, restores, health checks, cleanups and telemetry. On success the command SHALL exit with code 0. If the action fails, the command SHALL exit with a non-zero code, report the reason and SHALL NOT change any account, token or instance setting. Migrations the command applied before its action stay applied.

If writing the result to stdout fails after the action succeeds, the command SHALL exit nonzero and report the completed action and output failure on stderr without credentials.

The binary SHALL refuse before reading the connection string and before connecting to the internal database in these cases:

- `--create-user` is passed together with `--new-password`, even as `--new-password=`: the message explains that the new account's password goes in `--password`;
- `--create-user`, `--create-api-token`, `--new-password` or `--reset-2fa` is passed without `--email`.

The account creation command checks the values of `--password`, `--role` and `--name` as the `root-admin-account` spec requires, after connecting to the database, and on refusal also changes no account. When several command flags are passed, the binary SHALL run only the first command in the order `--test-storage`, `--list-admins`, `--create-user`, `--new-password`, `--disable-2fa`, `--reset-2fa`, `--create-api-token`, and the other command flags SHALL NOT run.

#### Scenario: The output file fills up after credential creation

- **WHEN** the command creates an account or token but cannot write its result to stdout
- **THEN** it exits nonzero and explains on stderr how to reset the password or delete the token without disclosing either credential

#### Scenario: Command inside a running container

- **WHEN** an operator opens a shell in a running container and runs a password reset there
- **THEN** the command finds this container's internal database, resets the password and exits with code 0
- **AND** the command's process opens no listening port and starts no backups, restores, health checks, cleanups or telemetry
- **AND** the running server answers 200 on `GET /api/v1/system/version` the whole time

#### Scenario: Password reset for an unknown address

- **WHEN** the operator runs a password reset with an address the instance does not have
- **THEN** the command exits with a non-zero code, reports the error and changes no account

#### Scenario: Password reset without an address

- **WHEN** the operator runs `--new-password=<password>` without `--email`, and the connection string is neither set nor published
- **THEN** the command exits with a non-zero code and says that the address goes in `--email`
- **AND** the output has no message about a missing connection string, because the command never got that far

#### Scenario: Authenticator reset without an address

- **WHEN** the operator runs `--reset-2fa` without `--email`, and the connection string is neither set nor published
- **THEN** the command exits with a non-zero code, says that the address goes in `--email` and changes no account
- **AND** the output has no message about a missing connection string, because the command never got that far

#### Scenario: Token request without an address

- **WHEN** the operator runs `--create-api-token` without `--email` or database settings
- **THEN** the command exits nonzero, identifies `--email` as required and prints no token

#### Scenario: Disable and reset passed together

- **WHEN** the operator runs `--disable-2fa --reset-2fa --email=<address>`
- **THEN** only the second factor requirement is switched off, and the account's authenticator app stays connected

#### Scenario: Empty reset password takes precedence over token issuance

- **WHEN** an operator supplies `--new-password= --create-api-token --email=ops@example.com`
- **THEN** the command rejects the empty password, leaves the account unchanged and issues no token

#### Scenario: Account creation with the password reset flag

- **WHEN** the operator runs `--create-user` together with `--new-password` with an empty or nonempty value
- **THEN** the command refuses before loading settings, explains that the password goes in `--password`, exits nonzero, changes no account and prints no password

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

Starting the program with `-h`, `-help` or `--help` SHALL print usage and exit with code 0 without reading settings or opening the internal database. An unknown flag SHALL print usage and exit with code 2. Help SHALL group commands by task, explain required and optional arguments, and give examples for each command and Docker.

#### Scenario: Help is requested

- **WHEN** an operator runs the program with `--help`, where the connection string is neither set nor published
- **THEN** the usage text is printed and the program exits with code 0
- **AND** the output has no message about a missing connection string

#### Scenario: Initial setup from help alone

- **WHEN** an operator consults help in a container
- **THEN** they can find examples for user creation with and without a password, token issuance, administrator listing, password reset, both second-factor commands, `healthcheck` and the storage probe
- **AND** help explains that `--create-user` always requires a role and the first account requires `--role=admin`
- **AND** help explains the default display name, automatic password generation and `--desktop-profile`

#### Scenario: An unknown flag

- **WHEN** an operator runs the program with a flag it does not know
- **THEN** the usage text is printed and the program exits with code 2

### Requirement: Database-opening console commands run outside recovery

Operators SHALL run console commands that open the internal database outside recovery. Commands SHALL skip the recovery journal and comparisons against its recorded key. Concurrent execution is unsupported. After an interrupted recovery, operators SHALL let server startup finish recovery before running a command. Mounted-file recovery targets SHALL defer account creation until recovery succeeds. Ordinary console commands beside a running server remain supported outside recovery.

#### Scenario: Command beside a running server outside recovery

- **WHEN** an operator runs a password reset beside a running server with no recovery in progress
- **THEN** the command retains its ordinary behavior and the server remains available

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

After validating arguments, account and settings commands SHALL use the same database and master key as the backend. The current user's profile is the default. `--desktop-profile <directory>` selects another directory. Command priority and shutdown order SHALL stay unchanged. Commands SHALL ignore the profile's `.env` except for `IS_DISABLE_ANONYMOUS_TELEMETRY` solely to control local usage flags. Help SHALL require no profile.

#### Scenario: Explicit selection

- **WHEN** an administrator runs `--desktop-profile <directory> --list-admins` and the default profile has different administrators
- **THEN** the command lists only the selected installation's administrators and leaves the default profile unchanged.

#### Scenario: List administrators without application resources

- **WHEN** an administrator runs `--list-admins` with a valid default profile, no recovery in progress and no clients or UI
- **THEN** the command lists the installation's administrators and succeeds without opening a port or starting background jobs.

#### Scenario: Unreadable telemetry settings

- **WHEN** an administrator runs `--list-admins` with an otherwise valid profile and an unreadable `.env`
- **THEN** the command lists administrators and succeeds without a telemetry warning.

#### Scenario: Console issues a personal token

- **WHEN** an operator issues a personal token through the console
- **THEN** the command records issuance locally only if both the process and profile allow reporting
- **AND** it silently skips collection if the setting cannot be determined and never starts or sends a report

#### Scenario: Unfinished recovery

- **WHEN** an operator needs to reset a password after an interrupted installation recovery
- **THEN** the operator starts Desktop to finish recovery before running the reset
- **AND** the command itself neither checks the recovery journal nor resumes the operation

#### Scenario: Missing arguments

- **WHEN** an operator selects an unreadable profile and requests an authenticator reset without an email address
- **THEN** the command reports the missing email before loading the profile.

#### Scenario: Help request

- **WHEN** an operator requests help with an unreadable profile
- **THEN** help explains `--desktop-profile` and the program exits successfully.

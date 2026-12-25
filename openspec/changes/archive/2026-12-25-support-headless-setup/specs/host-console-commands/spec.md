# Spec Delta

## MODIFIED Requirements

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

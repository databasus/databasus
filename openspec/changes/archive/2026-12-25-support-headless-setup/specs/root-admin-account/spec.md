# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Creating an account from the host stays at host trust level and prints no secret`
- TO: `### Requirement: Host-only account creation never prints a supplied password or password hash`

## MODIFIED Requirements

### Requirement: An operator can create an account from the host

An operator with shell access to the running instance SHALL be able to create an account by supplying a valid email address and a role, administrator or member. The password and display name SHALL be optional. Without a display name the account SHALL use the part of its address before the `@`.

The created account SHALL be active and accept its supplied or generated password at once without registration or invitation. The console password reset SHALL work as for any other account. Creation SHALL work even when open registration is disabled.

The command SHALL refuse an invalid address, a supplied password shorter than eight characters or a missing or invalid role, including on an empty instance.

On creation the confirmation SHALL show the saved display name, email and role, marking the bootstrap administrator as root. Every account the command creates SHALL be recorded in the audit log with its address and role, and the entry SHALL say that the account was created from the host console.

#### Scenario: The first administrator receives a generated password

- **WHEN** an operator runs `--create-user --email=ops@example.com --role=admin` on an instance with no accounts
- **THEN** the account named `ops` becomes the sole bootstrap administrator
- **AND** the output shows the name `ops`, email `ops@example.com`, administrator role, root status and generated password
- **AND** the owner can sign in with those credentials

#### Scenario: An operator supplies the owner's name and password

- **WHEN** the operator provides a valid email, name, password and `--role=admin` on an empty instance
- **THEN** the first administrator has that name and can sign in with the supplied password
- **AND** the confirmation shows the saved name, email, administrator role and root status without echoing the password

#### Scenario: Provisioning an administrator on an instance that already holds accounts

- **WHEN** an operator creates an account with the administrator role from the console on an instance that already holds accounts
- **THEN** the account holds the administrator role and is not the bootstrap administrator
- **AND** it signs in with the given address and password
- **AND** the audit log holds an entry naming its address and role and saying it was created from the host console

#### Scenario: Provisioning while open registration is off

- **WHEN** open registration is switched off and an operator creates a member account from the console
- **THEN** the account is created and signs in

#### Scenario: Rotating the password of a provisioned account

- **WHEN** an operator resets the password of an account created from the console, using the console password reset
- **THEN** the account signs in with the new password and is refused with the old one

#### Scenario: Omitting the display name

- **WHEN** an operator creates the account `ops@example.com` without a display name
- **THEN** the account's display name is `ops`

#### Scenario: Refusing invalid input

- **WHEN** an operator supplies an invalid address, a seven-character password, no role or an unsupported role such as `owner`
- **THEN** the command fails, says what is wrong, and no account is created

#### Scenario: An explicitly empty value is invalid

- **WHEN** an operator supplies `--password=` or `--role=` with an otherwise valid first-account command
- **THEN** the command fails, identifies the invalid argument, creates no account and prints no generated password

### Requirement: Host-only account creation never prints a supplied password or password hash

Creating an account without registration SHALL be available only to a caller who can already execute commands inside the running instance, the same trust level the console password reset requires. The instance SHALL NOT expose it over the network.

The command SHALL never print a supplied password or any password hash. The only password it SHALL display is the one generated for a newly created account, under the one-time disclosure rule below.

#### Scenario: Reading the command's output

- **WHEN** an operator creates an account with a supplied password, runs the same command again, and runs it once more with input it refuses
- **THEN** none of the three outputs and no log line contains the password or a password hash

## ADDED Requirements

### Requirement: A generated account password is disclosed only on creation

When the operator omits `--password` for a new account, the console SHALL generate a secure random 24-character password with lower and upper case letters, digits and special characters. It SHALL reveal the password once on success. A refusal or unchanged account SHALL yield no password. Passwords and hashes SHALL stay out of logs, audit events and telemetry.

#### Scenario: A member receives a generated password

- **WHEN** an operator creates a member without a password on an instance with a root administrator
- **THEN** the password printed at creation works for that member and the audit log records creation without credentials

#### Scenario: A deployment repeats an explicit role

- **WHEN** an operator repeats creation without a password for the same active password-bearing user and matching explicit role
- **THEN** the command reports success without generating, revealing or changing a password
- **AND** the original credentials and sessions still work

### Requirement: The host setup guide covers access without the UI

The published password guide SHALL explain in every supported language how to create the first owner with `--role=admin`, specify a role for every user, supply an optional password and issue a token by an active user's email in Docker. It SHALL describe one-time output and token deletion in the user's profile.

#### Scenario: An operator sets up a container from a script

- **WHEN** the operator consults the account creation instructions
- **THEN** they find both commands and learn that omitting `-t` sends only the token to stdout during issuance

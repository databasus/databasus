# Spec Delta

## MODIFIED Requirements

### Requirement: A saved database is returned without its secrets

Creating a database SHALL answer `201` with the database as it was saved: its ID, workspace, name, type, settings, notifier IDs, last backup time, last backup error and health status. Reading a database, listing databases, creating, changing and copying one SHALL never return a secret, neither in clear text nor encrypted. The secrets are the connection password, the TLS client key, and the SSH tunnel's password, private key and private key passphrase. For a SQLite database, the secrets SHALL be the password, the private key and the passphrase of its SSH connection, and the file path SHALL be returned as it was saved. For a Files database, the secrets SHALL be the password, the private key and the passphrase of its SSH connection, and the paths and exclusion patterns SHALL be returned as they were saved, in their order. Every other setting SHALL be returned as it was saved, the TLS client certificate and root certificate in clear text.

#### Scenario: Creating a PostgreSQL database

- **WHEN** a member of a workspace creates a PostgreSQL database with a host, a port, a user name, a password and a TLS client key
- **THEN** the response is `201` with the database's ID, name, type, host, port, user name and detected version, and the body contains neither the password nor the key in any form

#### Scenario: Listing databases with an SSH tunnel

- **WHEN** a member lists the databases of a workspace that has a MySQL database behind an SSH tunnel with a private key
- **THEN** the list shows the database with its host, port, user name and tunnel host, and without the password and the private key

#### Scenario: Reading a SQLite database

- **WHEN** a member reads a SQLite database saved with sign-in by a private key with a passphrase
- **THEN** the response contains the SSH host, port, user name, sign-in method and file path, and contains neither the key nor the passphrase in any form

#### Scenario: Reading a Files database

- **WHEN** a member reads a Files database saved with sign-in by a password, the paths `/srv/app` and `/etc/nginx` and the exclusion patterns `*.log` and `node_modules`
- **THEN** the response contains the SSH host, port, user name, sign-in method, both paths and both patterns in their saved order, and does not contain the password in any form

#### Scenario: Reading a Files database with key sign-in

- **WHEN** a member reads a Files database saved with sign-in by a private key with a passphrase
- **THEN** the response contains the sign-in method and the paths, and contains neither the key nor the passphrase in any form

### Requirement: A limited user can be created for a database

For a logical PostgreSQL, MySQL, MariaDB or MongoDB database, checking SHALL report whether the connecting user has more privileges than a backup needs, and which ones. Creating SHALL add a read-only user with a generated name and password and answer `201` with both. For a physical PostgreSQL database, both SHALL do the same for a replication-only user, and the answer SHALL say whether that user may force a WAL segment switch. The generated password SHALL be returned only in that answer. SQLite and Files databases have no database users, so for them checking SHALL answer `200` with `isAdvisable: false` and an empty `privileges` list, and creating SHALL get `400` with `code` `invalid_request`; neither SHALL connect to the server.

#### Scenario: Creating a read-only user

- **WHEN** a member creates a limited user with the settings of a MySQL database whose user may write
- **THEN** the response is `201` with a new user name and password, and that user can read the database and cannot write to it

#### Scenario: A name already taken on the server

- **WHEN** the first generated user name already exists on the server
- **THEN** the backend generates another name, and the response is `201` with the new user

#### Scenario: A limited user for SQLite

- **WHEN** a member checks whether a limited user is advisable for a SQLite database and then tries to create one
- **THEN** the check answers `200` with `isAdvisable: false` and an empty `privileges` list, creating gets `400` with `code` `invalid_request`, and neither request opens an SSH connection

#### Scenario: A limited user for a Files database

- **WHEN** a member checks whether a limited user is advisable for a Files database and then tries to create one
- **THEN** the check answers `200` with `isAdvisable: false` and an empty `privileges` list, creating gets `400` with `code` `invalid_request`, and neither request opens an SSH connection

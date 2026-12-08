# Spec Delta

## MODIFIED Requirements

### Requirement: Only a user who may change databases sends stored secrets elsewhere

Testing unsaved settings, checking whether a limited user is advisable, creating a limited user, and checking and setting the slot WAL limit SHALL require the right to change the workspace's content. Each of them connects to the host in the request and, with a saved database named, uses that database's stored secrets, unless the request changes the database's resource address as the `secret-handling` spec describes. A viewer SHALL get `403` with `code` `permission_denied` from each of them, and no connection SHALL be attempted.

#### Scenario: A viewer points a saved database at another host

- **WHEN** a viewer of a workspace checks whether a limited user is advisable, names a saved database, and sends a host of their own without the password
- **THEN** the response is `403` with `code` `permission_denied`, and no connection is made to that host

#### Scenario: A viewer tests unsaved settings

- **WHEN** a viewer of a workspace tests unsaved settings
- **THEN** the response is `403` with `code` `permission_denied`

#### Scenario: A member checks a limited user at another host

- **WHEN** a member of a workspace checks whether a limited user is advisable, names a saved database, and sends another host without the password
- **THEN** the response is `400` with `code` `invalid_request`, and no connection is made to that host

#### Scenario: A member creates a limited user at another host

- **WHEN** a member of a workspace creates a limited user, names a saved database, and sends another host without the password
- **THEN** the response is `400` with `code` `invalid_request`, and no connection is made to that host

#### Scenario: A member checks or sets the slot WAL limit at another host

- **WHEN** a member of a workspace checks or sets the slot WAL limit, names a saved database, and sends another host without the password
- **THEN** the response is `400` with `code` `invalid_request`, and no connection is made to that host

# Spec Delta

## MODIFIED Requirements

### Requirement: Only users who can view the database can read its WAL stream statistics

The WAL stream statistics of a database and the current values of its WAL stream SHALL be returned only to a user authenticated under `api-http-server` who can view that database. A user who is neither a member of the database's workspace nor an instance admin SHALL get `404` with `code` `not_found`, the same answer as for a database that does not exist. An unauthenticated request SHALL get `401` with `code` `unauthenticated`. The statistics and the current values SHALL contain no connection details, credentials, error messages from the source or WAL contents.

#### Scenario: Member of the database's workspace

- **WHEN** a member of the workspace that owns the database requests its statistics and its current values
- **THEN** both are returned

#### Scenario: User from another workspace

- **WHEN** a user without access to the database's workspace requests its statistics or its current values
- **THEN** the response is `404` with `code` `not_found`
- **AND** no statistics or values are returned

#### Scenario: Unauthenticated request

- **WHEN** a request without valid authentication asks for statistics or current values
- **THEN** the response is `401` with `code` `unauthenticated`

#### Scenario: Nonexistent database

- **WHEN** an authenticated user requests statistics or current values for a database ID that does not exist
- **THEN** the response is `404` with `code` `not_found`
- **AND** no statistics or values are returned

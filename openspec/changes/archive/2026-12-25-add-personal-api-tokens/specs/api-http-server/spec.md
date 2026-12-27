# Spec Delta

## MODIFIED Requirements

### Requirement: Contract operations enforce their access mark

Every user API operation SHALL enforce its access mark before its handler runs. Public operations SHALL run without a user identity. Unmarked and admin operations SHALL require a valid session cookie or personal Bearer token, otherwise returning `401 unauthenticated`. Admin operations SHALL also require the instance admin role, otherwise returning `403 permission_denied`. The separate verification-agent API SHALL keep its own token authentication without user access marks.

#### Scenario: Signed-in operation without a session

- **WHEN** a client calls a contract operation without an access mark and sends neither credential
- **THEN** the response is `401` with `code` `unauthenticated`, and the operation does not run

#### Scenario: Token of a deactivated user

- **WHEN** a client calls a contract operation without an access mark with a session cookie of a user who has since been deactivated
- **THEN** the response is `401` with `code` `unauthenticated`

#### Scenario: Token issued before a password change

- **GIVEN** the token belongs to a browser session

- **WHEN** a client calls a contract operation without an access mark with a session cookie issued before the user's password was changed
- **THEN** the response is `401` with `code` `unauthenticated`

#### Scenario: A valid token in the Authorization header

- **GIVEN** the token is valid only as a browser session cookie

- **WHEN** a client sends the token of a live session as `Authorization: Bearer <token>` and no session cookie to a protected operation
- **THEN** the response is `401` with `code` `unauthenticated`, and the operation does not run

#### Scenario: A user who is not an instance admin calls an admin operation

- **WHEN** a signed-in user who is not an instance admin calls a contract operation marked admin
- **THEN** the response is `403` with `code` `permission_denied`, and the operation does not run

#### Scenario: Public operation without a session

- **WHEN** a client calls a contract operation marked public without a session cookie
- **THEN** the operation runs

#### Scenario: An agent's token on a user operation

- **WHEN** a client calls a user API operation without an access mark with a verification agent's token
- **THEN** the response is `401` with `code` `unauthenticated`, and the operation does not run

#### Scenario: A missing, ended or unknown session

- **WHEN** the cookie names no live session or its owner no longer exists
- **THEN** authentication fails with `401 unauthenticated`

### Requirement: Signed-in users can read the instance data-volume usage

`GET /api/v1/system/disk-usages` SHALL return 200 with total, used and free space in bytes for the volume holding the instance data. It SHALL accept ordinary users and admins authenticated by session or personal token. Without either it SHALL answer 401 `unauthenticated`. An inspection failure SHALL return a 500 `Problem` with code `internal` and no internal details. The interface's disk summary SHALL use these values. The removed `/api/v1/disk/usage` route SHALL keep the standard unknown-API-path 404 response.

#### Scenario: An ordinary user reads disk usage

- **WHEN** an ordinary signed-in user requests data-volume usage
- **THEN** the response is 200 with `totalSpaceBytes`, `usedSpaceBytes` and `freeSpaceBytes`
- **AND** the interface displays its disk summary using those values

#### Scenario: A client has no session

- **WHEN** a client without a valid session or personal token requests data-volume usage
- **THEN** the response is 401 with code `unauthenticated`

#### Scenario: The old route is called

- **WHEN** a client requests `/api/v1/disk/usage`
- **THEN** the response is 404 with code `not_found`

## ADDED Requirements

### Requirement: A request carries only one user credential

At the user API access check, a request carrying both the `databasus_session` cookie and a Bearer authorization header SHALL fail with `400 invalid_request` before either credential is used. This SHALL apply even to public operations and when a credential is invalid. The existing cross-origin check SHALL still run first.

#### Scenario: A valid cookie and an invalid Bearer token

- **WHEN** the request carries both credentials
- **THEN** the server returns `400 invalid_request` without running the operation or renewing the cookie

#### Scenario: Both credentials identify the same user

- **WHEN** a user sends a valid cookie and a valid Bearer token together
- **THEN** the server rejects the request even if both belong to that user

### Requirement: Personal tokens and browser sessions remain separate

The user API SHALL accept a personal token only as `Authorization: Bearer <token>` and a browser session only in `databasus_session`. A personal token SHALL NOT establish or renew a browser session or authenticate a verification agent. A malformed or unknown Bearer token alone SHALL fail with `401 unauthenticated` on protected operations.

#### Scenario: Calling from a script

- **WHEN** a script lists workspaces using a valid personal Bearer token
- **THEN** it sees the owner's workspaces without acquiring a cookie or appearing among signed-in devices

#### Scenario: A script manages the owner's browser sessions

- **GIVEN** the owner has two active browser sessions and a script uses only a valid personal Bearer token
- **WHEN** the script calls `GET /sessions`
- **THEN** both sessions are listed with `isCurrent: false`
- **WHEN** the script calls `POST /sign-outs`
- **THEN** it receives `401 unauthenticated` because it has no current session, and both sessions and the token still work
- **WHEN** the script calls `DELETE /sessions` with the same token
- **THEN** it receives `204`, both browser cookies stop working and the token can still list sessions, now empty

#### Scenario: Using a personal token in the wrong place

- **WHEN** a caller uses a personal token as a session cookie or as verification-agent credentials
- **THEN** authentication fails

# Spec Delta

## MODIFIED Requirements

### Requirement: Contract operations enforce their access mark

Every operation in the user API contract SHALL be checked against its access mark before its handler runs. An operation marked public SHALL run without a session. An operation without a mark SHALL require a valid session, and a request without one SHALL get `401` with `code` `unauthenticated`. An operation marked admin SHALL also require the instance admin role, and a signed-in user without it SHALL get `403` with `code` `permission_denied`. A request carries a session only in the `databasus_session` cookie; an `Authorization` header SHALL NOT authenticate a user. A session is invalid when its token names no stored session, when the session has ended, or when its user no longer exists or is not active. Operations of the agent API contract carry no access mark and accept no session: they authenticate the verification agent by its token, as the `backup-verification` capability requires.

#### Scenario: Signed-in operation without a session

- **WHEN** a client calls a contract operation without an access mark and sends no session cookie
- **THEN** the response is `401` with `code` `unauthenticated`, and the operation does not run

#### Scenario: Token of a deactivated user

- **WHEN** a client calls a contract operation without an access mark with a session cookie of a user who has since been deactivated
- **THEN** the response is `401` with `code` `unauthenticated`

#### Scenario: Token issued before a password change

- **WHEN** a client calls a contract operation without an access mark with a session cookie issued before the user's password was changed
- **THEN** the response is `401` with `code` `unauthenticated`

#### Scenario: A valid token in the Authorization header

- **WHEN** a client sends the token of a live session as `Authorization: Bearer <token>` and no session cookie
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

## ADDED Requirements

### Requirement: Changing requests to the user API come from the application's own page

A `POST`, `PUT`, `PATCH` or `DELETE` to the user API SHALL be refused with `403` and `code` `permission_denied` before its access mark is checked when `Sec-Fetch-Site` is present with a value other than `same-origin` or `none`, or, without `Sec-Fetch-Site`, when the host of `Origin` differs from the request's `Host`. The rule SHALL cover public operations. Reads and the agent API SHALL NOT be checked.

#### Scenario: A request from another site

- **WHEN** a browser sends a changing request with `Sec-Fetch-Site: cross-site` and a valid session cookie
- **THEN** the response is `403` with `code` `permission_denied`, and the operation does not run

#### Scenario: A sign-in from another site

- **WHEN** a page on another site submits a sign-in with correct credentials and `Sec-Fetch-Site: cross-site`
- **THEN** the response is `403` with `code` `permission_denied` and sets no session cookie

#### Scenario: A sibling site on the same parent domain

- **WHEN** a changing request carries `Sec-Fetch-Site: same-site`
- **THEN** the response is `403` with `code` `permission_denied`

#### Scenario: A request the user started directly

- **WHEN** a changing request carries `Sec-Fetch-Site: none`
- **THEN** the request reaches its access check as usual

#### Scenario: An older browser without Sec-Fetch-Site

- **WHEN** a changing request has no `Sec-Fetch-Site` and an `Origin` whose host differs from the request's `Host`
- **THEN** the response is `403` with `code` `permission_denied`

#### Scenario: The application's own page

- **WHEN** the application's page sends a changing request with `Sec-Fetch-Site: same-origin`
- **THEN** the request reaches its access check as usual

#### Scenario: A request that no browser sent

- **WHEN** a changing request carries neither `Sec-Fetch-Site` nor `Origin`
- **THEN** the request reaches its access check as usual

#### Scenario: A read from another site

- **WHEN** a `GET` to the user API carries `Sec-Fetch-Site: cross-site`
- **THEN** the request reaches its access check as usual

#### Scenario: The verification agent

- **WHEN** the verification agent sends a changing request to the agent API without `Origin`
- **THEN** the request is authenticated by the agent's token as before

# api-http-server Specification

## Purpose
Defines how the backend's HTTP server answers a path it does not know and which connection limits protect it, without cutting off long backup downloads.

## Requirements

### Requirement: An unknown API path returns 404

A request to a path under `/api/` that matches no API route SHALL get the status `404` with the content type `application/problem+json` and a `Problem` body whose `code` is `not_found`. It SHALL NOT get the frontend page. A request to any other unknown path SHALL keep getting the frontend page, so the frontend's own routes keep working on a page reload.

#### Scenario: Mistyped API path

- **WHEN** a client sends `GET /api/v1/no-such-route`
- **THEN** the response status is `404`
- **AND** the content type is `application/problem+json` and the body's `code` is `not_found`

#### Scenario: A script calls a user API path removed in a new release

- **WHEN** a script requests a path that the installed release removed from the user API
- **THEN** the server returns `404 not_found` without forwarding the request to a replacement operation

#### Scenario: Frontend route on reload

- **WHEN** a browser requests the frontend route `/auth/callback`
- **THEN** the response is the frontend page with the status `200`

### Requirement: Slow and idle connections are closed

The HTTP server SHALL close a connection whose client has not finished sending the request headers within 10 seconds. It SHALL close a keep-alive connection that stays idle for more than 120 seconds. These limits are a security measure: a client that opens many connections and sends headers slowly SHALL NOT hold server resources indefinitely.

#### Scenario: Headers sent too slowly

- **WHEN** a client opens a connection and does not finish its request headers within 10 seconds
- **THEN** the server closes the connection

#### Scenario: Idle keep-alive connection

- **WHEN** a keep-alive connection carries no request for more than 120 seconds
- **THEN** the server closes the connection

### Requirement: Long responses are not cut by a server deadline

The HTTP server SHALL NOT end a response because a fixed time has passed since the request arrived. A backup download or any other long response SHALL run until it completes, the client disconnects or the application shuts down.

#### Scenario: Large backup download

- **WHEN** a user downloads a backup whose transfer takes longer than 130 seconds
- **THEN** the download completes

### Requirement: Legacy Swagger paths remain unavailable

The application SHALL NOT serve Swagger UI or its legacy generated description in production or development. Requests to their former paths SHALL return the same `404` `Problem` with `code` `not_found` as any unknown path under `/api/`.

#### Scenario: Documentation requested on an installed instance

- **WHEN** a client requests `GET /api/v1/docs/swagger/index.html` from the application with `ENV_MODE=production`
- **THEN** the response status is `404`, the content type is `application/problem+json` and the body's `code` is `not_found`

#### Scenario: API description requested on an installed instance

- **WHEN** a client requests `GET /api/v1/docs/swagger/doc.json` from the application with `ENV_MODE=production`
- **THEN** the response status is `404`, the content type is `application/problem+json` and the body's `code` is `not_found`

#### Scenario: Documentation requested during local development

- **WHEN** a developer opens `/api/v1/docs/swagger/index.html` on the application with `ENV_MODE=development`
- **THEN** the response status is `404`, the content type is `application/problem+json` and the body's `code` is `not_found`

### Requirement: Contract operations answer errors as Problem

Every error response of an operation described in the API contract SHALL have the content type `application/problem+json` and a body with the fields `type`, `title`, `status`, `detail` and a `code` that the contract's list of codes contains. The `status` field SHALL equal the HTTP status. A request the operation cannot decode SHALL get `400` with `code` `invalid_request`.

#### Scenario: A request breaks the contract

- **WHEN** a client sends a request a contract operation cannot decode, such as a malformed parameter
- **THEN** the response is `400` with the content type `application/problem+json` and `code` `invalid_request`

### Requirement: An internal error reveals no internal details

When a contract operation fails for a reason the client did not cause, the response SHALL be `500` with `code` `internal` and a fixed `detail` that is the same for every such failure. The text of the internal error, stack traces, SQL, file paths and secrets SHALL NOT appear in the response. The internal error SHALL be logged with the request's `request_id`, so an operator can find it from the response's `X-Request-Id`.

#### Scenario: A handler fails with a database error

- **WHEN** a contract operation fails because the database returned an error that names a table and a value
- **THEN** the client gets `500` with `code` `internal` and a `detail` that names neither
- **AND** the log holds the error under the same `request_id` as the response's `X-Request-Id`

### Requirement: A contract route without an operation answers 500

A route mounted among the API operations whose method and path neither contract describes SHALL answer `500` with code `internal` without running its handler. The log SHALL name the method and path. No API controller SHALL bypass the contract or access checks. Only `GET /api/docs`, `GET /api/docs/scalar.js` and `GET /api/docs/openapi.yaml` are published separately under `/api/`. Unknown API paths SHALL keep returning `404`.

#### Scenario: An operation is mounted but missing from the contract

- **WHEN** an API route is mounted for a method and path neither contract describes, and a client calls it
- **THEN** the response is 500 with code `internal`, the handler does not run and the log names the method and path

#### Scenario: A caller guesses another document

- **WHEN** a caller requests `GET /api/docs/agent.yaml`
- **THEN** the server returns `404 not_found` without publishing another document

### Requirement: The version operation keeps its path and body

`GET /api/v1/system/version` SHALL answer 200 with the content type `application/json` and the body `{"version": "<version>"}`, where the version is the one the running Databasus reports. It SHALL require no session or token. Its path and the `version` field SHALL NOT change in any release, because installed verification agents update themselves through it. Answering this operation SHALL NOT depend on disk inspection, internal-database connectivity, client tool checks, verification-agent heartbeats or periodic task health.

#### Scenario: An agent asks for the version without a token

- **WHEN** a client without a session calls `GET /api/v1/system/version`
- **THEN** the response is 200 and its JSON body has the field `version` with the running version

#### Scenario: Deep health fails while the server serves requests

- **WHEN** a dependency health check fails but the HTTP server can serve requests
- **THEN** the version operation still returns 200 with the running version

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

### Requirement: Installed agents can download the current binary without credentials

`GET /api/v1/system/verification-agent` SHALL require no token or session and SHALL retain that path and the `arch` query parameter across releases. `arch` SHALL be required and SHALL accept only `amd64` or `arm64`. An available binary SHALL be streamed as `application/octet-stream` with `Content-Disposition: attachment; filename=databasus-verification-agent` and `X-Databasus-Version` containing the running version. A missing or unsupported architecture SHALL get 400 with code `invalid_request`; an unavailable binary SHALL get 404 with code `not_found`. Downloading a binary SHALL NOT depend on a successful heartbeat.

#### Scenario: An installed agent downloads its architecture

- **WHEN** a client without credentials requests a binary for a supported architecture that is available
- **THEN** the response is 200 with the requested architecture's binary and the declared download and version headers

#### Scenario: The architecture is missing or invalid

- **WHEN** the query omits `arch` or supplies an architecture other than the two supported values
- **THEN** the response is 400 with code `invalid_request` and no binary body

#### Scenario: The binary is unavailable

- **WHEN** a supported architecture's binary is unavailable
- **THEN** the response is 404 with code `not_found`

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

### Requirement: Binary downloads bypass HTTP gzip

Databasus SHALL NOT apply HTTP gzip to the response of any operation in the user or the verification-agent API contract whose successful response the contract describes as binary, that is, as neither JSON nor text. This SHALL hold when a client sends `Accept-Encoding: gzip`, and it SHALL hold for an operation added to a contract later. Successful binary responses SHALL have no `Content-Encoding` header and SHALL deliver exactly the same bytes as a request with `Accept-Encoding: identity`, whatever those bytes contain, including the byte sequence that opens a gzip stream. Backup files and restore-set artifacts SHALL retain their existing compression formats after decryption. A successful verification-agent binary download SHALL retain its exact `Content-Length` and declared download and version headers. A physical restore set SHALL stream without requiring its complete length in advance.

#### Scenario: Logical backup requested with gzip accepted

- **WHEN** a client with a valid download token requests a logical backup file with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the decrypted backup file in its existing compression format

#### Scenario: Physical restore set requested with gzip accepted

- **WHEN** a client with a valid restore token requests a physical restore set with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the restore-set tar archive with the expected artifacts and integrity manifest

#### Scenario: Verification-agent binary requested with gzip accepted

- **WHEN** a client requests an available verification-agent binary for a supported architecture with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the binary for that architecture, its `Content-Length` equals the delivered byte count and its declared download and version headers are present

#### Scenario: Verification backup stream of a file that starts like gzip

- **WHEN** a verification agent that owns a running verification reads its backup stream with `Accept-Encoding: gzip`, and the stored backup file starts with the bytes `0x1f 0x8b`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body equals the stored backup file byte for byte

#### Scenario: Databasus backup copy requested with gzip accepted

- **WHEN** a client with a valid download token requests the encrypted file of a Databasus backup copy with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the stored encrypted file

#### Scenario: Master key requested with gzip accepted

- **WHEN** a client with a valid master key download token requests the master key with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is exactly the bytes of the installed master key

#### Scenario: A binary operation added to a contract later

- **WHEN** a contract declares an operation whose successful response has a binary media type that no existing operation uses, such as `application/zip`, at a path with parameters, and a client requests that path with `Accept-Encoding: gzip`, with or without a query string
- **THEN** the response has no `Content-Encoding` header and contains the original bytes
- **AND** a neighboring JSON operation and an operation that answers only `204` keep their compression negotiation

### Requirement: Other responses retain compression negotiation

JSON responses and eligible text static assets SHALL remain gzip-compressed when the client sends `Accept-Encoding: gzip`. This includes text responses of contract operations, such as a downloadable shell script. Such a response SHALL declare `Content-Encoding: gzip` and `Vary: Accept-Encoding`, and decompress to the original response content. A request with `Accept-Encoding: identity` SHALL receive a response without HTTP gzip. The existing static-asset exclusions for `.png`, `.gif`, `.jpeg`, `.jpg`, `.ico`, `.svg`, `.pdf` and `.mp4` SHALL remain excluded even when the client accepts gzip. Excluding binary operations SHALL NOT exclude neighboring JSON operations.

#### Scenario: JSON requested with gzip accepted

- **WHEN** a client requests a JSON response with `Accept-Encoding: gzip`
- **THEN** the response declares gzip encoding and varies by `Accept-Encoding`
- **AND** decompressing the body yields the original JSON content

#### Scenario: Text response of a contract operation requested with gzip accepted

- **WHEN** a client requests the physical recovery script with `Accept-Encoding: gzip`
- **THEN** the response declares gzip encoding and varies by `Accept-Encoding`
- **AND** decompressing the body yields the original script

#### Scenario: Eligible static asset requested with gzip accepted

- **WHEN** a client requests an eligible JavaScript or CSS static asset with `Accept-Encoding: gzip`
- **THEN** the response declares gzip encoding and decompresses to the original asset

#### Scenario: Client requests identity encoding

- **WHEN** a client requests a JSON response or text static asset with `Accept-Encoding: identity`
- **THEN** the response has no `Content-Encoding` header and contains the original content

#### Scenario: Excluded static asset requested with gzip accepted

- **WHEN** a client requests a static asset with one of the excluded extensions and sends `Accept-Encoding: gzip`
- **THEN** the response has no `Content-Encoding` header and contains the original asset bytes

#### Scenario: Neighboring JSON operation requested with gzip accepted

- **WHEN** a client requests the logical backup list or the server version with `Accept-Encoding: gzip`
- **THEN** the response is gzip-compressed JSON rather than being excluded with the binary operations

### Requirement: Request execution retains its own cancellation and metadata

Execution of every user and verification-agent API request SHALL use that request's own cancellation signal, deadline and metadata. Reusing transport resources for a subsequent request SHALL NOT replace the metadata or cancellation observed by work still completing for an earlier request. This SHALL apply to system operations as well as module operations, without introducing a fixed response deadline.

#### Scenario: Transport resources are reused for another request

- **WHEN** an API request captures its execution context and the transport subsequently reuses its request-processing resources for another request
- **THEN** the captured context still identifies the first request
- **AND** cancellation of the second request does not cancel the first request's captured context

#### Scenario: Request cancellation reaches execution

- **WHEN** a request is cancelled while its operation is running
- **THEN** work using the request's execution context observes that cancellation
- **AND** any deadline and request identifier supplied for that request remain available to the operation

#### Scenario: Verification-agent request retains its metadata

- **WHEN** an authenticated verification agent calls an operation and another request subsequently uses the same transport resources
- **THEN** the earlier operation retains its own request metadata and cancellation signal

### Requirement: Authenticated identity belongs to the current request

An operation that requires an authenticated user SHALL act only as the user authenticated for its current request. It SHALL NOT obtain an identity from an earlier or later request through reused transport state. A missing identity SHALL NOT cause the operation to run with an empty or another request's identity. Existing session rejection and workspace authorization responses SHALL remain unchanged.

#### Scenario: Requests authenticate as different users

- **WHEN** two requests authenticate as different users and their transport resources are reused
- **THEN** each operation receives only its own authenticated identity
- **AND** neither request can acquire the other's workspace access through that reuse

#### Scenario: A request has no valid session

- **WHEN** a client without a valid session calls an operation requiring one
- **THEN** the response remains 401 with code `unauthenticated`
- **AND** the operation does not run as another user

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

### Requirement: Anyone can read the installed user API contract

In production and development, `GET /api/docs/openapi.yaml` SHALL return `200` with media type `application/yaml` and the running build's complete user OpenAPI document without requiring a session or token. The document SHALL contain no instance data, credentials or verification-agent contract. The rule rejecting a session cookie and a Bearer credential together SHALL still apply.

#### Scenario: An agent discovers the API before signing in

- **WHEN** an agent requests `GET /api/docs/openapi.yaml` without credentials in either mode
- **THEN** the response is `200` with the user contract as YAML and the API base URL `/api/v1`
- **AND** the response sets no session cookie

#### Scenario: The caller sends conflicting credentials

- **WHEN** a request for the page, script or YAML carries both a session cookie and a Bearer credential
- **THEN** the server returns `400 invalid_request` without using either credential

### Requirement: Interactive user API reference

In both modes `GET /api/docs` SHALL serve a public HTML page that renders the installed user contract using only local resources. It SHALL provide search, schemas, curl examples and interactive requests. Requests SHALL use the existing API access checks.

#### Scenario: Exploring the installed API

- **WHEN** a visitor opens `/api/docs` before signing in
- **THEN** the browser loads `/api/docs/scalar.js` and `/api/docs/openapi.yaml` from the same instance
- **AND** the visitor can inspect a curl example and send a request to `/api/v1/system/health`

### Requirement: The running release supplies its own backup skill

In development and production, `GET /SKILL.MD` SHALL serve the build's handwritten English Agent Skill with status 200 and `text/markdown; charset=utf-8`. The skill SHALL be available on GitHub, have its own name and description, briefly recap the website's installation and access instructions and use the installed `/api/docs/openapi.yaml` for exact operations. It SHALL include working `curl` examples for the user API.

#### Scenario: An agent starts with the instance

- **WHEN** an agent reads the instance skill without visiting the website
- **THEN** it finds the always-on server recommendation, Compose persistence and restart guidance, Desktop fallback, initial administrator and token commands and examples using `/api/v1` with a Bearer token placeholder
- **AND** it can use that release's instructions even if the website describes a newer release

### Requirement: Public instructions contain no installation data

The instance SHALL serve the same skill without authentication or session renewal to every reader. It SHALL contain no runtime data or credentials. The existing refusal of mixed session and Bearer credentials SHALL apply.

#### Scenario: Anonymous request

- **WHEN** a caller requests the skill without credentials
- **THEN** the response contains the published document without a session cookie

#### Scenario: Conflicting credentials

- **WHEN** the request carries both credential types
- **THEN** the response is `400 invalid_request`

### Requirement: The installation recap covers new and existing accounts

The instance skill SHALL tell the agent to create the first account and immediately issue a personal token. It SHALL remind the user to change the generated password after sign-in.

#### Scenario: An agent deploys a new VPS from the recap

- **WHEN** an agent follows the instance guide to start a fresh server
- **THEN** the agent starts Compose once and creates the intended account as soon as the server is ready
- **AND** the agent immediately issues a token for the newly created first account
- **AND** after issuing the token, the guide identifies the sign-in, skill, documentation, OpenAPI and API addresses

#### Scenario: Access for an existing account

- **WHEN** the user returns to an existing account
- **THEN** the guide directs the agent to reuse a configured MCP connection or look up a personal token for the exact Databasus origin before making authenticated requests
- **AND** if the token is missing or rejected with `401`, the agent gives the user a clickable link to that origin's `/profile?get-token` and asks them to paste the token into chat

#### Scenario: The user supplies a personal token in chat

- **WHEN** the user supplies a token for the requested origin
- **THEN** the guide directs the agent to save one `<origin> - <token>` line per origin in `~/.databasus/tokens` on Linux and macOS or `%USERPROFILE%\.databasus\tokens` on Windows, preserving other origins
- **AND** the agent restricts access to the current user and confirms the location in chat without repeating the token
- **AND** if private storage is unavailable, the agent explains that the connection lasts only for this session

### Requirement: A short path to the first backup

The skill SHALL tell the agent to ask only for essentials and get approval for a simple plan. For PostgreSQL it SHALL recommend daily encrypted logical backups with GFS retention for 7 days, 4 weeks, 12 months and 1 year. On Server, the agent may mention physical backups but SHALL select them only on request. On Desktop, it SHALL offer only logical backups. The guide SHALL cover connecting the database, choosing storage, saving the schedule and running the first backup to completion.

#### Scenario: PostgreSQL on Desktop

- **WHEN** the owner uses Desktop
- **THEN** the guide recommends logical backups and omits the offer to switch to physical backups

#### Scenario: Back up PostgreSQL to S3

- **WHEN** the user names S3 and leaves the other choices to the agent
- **THEN** the guide gives one short proposal without asking for recovery metrics and reports success only after the backup completes
- **AND** it leaves notifications, health checks, copy audits and test restores out of the default flow
- **AND** it briefly mentions a second provider as an option without making it a prerequisite

#### Scenario: Monitoring or recovery is requested later

- **WHEN** the user asks about missed backups, recovery points or the last successful restore
- **THEN** the guide briefly points to the relevant installed API operations and distinguishes backup completion, a restore check and an actual restore

### Requirement: Limited access and explicit consent

The guide SHALL recommend a dedicated read-only user for logical backups. It SHALL direct the agent to explain consequences and get explicit permission before creating a database user, deleting backups, changing settings that can remove copies, disabling backups or restoring to production. The agent SHALL keep secrets out of logs and examples. The agent SHALL give the user their sign-in URL, email and generated password.

#### Scenario: A connection permits writes

- **WHEN** the agent needs to determine whether a restricted account would help
- **THEN** the guide says to use `checkLimitedUser` and, with approval, connect with the credentials from `createLimitedUser`

#### Scenario: Shortening retention would delete copies

- **WHEN** the owner asks to reduce retention
- **THEN** the guide requires explaining which history would be lost and waiting for explicit confirmation before applying the reduction

### Requirement: Remind the user to save the master key

The skill SHALL tell the agent to remind the user to sign in to Databasus and save the master key off the server for recovery. The agent SHALL leave the download and onboarding to the user without asking for proof or blocking setup.

#### Scenario: First backup on a new VPS

- **WHEN** the agent finishes setting up the first backup
- **THEN** it reminds the user to sign in and save the master key off the server
- **AND** it explains that the key is needed to restore Databasus from a backup

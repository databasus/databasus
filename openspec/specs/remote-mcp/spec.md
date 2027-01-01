# remote-mcp Specification

## Purpose

Let users manage their Databasus instance from a connected chat client with the same authority they have through the user API.

## Requirements

### Requirement: Connect to the installed release

The instance SHALL serve stateless MCP over Streamable HTTP at `/mcp`, supporting protocol revision `2026-07-28`. Discovery SHALL supply the complete installed `/SKILL.MD` as `instructions`. The installation and instance guides SHALL explain how to connect to the intended instance with a personal token and reuse a configured connection without asking for the token in chat.

#### Scenario: An assistant without separate skill support connects

- **WHEN** a client sends an authenticated `server/discover` request
- **THEN** the instructions match the entire document served at `/SKILL.MD` on that instance, including its confirmation guidance
- **AND** the client can list and call tools without keeping a server session

### Requirement: Authenticate every MCP request

Every request to `/mcp`, including discovery and tool listing, SHALL require a valid personal token in `Authorization: Bearer`. The endpoint SHALL reject a foreign or invalid `Origin` before authentication, reject mixed session and Bearer credentials, and never authenticate through a browser cookie or return one.

#### Scenario: A client connects without a usable personal token

- **WHEN** a client sends no token, a browser session alone, a verification-agent token or a malformed Bearer value
- **THEN** the endpoint responds with HTTP 401 before providing instructions or calling a tool

#### Scenario: An untrusted page or conflicting credentials

- **WHEN** a request carries a foreign origin and both credentials
- **THEN** it receives HTTP 403
- **AND** the same credentials without the foreign origin receive HTTP 400 without renewing the session

#### Scenario: Access ends between requests

- **WHEN** a token is revoked or its owner deactivated after a successful tool call
- **THEN** the next request using that token receives HTTP 401, even on the same connection

### Requirement: MCP intentionally inherits the user's full permissions

MCP is a second user interface. It SHALL inherit all current instance and workspace permissions of the personal token's owner. It SHALL impose no additional roles, scopes or operation restrictions. Every operation SHALL retain its user API access rules, required confirmations, second factors and audit attribution. This includes managing accounts, tokens and two-factor authentication and exporting the master key.

#### Scenario: A user creates another token

- **WHEN** a user calls `createApiToken` through `api_write` using token A
- **THEN** the successful response reveals token B once and the audit event identifies the user without naming the client or token
- **AND** revoking A leaves B valid

#### Scenario: Root admin requests a master key export

- **WHEN** root admin calls `createMasterKeyExport` on an instance requiring a second factor
- **THEN** the same proof is required as for a direct API request and a successful call returns a single-use download token
- **AND** another instance admin cannot obtain that token

#### Scenario: A member loses access

- **WHEN** a member becomes a Viewer and then loses workspace membership
- **THEN** an edit requiring membership above Viewer returns the API's 403 after demotion and 404 after removal

### Requirement: Discover the complete installed user API through four tools

The server SHALL expose exactly `search_api`, `describe_operation`, `api_read` and `api_write`. The first three SHALL advertise `readOnlyHint: true`. `api_write` SHALL advertise `readOnlyHint: false` and `destructiveHint: true`. Search by keyword or tag SHALL return matching operation IDs, methods, paths and summaries from the installed user API, including file operations. Verification-agent operations SHALL stay outside the catalog.

#### Scenario: The installed API changes

- **WHEN** a release adds a user operation or removes one
- **THEN** search and lookup reflect that release without adding or removing tools

#### Scenario: An assistant looks up a backup operation

- **WHEN** the assistant searches for `logical backups` or by the `backups` tag
- **THEN** the results include `listLogicalBackups` and identify it as a GET

### Requirement: Describe one operation

`describe_operation` SHALL take an `operationId` and return an OpenAPI fragment for that operation alone, including its method, path, access requirements, description, parameters, request body, success responses and errors. The fragment SHALL preserve local `$ref` links and include each required definition exactly once in `components`, including nested references and provider alternatives. All links to components SHALL resolve within the fragment.

#### Scenario: Configure S3 storage

- **WHEN** an assistant describes `createStorage`
- **THEN** it can identify the S3 variant, its required fields, credential guidance and possible errors from that result alone
- **AND** the error responses share one `components.responses.Problem` definition and the fragment omits unrelated schemas such as `DatabaseCreate`

### Requirement: Run an operation by ID

`api_read` SHALL accept only GET operations. `api_write` SHALL accept only POST, PUT and DELETE operations. Calls SHALL accept the operation ID, declared path and query arguments and applicable JSON body. Non-file results SHALL preserve the HTTP status and response body, including empty successes, pagination and `Problem` details. API failures SHALL be reported as tool errors.

#### Scenario: Read a page of backups

- **WHEN** a user calls `api_read` with `listLogicalBackups` and a database filter
- **THEN** the result contains the same items and next cursor, if any, as a direct request with that filter

#### Scenario: A change starts background work

- **WHEN** the API accepts a physical backup request with an empty 202 response
- **THEN** the tool reports acceptance without claiming the backup completed or inventing a backup ID

#### Scenario: The API rejects a field in a JSON body

- **WHEN** a user calls `createApiToken` with `{"name":""}` through `api_write`
- **THEN** the tool returns the same 400 `invalid_request` and field error for `name` as the user API

#### Scenario: A token has no current browser device

- **WHEN** a user calls `signOut` through `api_write`
- **THEN** the tool reports `401 unauthenticated` from the operation and the personal token remains usable

### Requirement: Confine calls to the selected operation

The server SHALL determine the destination, method and path template from the selected operation on the connected instance. A caller SHALL NOT override routing or request headers. An unknown ID, a tool and method mismatch, or input that changes the selected route SHALL fail without executing any operation.

#### Scenario: A client tries to change the destination or action

- **WHEN** a client submits a deletion through `api_read`, supplies a URL or authorization header override, or inserts another path into a parameter
- **THEN** the tool rejects the call without dispatching a request

### Requirement: Transfer files directly over HTTP

For file operations the tools SHALL return a link to the instance's download endpoint or instructions for its multipart upload. They SHALL NOT transfer file contents, consume a download token or claim a transfer succeeded. The HTTP operation SHALL retain its own access checks, token lifetime and single-use rules.

#### Scenario: Download a backup

- **WHEN** the client obtains a download token through `api_write` and supplies it to `downloadLogicalBackup` through `api_read`
- **THEN** the client receives a link using that token, and the first direct HTTP download can still use it

#### Scenario: Prepare instance recovery

- **WHEN** the client calls `createInstanceRecovery` through `api_write` without sending any files
- **THEN** it receives the HTTP method, path, authentication and multipart instructions for `archive` and `masterKey`
- **AND** no recovery has started

### Requirement: Keep credentials private

The server SHALL keep the connection token out of tool arguments, instructions, links and results. It SHALL keep secrets, including newly issued credentials and single-use links, out of logs, telemetry and cached responses. Only the API's intended issuance result or a requested download link SHALL disclose a newly issued credential.

#### Scenario: A tool returns a temporary link

- **WHEN** the client requests a master key download link with a valid export token
- **THEN** the link uses only the download credential, the response forbids caching, and neither token nor the master key appears in diagnostics

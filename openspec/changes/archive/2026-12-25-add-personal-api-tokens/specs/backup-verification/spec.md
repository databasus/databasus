# Spec Delta

## MODIFIED Requirements

### Requirement: Only an instance admin manages verification agents

Creating, listing, rotating the token of and deleting verification agents SHALL be allowed only to an instance admin authenticated under `api-http-server`. Any other signed-in user SHALL get `403` with `code` `permission_denied`, an unauthenticated request SHALL get `401` with `code` `unauthenticated`, and neither SHALL change anything. Creating an agent and rotating its token SHALL return the agent's token once, in that response only. No other response SHALL carry that token or its hash. After a rotation the previous token SHALL stop authenticating the agent. A deleted agent SHALL no longer be listed, its token SHALL stop authenticating it, and a verification it was running SHALL be handed back for another agent while attempts remain, as when an agent goes silent. Agents SHALL be listed newest first, one page at a time, and a cursor the list did not issue SHALL get `400` with `code` `invalid_request`.

#### Scenario: An admin creates an agent

- **WHEN** an instance admin creates an agent with a name
- **THEN** the response is `201` with the agent and its token, and the agent is listed without a token

#### Scenario: Paging the agents

- **WHEN** an admin lists three agents two per page
- **THEN** the first page holds the two newest and a cursor, and the second page holds the oldest and no cursor

#### Scenario: A request without a session

- **WHEN** a request with neither a valid session nor a valid personal token creates or lists agents
- **THEN** each response is `401` with `code` `unauthenticated`, and no agent is added

#### Scenario: A workspace owner manages agents

- **WHEN** a workspace owner who is not an instance admin creates, lists, rotates the token of or deletes an agent
- **THEN** each response is `403` with `code` `permission_denied`, the list an admin reads is unchanged, and the agent's heartbeat with its current token still succeeds

#### Scenario: A rotated token

- **WHEN** an admin rotates an agent's token and the agent then sends a heartbeat with the previous token and with the new one
- **THEN** the heartbeat with the previous token is refused with `401`, and the one with the new token succeeds

#### Scenario: A deleted agent

- **WHEN** an admin deletes an agent that is running a verification
- **THEN** the agent is no longer listed, its next heartbeat is refused with `401`, and after the scheduler's next pass the verification is pending again with one more attempt

#### Scenario: An unknown agent

- **WHEN** an admin rotates the token of or deletes an agent that does not exist or was deleted
- **THEN** the response is `404` with `code` `not_found`

### Requirement: Verification diagnostic access matches detail access

Only a user authenticated under `api-http-server` and authorized to view the verification's database SHALL be able to retrieve its diagnostic, through the existing verification detail operation. Verification list responses SHALL omit diagnostics. A user outside the workspace SHALL receive the existing `404` response without diagnostic content; an unauthenticated request SHALL receive `401`.

#### Scenario: An authorized member opens details

- **WHEN** a member who can view the database requests a failed verification's details
- **THEN** the response includes the saved diagnostic when present
- **AND** listing the same verification does not include that diagnostic

#### Scenario: A user cannot view the workspace

- **WHEN** a signed-in user outside the workspace requests verification details
- **THEN** the response is `404` and reveals no diagnostic output

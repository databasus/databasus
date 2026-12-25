# personal-api-tokens Specification

## Purpose

Let users manage Databasus through its HTTP API with their existing permissions, independently of any browser session.

## Requirements

### Requirement: Users manage their own named tokens

Users SHALL be able to create multiple personal tokens by supplying only a name, list their own tokens and delete individual tokens by ID. The list SHALL page by cursor, newest creation first, and show each token's ID, name and creation time. A token SHALL have no expiry. These operations SHALL accept either form of user authentication.

#### Scenario: An agent creates another token

- **WHEN** a caller uses token A to create token B and lists tokens with a page size of one
- **THEN** the first page shows B and the next page shows A

#### Scenario: Another user's token

- **WHEN** an instance administrator lists personal tokens and tries to delete a different user's token by ID
- **THEN** the list excludes it and the delete request returns `404 not_found` without changing it

### Requirement: The token secret is disclosed once

Only the successful creation response SHALL reveal the new secret. The server SHALL keep no usable copy. The secret SHALL stay out of logs, audit events, telemetry, cached responses and URLs.

#### Scenario: Looking up a newly created token

- **WHEN** the owner creates a token and then lists tokens
- **THEN** creation returns the secret with `Cache-Control: no-store` and the list contains neither the secret nor its digest

### Requirement: Token deletion takes effect on the next request

Deleting a token SHALL remove only the token with the specified ID. Deleting an account SHALL delete all its tokens. A request using a deleted token SHALL receive `401 unauthenticated` on protected operations. Ending browser sessions SHALL NOT delete tokens. Restoring Databasus SHALL restore token state as of the snapshot under `databasus-recovery`.

#### Scenario: Deleting the issuing token

- **WHEN** the user deletes token A after using it to issue B
- **THEN** A disappears from the list and the next protected request with A fails with `401`
- **AND** B and the browser session still work

#### Scenario: Signing out of all browsers

- **WHEN** a user signs out on all devices and uses a token after a year of inactivity
- **THEN** the token still authenticates the user

#### Scenario: The owner account is deleted

- **WHEN** an account with several tokens is deleted
- **THEN** all its tokens are deleted and each gets `401 unauthenticated` on the next protected request

### Requirement: Deactivation temporarily blocks personal tokens

Deactivating an account SHALL leave its personal tokens intact and block their use on protected operations. Reactivating the account SHALL let each remaining token authenticate with the owner's current permissions. Browser sessions ended by deactivation SHALL stay ended.

#### Scenario: An integration resumes after account reactivation

- **GIVEN** an integration can read the owner's account using a personal token
- **WHEN** an administrator deactivates the owner
- **THEN** the same request returns `401 unauthenticated`
- **WHEN** the administrator reactivates the owner
- **THEN** the original token can read the account again, while the old browser cookie and any previously deleted token still get `401 unauthenticated`

### Requirement: The owner's current access applies to every operation

Every personal token request SHALL use the owner's current instance role and workspace permissions. All operations SHALL apply the same authorization, required confirmations and second factors as for the same user in the browser. There SHALL be no token-specific permissions or list of prohibited operations.

#### Scenario: Membership changes after issuance

- **WHEN** the owner joins a workspace, is demoted from Member to Viewer and is then removed
- **THEN** the same token gains access on joining, gets `403 permission_denied` for editing content after demotion and `404 not_found` for the workspace after removal

#### Scenario: Administration through a token

- **WHEN** an instance administrator manages membership in a workspace they have not joined and then loses the instance administrator role
- **THEN** the token permits the first action and loses that access on the next request

### Requirement: Audit events identify the user

Actions performed with a personal token SHALL use the same audit events and user attribution as actions performed with a browser session. Events SHALL NOT distinguish the authentication method or identify the calling token.

#### Scenario: The same user changes a workspace twice

- **WHEN** the user renames a workspace through the browser and again through a token
- **THEN** both events show the same user and neither identifies a token or a client type

### Requirement: API documentation explains full account access

The user API documentation SHALL describe full management of Databasus without the UI, distinguish it from building external backup workflows with tools such as WAL-G or pgBackRest, and explain inherited permissions, how to delete individual tokens and operation-specific confirmations.

#### Scenario: A user delegates administration

- **WHEN** a user consults the token documentation before giving an agent access
- **THEN** they learn that the agent acts with their current permissions and can ask them for a one-time code when the operation requires it
- **AND** they learn that even a Viewer can start and download logical backups, restore them with suitable target credentials and request physical restore tokens

### Requirement: Host access permits issuance for an active account

An operator able to execute commands on the installation SHALL be able to issue a personal token by email for any active account, including root admin, without that user's credentials or a session. This privilege SHALL remain local to the host console. Unknown and inactive accounts SHALL be refused with a reason and no token. The existing HTTP operations SHALL continue to require authentication and issue tokens only for the caller.

#### Scenario: An operator issues a token for a member

- **WHEN** an operator supplies the email of an active member
- **THEN** the token authenticates as that member with the member's current access and usual confirmation requirements

#### Scenario: The address is unknown or the account is inactive

- **WHEN** the operator requests a token for either address
- **THEN** the command exits nonzero, explains the refusal and leaves all tokens unchanged

### Requirement: Console issuance creates an ordinary personal token

Each successful invocation SHALL create a separate non-expiring token named `CLI`. The owner SHALL be able to list and delete it in the profile or through the API. Previous tokens SHALL remain usable. The command SHALL disclose the secret only once after successful creation, keep only its digest and exclude both from diagnostics, logs, audit and telemetry.

#### Scenario: A second token is issued for the same owner

- **WHEN** the operator issues two tokens for the same account
- **THEN** both work and the owner sees two distinct `CLI` entries without secrets or digests
- **AND** deleting one invalidates only that token on the next protected request

### Requirement: Host issuance identifies the target account without attributing the action to its owner

The console SHALL commit issuance and its audit event together. The event SHALL have no authenticated author and SHALL identify the host console and the target account's email in its message. Authenticated HTTP issuance and subsequent requests using the token SHALL retain ordinary user attribution.

#### Scenario: An operator checks the audit trail

- **WHEN** a console token is issued
- **THEN** the event names the host console and target email, has no author and reveals neither the token nor its digest

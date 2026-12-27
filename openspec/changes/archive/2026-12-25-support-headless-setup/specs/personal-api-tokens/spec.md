# Spec Delta

## ADDED Requirements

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

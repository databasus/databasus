# Spec Delta

## ADDED Requirements

### Requirement: The running release supplies its own backup skill

In development and production, `GET /SKILL.MD` SHALL serve the build's handwritten English Agent Skill with status 200 and `text/markdown; charset=utf-8`. The skill SHALL be available on GitHub, have its own name and description, briefly recap the website's installation and access instructions and use the installed `/api/docs/openapi.yaml` for exact operations. It SHALL include working `curl` examples for the user API.

#### Scenario: An agent starts with the instance

- **WHEN** an agent reads the instance skill without visiting the website
- **THEN** it finds the always-on server recommendation, Compose persistence and restart guidance, Desktop fallback, initial administrator and token commands, and examples using `/api/v1` with a Bearer token placeholder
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

The instance skill SHALL tell the agent to create the first account and immediately issue a personal token. It SHALL direct the agent to save the token in the user's credential manager for future requests on the same instance and account, report where it was saved, and suggest revocation only when no longer needed. It SHALL remind the user to change the generated password after sign-in.

#### Scenario: An agent deploys a new VPS from the recap

- **WHEN** an agent follows the instance guide to start a fresh server
- **THEN** the agent starts Compose once and creates the intended account as soon as the server is ready
- **AND** the agent immediately issues a token for the newly created first account
- **AND** after issuing the token, the guide identifies the sign-in, skill, documentation, OpenAPI and API addresses

#### Scenario: Access for an existing account

- **WHEN** the user returns to an existing account
- **THEN** the agent reuses the user's saved token or replaces a lost token for their signed-in account using only the token command

### Requirement: A short path to the first backup

The skill SHALL tell the agent to ask only for essentials and get approval for a simple plan. For PostgreSQL it SHALL recommend daily encrypted logical backups kept for three months. On Server, the agent may mention physical backups but SHALL select them only on request. On Desktop, it SHALL offer only logical backups. The guide SHALL cover connecting the database, choosing storage, saving the schedule and running the first backup to completion.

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

### Requirement: Give the existing master key only to root admin

The skill SHALL allow export only on behalf of root admin through the authorized download with any required code. The agent SHALL deliver the file privately only to that same root admin. It SHALL explain briefly that Databasus backs itself up and root admin needs to keep the key off the server for recovery. The agent SHALL NOT complete onboarding, request proof of safekeeping or make setup depend on it.

#### Scenario: First backup on a new VPS

- **WHEN** the agent hands the key to root admin
- **THEN** the instructions explain that root admin will see the same key again on first sign-in
- **AND** they say that restoring Databasus requires a Databasus backup and this key, without asking to configure or check those backups or claiming that a copy already exists

#### Scenario: A workspace owner requests the key

- **WHEN** a workspace owner who is not root admin requests the key and the agent has a root admin token
- **THEN** the guide directs the agent to neither export the key for that request nor share it with the requester

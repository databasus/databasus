# Spec Delta

## ADDED Requirements

### Requirement: Installation skill before a server is available

The website SHALL publish a standalone, handwritten English Agent Skill at `https://databasus.com/SKILL.MD`, also available on GitHub, and link to it near the top of `llms.txt`. Its name and description SHALL identify installation and recovery. It SHALL link to the installation guide, explain how to start when the original server is gone and direct agents to the installed server's `/SKILL.MD` once available.

#### Scenario: A user asks for installation

- **WHEN** the user has not specified a host
- **THEN** the guide tells the agent to ask first for a VPS or another always-on remote machine
- **AND** it recommends Docker Compose with persistent data, Docker starting at boot and the container restarting after a reboot

#### Scenario: No always-on server is available

- **WHEN** the user has no such server
- **THEN** the guide recommends Desktop on a supported personal computer and says to keep it awake for scheduled backups

#### Scenario: The original server is gone

- **WHEN** root admin needs to recover Databasus before the instance guide is reachable
- **THEN** the guide directs the agent to recover with the Databasus backup and separately saved master key before configuring any new backups

### Requirement: Initial access without exposing credentials

The installation skill SHALL tell the agent to issue a token immediately after account creation, save it in the user's credential manager and report where it was saved. It SHALL recommend revocation only when the token is no longer needed and a password change after sign-in.

#### Scenario: The user signs in for the first time

- **WHEN** the agent has generated a sign-in password
- **THEN** it gives the user their sign-in URL, email and generated password

#### Scenario: The user returns for another task

- **WHEN** the user asks the agent to work on the same instance again
- **THEN** the agent reuses the user's saved token or replaces a lost token for their signed-in account using only the token command

#### Scenario: A new server has no root admin

- **WHEN** an agent follows the Docker instructions with the intended root admin's email
- **THEN** the guide uses a single `docker compose up -d` and directs the agent to create the account as soon as the server is ready
- **AND** the agent immediately issues a token for the newly created first account
- **AND** it gives separate `--create-user --role=admin` and `--create-api-token` commands using `--email` with a short comment above each command
- **AND** the guide directs authenticated requests only to the intended Databasus instance
- **AND** it shows how to reach sign-in, the instance skill, interactive docs, OpenAPI and the API after issuing the token

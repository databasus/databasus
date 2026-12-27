# Spec Delta

## ADDED Requirements

### Requirement: Installation skill before a server is available

The website SHALL publish a standalone, handwritten English Agent Skill at `https://databasus.com/skill.md`, also available on GitHub. Its name and description SHALL identify installation and recovery. It SHALL link to the installation guide, explain how to start when the original server is gone and direct agents to the installed server's `/skill.md` once available.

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

The installation skill SHALL require private access from the first start until the intended root admin has claimed the instance. It SHALL explain how to create the first administrator on an empty Docker installation and issue a personal token for an active account. It SHALL tell the agent to keep credentials out of chat, logs and examples and to use existing authorized access when available.

#### Scenario: A new server has no root admin

- **WHEN** an agent follows the Docker instructions with the intended root admin's email
- **THEN** the guide limits access to the host before startup and creates the root admin account before allowing any public access
- **AND** it gives separate `--create-user --role=admin` and `--create-api-token` commands using `--email` and instructions to capture the token privately
- **AND** the guide directs authenticated requests only to the intended Databasus instance

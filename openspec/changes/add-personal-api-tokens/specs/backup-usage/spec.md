# Spec Delta

## MODIFIED Requirements

### Requirement: Usage reads enforce workspace access

Usage reads SHALL use the user authentication rules of `api-http-server`. A database usage read SHALL require the same permission as viewing that database's backups. A storage usage read SHALL require permission to view the storage's owning workspace, including for a total spanning several databases. An unauthenticated request SHALL receive 401 with code `unauthenticated`; a missing resource or one hidden by workspace membership SHALL receive 404 with code `not_found`; a known resource whose viewing permission is insufficient SHALL receive 403 with code `permission_denied`. Refusals SHALL disclose no usage or backup details. Existing administrator privileges SHALL continue to apply.

#### Scenario: A viewer reads usage

- **WHEN** a workspace viewer reads the usage of a database or storage in that workspace using a session or a personal token
- **THEN** the read succeeds without requiring permission to manage backups or storages

#### Scenario: No session

- **WHEN** a request with neither a valid session nor a valid personal token reads storage usage
- **THEN** it receives 401 with code `unauthenticated` and no usage

#### Scenario: Another workspace

- **WHEN** a non-admin without membership in a storage's workspace reads its usage
- **THEN** it receives 404 with code `not_found` and no usage

#### Scenario: Unknown storage

- **WHEN** an authenticated user requests usage for a storage that does not exist
- **THEN** it receives 404 with code `not_found` and no usage

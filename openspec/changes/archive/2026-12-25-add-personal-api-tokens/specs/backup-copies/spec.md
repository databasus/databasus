# Spec Delta

## MODIFIED Requirements

### Requirement: The state of copies reveals no secrets and follows access to the database

Copy statuses, the sync summary and the removal estimate SHALL require user authentication under `api-http-server` and the right to view the database, like reading its config and backups. A copy error SHALL NOT appear in API responses, and in the log it SHALL NOT contain storage credentials, signed URLs or headers.

#### Scenario: A member of another workspace

- **WHEN** a non-admin who is not a member of the database's workspace reads its backups or sync summary
- **THEN** the response is 404 with code `not_found`, and nothing about the copies is revealed

#### Scenario: A copy error with a signed URL

- **WHEN** a provider returns an error whose text contains a signed URL or an access key
- **THEN** neither the API response nor the log entry contains that URL or key

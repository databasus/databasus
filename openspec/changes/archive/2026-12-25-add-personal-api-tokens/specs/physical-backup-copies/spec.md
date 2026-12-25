# Spec Delta

## MODIFIED Requirements

### Requirement: The state of physical copies is available only to those who can see the database

This is a security rule. The copy statuses in the physical backup list, the sync summary, the per-storage values in the WAL stream statistics and the removal loss report SHALL require user authentication under `api-http-server` and the right to view the database, the same as reading its physical backup list.

#### Scenario: A user outside the database's workspace

- **WHEN** a non-administrator who is not a member of the database's workspace reads its physical backups, WAL stream statistics, sync summary or removal loss report
- **THEN** the response is 404 with the code `not_found`, and nothing about the copies is revealed

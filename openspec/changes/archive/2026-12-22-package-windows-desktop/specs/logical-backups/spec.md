# Spec Delta

## ADDED Requirements

### Requirement: Use the configured PostgreSQL password

Logical PostgreSQL backup and restore MUST use the credentials configured for the selected connection even when the host sets PGPASSWORD. They MUST keep passwords out of command arguments and diagnostics and leave the parent environment intact.

#### Scenario: An unrelated password is present

- **WHEN** a host supplies a conflicting PGPASSWORD and the configured credentials are valid
- **THEN** a backup and restore succeed and the restored data matches the source

#### Scenario: The host password would grant access

- **WHEN** the server requires password authentication, the configured password is wrong and the inherited password would work
- **THEN** the affected dump or restore fails authentication without exposing either password

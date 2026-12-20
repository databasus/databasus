# Spec Delta

## MODIFIED Requirements

### Requirement: The launcher manages one private PostgreSQL server

Desktop SHALL initialize PostgreSQL 17 only in a fresh profile with a random password, password authentication and IPv4 loopback access only. Desktop MUST disable JIT on every managed start. It MUST protect and remove temporary credentials even on failure or cancellation.

#### Scenario: Start after an interruption
- **WHEN** a completed installation reopens
- **THEN** reuse its verified surviving process or try ordinary crash recovery on the stopped cluster
- **AND** keep the data and password when reuse or ordinary recovery succeeds

#### Scenario: Ordinary recovery fails to open the stopped cluster
- **WHEN** PostgreSQL cannot open the stopped cluster during ordinary recovery
- **THEN** follow `desktop-wal-recovery`. On both platforms a forced reset can lose data.

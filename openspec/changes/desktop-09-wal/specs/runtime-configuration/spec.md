## MODIFIED Requirements

### Requirement: The launcher manages one private PostgreSQL server

Desktop SHALL initialize PostgreSQL 17 only in a fresh profile with a random password, password authentication and IPv4 loopback access only. Desktop MUST disable JIT on every managed start. It MUST protect and remove temporary credentials even on failure or cancellation.

#### Scenario: Start after an interruption
- **WHEN** a completed installation reopens
- **THEN** reuse its verified surviving process or first try ordinary crash recovery on the stopped cluster, preserving the data and password on success
- **AND** if ordinary recovery fails, allow a potentially lossy WAL reset only under the safeguards in `desktop-wal-recovery`, retaining the password and a protected pre-reset copy

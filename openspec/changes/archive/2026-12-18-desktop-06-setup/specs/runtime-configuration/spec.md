## ADDED Requirements

### Requirement: Desktop creates a missing internal database

On every managed launch, after resolving pending recovery, Desktop SHALL create `databasus` if absent from the selected profile's PostgreSQL cluster. It MUST reuse an existing database. Both paths SHALL use the same schema migrations and master key handling as Docker.

#### Scenario: The cluster has no application database
- **WHEN** Desktop starts with a fresh cluster or reopens a valid profile whose cluster lacks `databasus`
- **THEN** it creates the database and reaches readiness without manual setup

#### Scenario: Reopen an existing installation
- **WHEN** Desktop restarts after a user creates an account
- **THEN** the account remains available and the master key is unchanged

#### Scenario: Database setup fails
- **WHEN** Desktop cannot check for or create the database
- **THEN** startup fails without reporting readiness or switching to another cluster

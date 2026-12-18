## MODIFIED Requirements

### Requirement: Desktop resumes only confirmed recovery

Desktop SHALL consult the selected profile's recovery journal at startup. Preparation may use a separate database. Only an accepted Apply SHALL authorize replacing the active database and master key.

#### Scenario: Restart before confirmation

- **WHEN** the journal records preparation but the root administrator has not confirmed replacement
- **THEN** Desktop drops the staging database and removes prepared files while preserving the active database and key.

#### Scenario: Restart after acceptance

- **WHEN** an accepted replacement awaits the database switch and the running build matches the source release and authenticated schema identity
- **THEN** Desktop completes outstanding steps from the journal without repeating imports or completed replacements.

#### Scenario: Incompatible restart before the database switch

- **WHEN** the source release or authenticated schema identity differs from the running build before the switch
- **THEN** Desktop refuses startup and preserves the pending replacement, original database and key for a compatible build.

#### Scenario: Restart after the database switch

- **WHEN** the database has switched but key replacement or cleanup is unfinished
- **THEN** Desktop completes the remaining steps even on a different build without repeating the import or database switch.

#### Scenario: Restart after a drain timeout

- **WHEN** the accepted operation failed to drain before shutdown
- **THEN** Desktop finishes any pending cleanup without publishing the failed operation or changing the original database and key.

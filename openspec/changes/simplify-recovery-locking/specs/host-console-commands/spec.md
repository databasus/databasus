# Spec Delta

## ADDED Requirements

### Requirement: Database-opening console commands run outside recovery

Operators SHALL run console commands that open the internal database outside recovery. Concurrent execution is unsupported, and the product SHALL NOT promise exclusion or safe failure for such overlap. Mounted-file recovery targets SHALL defer account creation until recovery succeeds. Ordinary console commands beside a running server remain supported outside recovery.

#### Scenario: Operator follows the command timing instructions

- **WHEN** an operator prepares to run a database-opening command on an installation being recovered
- **THEN** the documented procedure directs them to wait until recovery finishes
- **AND** mounted-file recovery instructions defer account provisioning until after successful recovery

#### Scenario: Command beside a running server outside recovery

- **WHEN** an operator runs a password reset beside a running server with no recovery in progress
- **THEN** the command retains its ordinary behavior and the server remains available

### Requirement: Console commands leave recovery state intact

A command that opens the internal database SHALL check the journal before initialization. It SHALL leave recorded operations and staged inputs unchanged whether it succeeds or fails. An absent journal permits normal initialization. If an existing journal cannot be read or decoded, the command SHALL exit nonzero with a journal error before initialization, migrations or key creation.

#### Scenario: The installation has no recovery journal

- **WHEN** an ordinary command finds no recovery journal
- **THEN** the command can initialize normally without creating a recovery operation

#### Scenario: The journal cannot be read or decoded

- **WHEN** a command finds an unreadable or malformed journal
- **THEN** it exits nonzero with a journal error before initialization, migrations, key creation or command execution
- **AND** it preserves the journal and staged inputs

### Requirement: Console commands refuse recorded unfinished publication

After argument validation and before initialization, migrations or command execution, a database-opening command SHALL read the journal. Publication is unfinished when the current operation has an accepted Apply, is publishing or is completed but awaiting cleanup. In any such case the command SHALL exit nonzero and direct the operator to start the server to finish recovery. Storage probes and healthchecks retain their existing behavior.

#### Scenario: Apply was accepted before publication started

- **WHEN** a command finds an accepted Apply still waiting for publication
- **THEN** it exits nonzero before initialization and directs the operator to start the server to finish recovery

#### Scenario: Publication is in progress

- **WHEN** a database-opening command reads a journal with publication in progress
- **THEN** it exits nonzero before application initialization, migrations or account and settings changes
- **AND** its diagnostic directs the operator to start the server to finish recovery

#### Scenario: A completed operation still needs cleanup

- **WHEN** the current operation is completed but cleanup has not finished
- **THEN** the command exits nonzero before initialization and directs the operator to start the server to finish recovery

#### Scenario: The new key is installed before completion is recorded

- **WHEN** publication is unfinished and the live key differs from the previously recorded key
- **THEN** the command reports unfinished publication and directs the operator to start the server without reporting a key mismatch

#### Scenario: Unaccepted preparation permits a command

- **WHEN** a command reads a journal containing only an unaccepted UI preparation and the published-key check passes
- **THEN** the command can initialize normally and leaves the operation and its staged archive and key unchanged
- **AND** the operator must still keep the command outside recovery

### Requirement: Console startup verifies the recorded published key

Only after the unfinished-publication check passes SHALL a database-opening command verify the live key against any recorded published key before initialization. A missing, unreadable or different key SHALL cause a nonzero exit with a key diagnostic. When no published key is recorded, this check SHALL permit ordinary initialization.

#### Scenario: Published key differs from the live key

- **WHEN** no publication is unfinished and the live key is missing, unreadable or differs from the recorded published key
- **THEN** it reports the key error before initialization, migrations or key creation

#### Scenario: No publication has recorded a key

- **WHEN** no published key is recorded and no unfinished publication prevents initialization
- **THEN** the command can initialize normally

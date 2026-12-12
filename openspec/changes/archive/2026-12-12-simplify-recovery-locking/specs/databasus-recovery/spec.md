# Spec Delta

## MODIFIED Requirements

### Requirement: Startup recovery accepts mounted files on a fresh or automatically initialized target

The supplied Docker deployment SHALL support startup recovery from an archive file and a separate master-key file supplied through paths in a mounted volume, including the persistent data volume. Both paths SHALL be required together. A new startup recovery SHALL run before normal application initialization and SHALL accept either a fresh target or one whose state was created entirely by automatic initialization. Previous ordinary starts, existing application tables, recorded migrations, unmodified default settings and an automatically generated target master key SHALL NOT by themselves prevent recovery. Supplying both files and configuring both paths after an ordinary start SHALL permit recovery at the next start without deleting the volume, provided the target still meets these conditions. Adding files alone SHALL NOT trigger recovery in a running instance.

Startup recovery SHALL refuse to replace a target containing any user account, including a sole root account, other user data or user-changed persisted settings. Checking only account count SHALL NOT establish eligibility. Unknown or unverifiable state SHALL be refused. Recovery SHALL recheck eligibility immediately before publication. Operators SHALL keep other processes from opening the internal database during recovery. Only console commands that open the internal database are subject to this restriction. Storage probes and healthchecks remain supported. The newer-schema refusal SHALL remain in force. An ineligible target SHALL remain unchanged and the refusal SHALL direct the owner to confirmed UI import or a separate fresh target.

Recovery SHALL authenticate and validate the complete archive before publishing recovered state. A wrong key, truncated or modified archive, incompatible schema or failed import SHALL preserve any existing target database and key and SHALL leave no apparently usable partial recovered installation. On success, the source key SHALL replace an automatically generated target key only as part of consistent publication.

#### Scenario: Recovery on a fresh target

- **WHEN** the owner supplies a valid archive and its correct key to a fresh target of the exact source release
- **THEN** startup recovers the snapshot and installs that key before opening the recovered application

#### Scenario: Owner adds recovery files after the first ordinary start

- **WHEN** the owner starts Databasus normally without recovery inputs, stops it without creating accounts, user data or changing persisted settings, then adds the archive and source key to the same mounted volume and restarts the exact source release with both paths configured
- **THEN** startup accepts the automatically initialized target without requiring deletion of its volume
- **AND** successful recovery replaces its automatically generated key with the exact source key and opens the recovered instance with its work running

#### Scenario: A root account exists without workspace data

- **WHEN** the target contains only a user-created root account in addition to automatically initialized state
- **THEN** startup recovery is refused without changing the account, database or key
- **AND** the owner is directed to confirmed UI import or a separate fresh target

#### Scenario: No account exists but persisted user state remains

- **WHEN** the target has no accounts but contains user data or user-changed persisted settings
- **THEN** startup recovery is refused without changing that state or its key

#### Scenario: Target state cannot be classified safely

- **WHEN** recovery cannot establish that the target contains only known automatic initialization state
- **THEN** it refuses recovery without changing the target database or key

#### Scenario: User state appears before publication

- **WHEN** the final eligibility check observes user state that was absent at the initial check
- **THEN** publication is refused and preserves that state and the target key

#### Scenario: Automatically initialized target has a newer schema

- **WHEN** the target has only automatic initialization state but records migrations newer than the running image carries
- **THEN** startup recovery refuses without replacing the database or key and retains the newer-schema diagnostic

#### Scenario: Damaged archive or incorrect key

- **WHEN** the archive is corrupted or the supplied key does not decrypt it
- **THEN** recovery fails without activating partial recovered state or replacing an existing database or key, including an automatically initialized target's key

### Requirement: Startup recovery explains every skip or refusal in the log

When configured startup recovery is skipped or refused, the application SHALL log a clear operator-facing message stating that recovery did not run, the specific reason, the effect on the current installation and the next step. It SHALL distinguish normal skipping of an already consumed archive from a recovery refusal. Refusals SHALL identify the applicable cause, including existing accounts or other user state, changed persisted settings, unknown target state, incomplete or unreadable inputs, incompatible release/schema or invalid archive/key. The message SHALL preserve the existing refusal behavior and SHALL NOT imply successful recovery. It SHALL NOT expose keys, credentials, request bodies or user records. An ordinary start without configured recovery inputs SHALL NOT be reported as a recovery failure.

#### Scenario: Existing accounts prevent startup recovery

- **WHEN** configured startup recovery is refused because an account exists, including a sole root account
- **THEN** an error log explains that existing accounts prevent mounted-file recovery, that the current installation is unchanged and that the owner can use root-confirmed UI import or a separate fresh target

#### Scenario: Changed settings or other user data prevent startup recovery

- **WHEN** configured startup recovery is refused because persisted settings were changed or other user data exists
- **THEN** an error log identifies that category of state, confirms that the current installation is unchanged and directs the owner to confirmed UI import or a separate fresh target

#### Scenario: Configured inputs cannot be used

- **WHEN** startup recovery cannot proceed because an input is missing or unreadable, the key or archive is invalid, compatibility fails or eligibility cannot be established
- **THEN** an error log explains the specific cause and corrective action without exposing secret values or claiming recovery succeeded

#### Scenario: An already consumed archive is skipped

- **WHEN** startup skips an archive already applied successfully
- **THEN** an informational log explains that it was already recovered, the current installation starts normally and no action is needed

### Requirement: UI publication stops live work and returns a running application

Before replacing active state, UI recovery SHALL prevent new mutations and background execution, stop and drain active requests and operations, and close active database connections. A timeout while draining application work SHALL refuse publication and preserve the current database/key pair. Recovery assumes one operator running one import at a time. Operators SHALL keep database-opening console commands outside recovery. Simultaneous imports are unsupported. Storage probes and healthchecks remain supported. Applying SHALL publish a validated, normalized snapshot and its source key consistently; a crash SHALL NOT expose a partial or mismatched installation. The application SHALL become available again without requiring a browser request, operator restart or configured container restart policy to complete the operation.

Successful application SHALL invalidate both the replaced installation's sessions and credentials copied from the snapshot. The interface SHALL tolerate the temporary interruption, require sign-in using accounts and credentials from the snapshot, and expose the completed recovery result after authentication. Lost connectivity alone SHALL NOT be shown as success. The published installation SHALL run its schedules and accept its actions at once, without an activation step. The recovered-runtime rules below SHALL apply to both startup and UI recovery, even when the UI import uses the same host or archive as an earlier recovery.

#### Scenario: Work cannot stop before replacement

- **WHEN** an accepted UI recovery cannot drain an operation or close a connection within its allowed stop period
- **THEN** it reports failure without publishing the staged snapshot or source key
- **AND** the previous installation can serve again with its original database and key

#### Scenario: Recovery completes after the browser disconnects

- **WHEN** root admin confirms a valid import and closes the browser after apply is accepted
- **THEN** the application completes recovery and becomes available with its work running, without an external restart
- **AND** the owner can sign in with restored credentials and inspect the durable result

#### Scenario: The server restarts after a successful recovery

- **WHEN** the server restarts after the application has reopened with the recovered data
- **THEN** the owner can still inspect the latest completed recovery after signing in

#### Scenario: An apply response is lost and retried

- **WHEN** the current root admin repeats Apply with replacement confirmed for an unfinished accepted operation or the latest completed recovery
- **THEN** it reports that operation's current state without scheduling or publishing another recovery

#### Scenario: Apply is retried after a drain timeout

- **WHEN** the current root admin repeats Apply with replacement confirmed for an operation still recorded as ended without publication after a drain timeout
- **THEN** it returns HTTP 409 `recovery_not_ready` without scheduling another publication

#### Scenario: A completed archive is deliberately imported again

- **WHEN** root admin uploads identical archive bytes as a new import and provides fresh replacement confirmation and identity proof
- **THEN** that explicit operation can restore the snapshot again despite earlier consumption of the same archive

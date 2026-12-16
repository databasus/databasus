## MODIFIED Requirements

### Requirement: UI publication stops live work and returns a running application

Before replacing active state, UI recovery SHALL prevent new mutations and background execution, stop and drain active requests and operations, and close active database connections. A timeout while draining application work SHALL refuse publication and preserve the current database/key pair. Recovery assumes one operator running one import at a time. Operators SHALL keep database-opening console commands outside recovery. Simultaneous imports are unsupported. Storage probes and healthchecks remain supported. Applying SHALL publish a validated, normalized snapshot and its source key consistently; a crash SHALL NOT expose a partial or mismatched installation. Docker SHALL become available again without a browser request, operator restart or container restart policy. Desktop SHALL finish the accepted response, exit after a successful drain and ask the user to reopen it. Before switching databases on reopen, Desktop SHALL verify the exact source release and schema identity, including the authenticated migration bundle. A compatible build SHALL complete publication before serving.

Successful application SHALL invalidate both the replaced installation's sessions and credentials copied from the snapshot. The interface SHALL tolerate the temporary interruption, require sign-in using accounts and credentials from the snapshot, and expose the completed recovery result after authentication. Lost connectivity alone SHALL NOT be shown as success. The published installation SHALL run its schedules and accept its actions at once, without an activation step. The recovered-runtime rules below SHALL apply to both startup and UI recovery, even when the UI import uses the same host or archive as an earlier recovery.

#### Scenario: Work cannot stop before replacement

- **WHEN** an accepted UI recovery cannot drain an operation or close a connection within its allowed stop period
- **THEN** it reports failure without publishing the staged snapshot or source key
- **AND** the previous installation can serve again with its original database and key

#### Scenario: Recovery completes after the browser disconnects

- **WHEN** root admin using Docker confirms a valid import and closes the browser after apply is accepted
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

#### Scenario: Reopen Desktop after accepting replacement
- **WHEN** the owner reopens Desktop after the replacement request was accepted and drained
- **THEN** publish the accepted database and matching key once and require sign-in to the restored installation
- **AND** a later launch retains its data and the completed result

#### Scenario: Reopen with a different build
- **WHEN** the release or schema identity differs before the database switch
- **THEN** keep the original internal database, master key and pending operation unchanged
- **AND** show the backup's source release and the running release and tell the owner to finish recovery on the matching source build before upgrading

#### Scenario: Quit overlaps acceptance
- **WHEN** a Desktop shutdown times out draining an accepted operation even if Quit arrived first
- **THEN** record failure before exit and leave the original installation usable without publishing the operation on reopen

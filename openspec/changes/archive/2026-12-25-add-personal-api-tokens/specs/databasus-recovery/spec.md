# Spec Delta

## MODIFIED Requirements

### Requirement: UI replacement requires current root authorization and explicit confirmation

Upload, preparation status, cancellation and apply SHALL require the target installation's current root admin, authenticated by browser session or personal API token; other administrators and workspace members SHALL be refused. The owner SHALL explicitly confirm replacement after seeing the snapshot date, source version and warning that current users, settings and backup catalog will be replaced. While the instance requires two-factor sign-in, by either method, applying SHALL also require a single-use confirmation by root admin's second factor; while it does not, either credential and the replacement confirmation SHALL be enough. When root admin has a connected authenticator app, the confirmation SHALL be a current app code or an unused recovery code, checked under the rules of the `authenticator-app` spec; no mail SHALL be sent, and requesting a confirmation SHALL tell the client that the app code is expected. Otherwise the confirmation SHALL be a single-use code emailed to root admin and bound to the current root account, the exact session or personal token that requested it, that recovery operation and the immutable archive content. The account password SHALL NOT be accepted as a confirmation. A code SHALL be emailed only while the instance requires two-factor sign-in, root admin has no connected app, a system mail server is configured and root admin's address is usable; while the instance does not require two-factor sign-in, or the mail server or the address is missing for a root admin without an app, a code request SHALL be refused with 409 `identity_proof_unavailable`. Possession of the source key alone SHALL NOT authorize replacement. While a code is required, a missing, invalid, expired, reused or wrong-purpose code SHALL NOT apply an import. If the emailed code cannot be sent, the interface SHALL show the sending error; the owner can still recover from mounted files into a separate fresh target, and the interface SHALL NOT imply that mounted files can replace the current account-bearing target.

#### Scenario: Another administrator imports an archive

- **WHEN** an authenticated administrator other than root admin attempts upload, preparation inspection or application
- **THEN** the request is refused with 403 and no recovery data or capability is exposed

#### Scenario: Owner cancels replacement confirmation

- **WHEN** root admin cancels confirmation of a prepared import
- **THEN** the active installation and its key remain unchanged and no publication begins

#### Scenario: Owner reviews the snapshot before replacement

- **WHEN** the owner sees the existing replacement confirmation
- **THEN** its description explains that personal API tokens from the snapshot work again even if deleted later
- **AND** the token warning adds no confirmation step. Existing replacement and second-factor requirements still apply.

#### Scenario: An export proof is submitted for recovery

- **WHEN** a caller supplies a master-key export proof or a proof for another prepared import
- **THEN** recovery apply is refused without replacing the active installation

#### Scenario: Two-factor sign-in is off

- **WHEN** the instance does not require two-factor sign-in and root admin confirms replacement of a prepared import
- **THEN** apply is accepted without a code or a password
- **AND** a request for an emailed code is refused with 409 `identity_proof_unavailable` without sending mail

#### Scenario: Two-factor sign-in is on

- **WHEN** the instance requires two-factor sign-in and root admin confirms replacement without a code or with a wrong one
- **THEN** apply is refused with 400 `identity_proof_invalid` and the prepared recovery stays ready

#### Scenario: Two-factor sign-in is on and root admin has an app

- **WHEN** the instance requires two-factor sign-in, root admin has a connected app, and root admin confirms replacement with a current app code
- **THEN** apply is accepted without sending mail, even when the instance has no mail server

#### Scenario: Requesting a confirmation when root admin has an app

- **WHEN** the instance requires two-factor sign-in, with or without a mail server, and root admin requests a confirmation for a prepared recovery with a connected app
- **THEN** the answer names the app method and carries no expiry time, no mail is sent, and the request is not refused with 409 `identity_proof_unavailable`

#### Scenario: Confirming replacement with a recovery code

- **WHEN** the instance requires the authenticator app method and has no mail server, and root admin with a connected app confirms replacement with an unused recovery code
- **THEN** apply is accepted and that recovery code stops working

#### Scenario: An app code already spent

- **WHEN** an instance requires two-factor sign-in and root admin confirms replacement with an app code that was already accepted in the same 30-second period, for example for a master-key export
- **THEN** apply is refused with 400 `identity_proof_invalid` and the prepared recovery stays ready

#### Scenario: A personal token requests an emailed recovery code

- **GIVEN** root admin requested an emailed code for the prepared archive using a personal token
- **WHEN** root admin uses the same token, supplies the valid code and explicitly confirms replacement
- **THEN** the server accepts the recovery

### Requirement: UI publication stops live work and returns a running application

Before replacing active state, UI recovery SHALL prevent new mutations and background execution, stop and drain active requests and operations, and close active database connections. A timeout while draining application work SHALL refuse publication and preserve the current database/key pair. Recovery assumes one operator running one import at a time. Operators SHALL keep database-opening console commands outside recovery. Simultaneous imports are unsupported. Storage probes and healthchecks remain supported. Applying SHALL publish a validated, normalized snapshot and its source key consistently; a crash SHALL NOT expose a partial or mismatched installation. The application SHALL become available again without requiring a browser request, operator restart or configured container restart policy to complete the operation.

Successful application SHALL invalidate the replaced installation's sessions and the snapshot's sessions, temporary action and download credentials and verification-agent credentials. Personal API tokens SHALL follow the recovered accounts as specified below. The interface SHALL tolerate the temporary interruption, require sign-in using accounts and credentials from the snapshot, and expose the completed recovery result after authentication. Lost connectivity alone SHALL NOT be shown as success. The published installation SHALL run its schedules and accept its actions at once, without an activation step. The recovered-runtime rules below SHALL apply to both startup and UI recovery, even when the UI import uses the same host or archive as an earlier recovery.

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

## ADDED Requirements

### Requirement: Personal API tokens follow the restored accounts

Startup recovery and UI import SHALL restore personal API tokens as they existed at the snapshot. The original secrets SHALL authenticate immediately with the restored owners' current status and permissions. Tokens absent from the snapshot SHALL NOT authenticate after recovery.

#### Scenario: An agent inspects the recovered backup history

- **WHEN** an agent uses a personal token from the snapshot after recovery completes
- **THEN** it can list the owner's accessible backups through the snapshot date without a browser session or a replacement token
- **AND** the old browser session still fails to authenticate

#### Scenario: A token was deleted after the snapshot

- **WHEN** the owner deletes a token and later restores a snapshot that contained it
- **THEN** the token works again with the restored account's permissions

#### Scenario: A token was issued after the snapshot

- **WHEN** a caller uses a token absent from the restored snapshot on a protected operation
- **THEN** the restored instance returns `401 unauthenticated`

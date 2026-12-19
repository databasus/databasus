# Spec Delta

## ADDED Requirements

### Requirement: S3 connection results distinguish cleanup from readback

Both saved and draft S3 tests SHALL return `cleanupStatus` after successful readback of both probes. Values are `VERIFIED`, `DENIED`, `UNVERIFIED` and `PROTECTED`. A cleanup limitation alone SHALL keep HTTP 200 and `isConnected=true`. Failed connection checks and other storage types SHALL omit this field. Cleanup diagnostics SHALL NOT expose provider content, keys or signed requests.

#### Scenario: Another provider passes or the S3 test fails

- **WHEN** a saved or draft test uses another provider or S3 readback fails
- **THEN** the existing result and its approval rules remain unchanged and cleanupStatus is absent

### Requirement: Cleanup outcomes have a stable priority

Databasus SHALL classify a refused delete of an exact probe version under verified, active requested retention as expected protection. Independent access denials take precedence, followed by incomplete evidence, expected protection and finally confirmed absence. A refusal to delete an unprotected version or an unversioned key SHALL count as DENIED.

#### Scenario: A denial and an unsafe removal coincide

- **WHEN** one discovery request is denied and either probe cannot be removed safely or is protected
- **THEN** both operations return DENIED and warn about expired backups and permissions to list and delete files

#### Scenario: Listing is temporarily unavailable

- **WHEN** a cleanup listing returns 429 or 503 after both reads pass and no independent access refusal occurs
- **THEN** the result stays connected with UNVERIFIED and neither view suggests a permission change

#### Scenario: An editor can write but deletion is forbidden

- **WHEN** a draft verifies both probes but storage explicitly denies cleanup access
- **THEN** the result reports DENIED and the editor warns that expired backups may remain while allowing save
- **AND** a saved check gives the same warning in the selected language

#### Scenario: The test cannot prove cleanup

- **WHEN** there is no independent denial and either removal is unsafe or cleanup evidence is incomplete, including a 204 with a surviving version
- **THEN** both views show UNVERIFIED as a localized warning without claiming deletion failed or blocking save
- **AND** a settings edit clears the result and invalidates save approval

#### Scenario: Both probes pass on confirmed unversioned storage

- **WHEN** the service accepts individual deletion by key and fresh discovery confirms both files and the original multipart upload are gone with versioning still absent
- **THEN** saved and draft checks return `isConnected=true` and VERIFIED without a warning

#### Scenario: Reads succeed without confirmed versions or known bucket history

- **WHEN** both writes pass by key or without a response ID and cleanup cannot confirm unversioned storage
- **THEN** saved and draft checks return `isConnected=true` with UNVERIFIED, or DENIED on an explicit cleanup access refusal
- **AND** both views warn that expired backups may remain and saving the unchanged tested draft persists its settings

#### Scenario: Protection works as requested

- **WHEN** both probes have verified requested retention, their exact version deletes return 403 and subsequent discovery confirms only the protected versions remain
- **THEN** PROTECTED explains the delay without a cleanup warning
- **AND** failed protection verification still blocks approval with the existing lock error

#### Scenario: Cleanup succeeds

- **WHEN** the service confirms safe removal and absence of both probes
- **THEN** VERIFIED reports success for this test without promising future deletion of historical backups

## MODIFIED Requirements

### Requirement: An S3 connection test verifies the requested protection

Saved and draft S3 tests SHALL verify requested protection first and use fresh `connection-test-{uuid}` keys under the configured prefix. Try each issued ID first. Each read SHALL match the bytes and unique ownership metadata of its write. Only unprotected probes with no known version history may pass without confirming an issued non-null ID. Unverifiable protection SHALL fail the test. Removal refusal alone SHALL NOT fail it.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection and returns no ID
- **THEN** read by key and require matching content and ownership metadata
- **AND** if protection is requested instead, a missing or literal `null` write ID fails before readback

#### Scenario: A gateway cannot report versioning

- **WHEN** an unprotected test receives no version IDs and bucket history remains unknown after inspection
- **THEN** both saved and draft checks succeed if the ordinary and multipart reads each match their own bytes and ownership metadata
- **AND** missing metadata, the other write's token or different bytes fail the check
- **AND** neither key is deleted while the mode remains unknown

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the bucket omits a probe ID and Databasus has confirmed that versioning is enabled or suspended
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test verifies the written content without inspecting lock settings or sending retention headers
- **AND** refused removal alone does not fail the test

#### Scenario: A protected test object

- **WHEN** verified active requested retention alone prevents removal of an exact protected probe
- **THEN** the result is connected and PROTECTED without a cleanup warning or bypass

#### Scenario: The service lacks Object Lock

- **WHEN** a saved or unsaved test requests protection on a service without Object Lock, with any retention default or with unreadable configuration
- **THEN** the result is HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED` and saved settings stay unchanged

#### Scenario: A newer version with identical content exists

- **WHEN** an independent writer deliberately uploads identical bytes to the unique probe key before the read and only that newer version has the requested protection
- **THEN** verification of the original returned version fails and the newer version remains untouched

#### Scenario: Only the second file lacks the requested protection

- **WHEN** the ordinary probe passes but the multipart object lacks an immutable ID or the required verified retention
- **THEN** the saved or unsaved test returns `isConnected=false` with `OBJECT_LOCK_VERIFICATION_FAILED` without replay or bypass
- **AND** the result identifies the second verification with `multipartStage=READ_BACK` and provides a safe diagnostic separately from the lock guidance
- **AND** the first file's version and retention cannot establish protection for the second file

#### Scenario: Another writer replaces the multipart probe

- **WHEN** the multipart probe has a replaceable version and its content matches but its ownership value differs
- **THEN** the test fails and leaves the replacement untouched

#### Scenario: A suspended bucket returns the literal `null` ID

- **WHEN** a suspended bucket returns the literal `null` ID for an unprotected probe and the read by ID matches its content and ownership
- **THEN** the replaceable probe can pass without an immutable version, but cannot be deleted
- **AND** any returned version header must match the requested ID exactly once

#### Scenario: A version read appears successful

- **WHEN** a successful read by ID returns a version header
- **THEN** it must contain exactly one nonempty ID matching the requested ID, with matching bytes and exactly one matching owner
- **AND** an empty, repeated or conflicting header fails verification without another read or removal

#### Scenario: A version read returns 200 without a version header

- **WHEN** a service such as Garage returns HTTP 200 without a version header for an issued non-null ID
- **THEN** matching bytes and ownership suffice if protection was not requested and versioning is absent or unknown
- **AND** use that response once without reading again by key or treating the ID as verified

#### Scenario: A service issues an ID it cannot read

- **WHEN** a service such as R2 returns a structured HTTP 501 `NotImplemented` on an unprotected read by ID with no known history
- **THEN** read that key once and require the bytes and owner of that write
- **AND** each probe must try its own issued ID regardless of how the other probe passed, without replaying either upload

#### Scenario: A version must be confirmed

- **WHEN** a probe has an issued non-null ID and either protection was requested or versioning is known to be enabled or suspended
- **THEN** a missing response ID or unsupported version read fails without a key read or removal of that probe
- **AND** unverifiable requested protection returns `OBJECT_LOCK_VERIFICATION_FAILED`
- **AND** a structured HTTP 501 refusal on multipart readback retains the safe `NotImplemented` diagnostic

#### Scenario: An exact read fails for another reason

- **WHEN** a read is denied, times out, returns a malformed error, another code, different bytes or missing, duplicate or wrong ownership metadata
- **THEN** verification fails without reading the latest object or deleting that probe

# Spec Delta

## MODIFIED Requirements

### Requirement: An S3 connection test verifies the requested protection

Saved and draft S3 tests SHALL verify requested protection first and use fresh `connection-test-{uuid}` keys under the configured prefix. Try each issued ID first. Each read SHALL match the bytes and unique ownership metadata of its write. Only unprotected probes with no known version history may pass without confirming an issued non-null ID. Unverifiable protection SHALL fail the test. Removal refusal alone SHALL NOT fail it.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection and returns no ID
- **THEN** read by key and require matching content and ownership metadata
- **AND** if protection is requested instead, a missing or literal `null` write ID fails before readback

#### Scenario: A gateway cannot report versioning

- **WHEN** an unprotected test receives no IDs and bucket inspection is unsupported, denied or inconclusive
- **THEN** both probes can pass by key unless there is evidence of history
- **AND** missing or swapped ownership metadata fails the test

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the bucket omits a probe ID and Databasus has confirmed that versioning is enabled or suspended
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test verifies the written content without inspecting lock settings or sending retention headers
- **AND** refused removal alone does not fail the test

#### Scenario: A protected test object

- **WHEN** a test verifies a protected probe but cannot remove it
- **THEN** the refusal alone does not fail the test, no bypass is used and the test reports no cleanup warning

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

- **WHEN** an unprotected probe receives the literal `null` ID and its read by that ID returns matching content and ownership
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

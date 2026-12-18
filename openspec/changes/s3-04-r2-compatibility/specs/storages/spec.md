# Spec Delta

## MODIFIED Requirements

### Requirement: An S3 connection test verifies the requested protection

Saved and draft S3 tests SHALL verify protection first and use fresh `connection-test-{uuid}` keys under the configured prefix. Each read SHALL match the bytes and unique ownership metadata of its write. Try each issued ID first. Only a missing ID or structured 501 NotImplemented on that read permits reading by key, and only without requested protection or known version history. Unverifiable protection SHALL fail the test. Removal refusal alone SHALL NOT fail it.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection
- **THEN** the test can succeed by checking the unique key, content and ownership metadata
- **AND** a test requesting protection cannot succeed without verifying the exact protected version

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

#### Scenario: A version read appears successful

- **WHEN** a gateway returns matching bytes for an immutable ID
- **THEN** verification also requires the original owner and exactly one matching response version ID
- **AND** a mismatch fails without reading by key or deleting that probe

#### Scenario: A service issues an ID it cannot read

- **WHEN** the first version read qualifies for fallback on R2 or another service
- **THEN** the multipart probe must still try its own ID
- **AND** neither write is replayed

#### Scenario: An exact read fails for another reason

- **WHEN** a read is denied, times out or returns a malformed error, another code or different bytes
- **THEN** verification fails without reading the latest object

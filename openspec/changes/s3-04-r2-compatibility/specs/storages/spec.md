# Spec Delta

## MODIFIED Requirements

### Requirement: An S3 connection test verifies the requested protection

Saved and draft S3 tests SHALL use fresh `connection-test-{uuid}` keys under the configured prefix and verify requested protection before readback. Try each issued ID first. Without requested protection or known version history, a missing ID or an explicit 501 NotImplemented on that ID read SHALL permit verification by key on any host. Key reads require matching bytes and unique per-write metadata. Unverifiable protection SHALL fail. Removal refusal alone SHALL NOT fail the test.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection
- **THEN** the test can succeed by checking the unique key, content and ownership metadata
- **AND** a test requesting protection cannot succeed without verifying the exact protected version

#### Scenario: A gateway cannot report versioning

- **WHEN** a gateway omits version IDs, bucket inspection is unsupported, denied or inconclusive and there is neither requested protection nor evidence of version history
- **THEN** both saved and draft checks succeed if the ordinary and multipart reads each match their own bytes and ownership metadata
- **AND** missing metadata, the other write's token or different bytes fail the check
- **AND** neither probe verified by key is deleted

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

- **WHEN** a probe read requests an immutable ID and receives a successful response
- **THEN** success requires exactly one matching returned version ID, the written bytes and the unique ownership metadata of that write
- **AND** any mismatch fails verification without a key read or removal of that probe, including when a gateway returns a newer object with identical bytes

#### Scenario: A service issues an ID it cannot read

- **WHEN** R2 or another service returns an ID but rejects that probe's version read with 501 NotImplemented, without requested protection or known history
- **THEN** only that probe may be checked by key using its own content and ownership value
- **AND** the other upload must independently try its returned ID, even after the first read succeeded by key

#### Scenario: An exact read fails for another reason

- **WHEN** an ID read is denied, times out, returns a malformed error or a different error code, or a successful read returns different content
- **THEN** the check fails without substituting a read of the latest object
- **AND** a 501 NotImplemented cannot authorize fallback for a known versioned or suspended bucket or a protected write

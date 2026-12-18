# Spec Delta

## ADDED Requirements

### Requirement: S3 connection results distinguish cleanup from readback

Both saved and draft S3 tests SHALL return `cleanupStatus` after successful readback of both probes. Values are `VERIFIED`, `DENIED`, `UNVERIFIED` and `PROTECTED`. A cleanup limitation alone SHALL keep HTTP 200 and `isConnected=true`. Failed connection checks and other storage types SHALL omit this field. Cleanup diagnostics SHALL NOT expose provider content, keys or signed requests.

#### Scenario: Another provider passes or the S3 test fails

- **WHEN** a saved or draft test uses another provider or S3 readback fails
- **THEN** the existing result and its approval rules remain unchanged and cleanupStatus is absent

### Requirement: Cleanup outcomes have a stable priority

Databasus SHALL classify a refused delete of an exact probe version under verified, active requested retention as expected protection. Independent access denials take precedence, followed by incomplete evidence, expected protection and finally confirmed absence. An ordinary refusal SHALL NOT count as protection.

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

#### Scenario: Key reads succeed with unknown bucket history

- **WHEN** both writes pass by key but cleanup cannot establish ordinary mode or complete a version inventory
- **THEN** saved and draft checks return `isConnected=true` with UNVERIFIED, or DENIED on an explicit cleanup access refusal
- **AND** both views warn that expired backups may remain and saving the unchanged tested draft persists its settings

#### Scenario: Protection works as requested

- **WHEN** both probes have verified requested retention, discovery succeeds and only their exact version deletes return 403
- **THEN** PROTECTED explains the delay without a cleanup warning
- **AND** failed protection verification still blocks approval with the existing lock error

#### Scenario: Cleanup succeeds

- **WHEN** the service confirms safe removal and absence of both probes
- **THEN** VERIFIED reports success for this test without promising future deletion of historical backups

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

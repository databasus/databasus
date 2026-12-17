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

#### Scenario: An editor can write but deletion is forbidden

- **WHEN** a draft verifies both probes but storage explicitly denies cleanup access
- **THEN** the result reports DENIED and the editor warns that expired backups may remain while allowing save
- **AND** a saved check gives the same warning in the selected language

#### Scenario: The test cannot prove cleanup

- **WHEN** there is no independent denial and either removal is unsafe or cleanup evidence is incomplete, including a 204 with a surviving version
- **THEN** both views show UNVERIFIED as a localized warning without claiming deletion failed or blocking save
- **AND** a settings edit clears the result and invalidates save approval

#### Scenario: Protection works as requested

- **WHEN** both probes have verified requested retention, discovery succeeds and only their exact version deletes return 403
- **THEN** PROTECTED explains the delay without a cleanup warning
- **AND** failed protection verification still blocks approval with the existing lock error

#### Scenario: Cleanup succeeds

- **WHEN** the service confirms safe removal and absence of both probes
- **THEN** VERIFIED reports success for this test without promising future deletion of historical backups

## MODIFIED Requirements

### Requirement: An S3 connection test verifies the requested protection

Saved and draft tests SHALL use fresh `connection-test-{uuid}` keys in the prefix and verify each returned version ID. Only a verified R2 account meeting the R2 evidence rule may substitute a key read after a 501 NotImplemented version read. Other version read failures SHALL fail. Key reads require confirmed unversioned storage and no requested protection. Unverifiable protection SHALL fail. Removal refusal alone SHALL NOT fail. Never create markers or remove unowned probes.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection
- **THEN** the test can succeed by reading the unique key and verifying its content
- **AND** a test requesting protection cannot succeed without verifying the exact protected version

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the service omits the version ID and the bucket is not confirmed unversioned
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test verifies the written content without inspecting lock settings or sending retention headers
- **AND** refused removal alone does not fail the test

#### Scenario: A protected test object

- **WHEN** verified active requested retention alone prevents removal of an exact protected probe
- **THEN** the result is connected and PROTECTED without a cleanup warning or bypass
- **AND** an independent listing or deletion denial instead requires DENIED with a warning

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

#### Scenario: An ordinary R2 upload returns an internal ID

- **WHEN** a verified R2 account reports no accessible version history under the R2 evidence rule and rejects reading an issued ID as unimplemented
- **THEN** saved and draft S3 tests can verify both uploads by key, matching bytes and independent per-write metadata
- **AND** neither missing ownership nor denied access to a version authorizes success or removal

#### Scenario: The second R2 upload or verification fails

- **WHEN** the first R2 probe passes but the multipart probe fails during creation, part transfer or verification
- **THEN** neither probe key receives an object delete and only a known unfinished multipart session may be aborted

#### Scenario: A different service rejects a version read

- **WHEN** a service outside the R2 exception returns an ID but the version cannot be read
- **THEN** the check fails without substituting a read of the latest object

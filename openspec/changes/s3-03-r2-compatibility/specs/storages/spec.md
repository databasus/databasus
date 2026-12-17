# Spec Delta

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

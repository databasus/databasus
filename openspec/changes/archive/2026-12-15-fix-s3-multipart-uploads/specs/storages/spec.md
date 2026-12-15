# Spec Delta

## ADDED Requirements

### Requirement: S3 writes set the storage class only at creation

For backups, copies and connection tests, Databasus SHALL send a configured nonempty `x-amz-storage-class` unchanged on PutObject and CreateMultipartUpload. It SHALL omit the header on UploadPart and CompleteMultipartUpload. With no class or an empty class it SHALL omit the header throughout.

#### Scenario: An S3 service rejects creation headers on completion

- **WHEN** a backup or copy with class `GLACIER_IR` reaches a service that accepts that class but rejects it on completion
- **THEN** every multipart object starts with that class and completes without the header
- **AND** the final manifest uses the selected class and the file reads back intact

#### Scenario: The bucket chooses the class

- **WHEN** the class is absent or empty for a multipart backup or connection test
- **THEN** no request overrides the bucket's choice

### Requirement: S3 connection tests exercise both upload methods

Saved and unsaved S3 tests SHALL verify a small ordinary write and then a small multipart upload under distinct unique keys in the configured prefix, using the same settings. Success SHALL require reading back and matching both files, including when no class is specified. The first failed write or verification SHALL stop the test and return the failure through the existing connection result.

#### Scenario: Both uploads succeed

- **WHEN** the service accepts both writes and returns the correct content with any requested protection verified
- **THEN** the test reports success after completing and reading the multipart object
- **AND** it creates no backup, manifest or additional test object

#### Scenario: The single write or its verification fails

- **WHEN** the first write is rejected or its content cannot be verified
- **THEN** the test reports the failure without starting a multipart upload or substituting a class

#### Scenario: Only multipart fails

- **WHEN** the ordinary check succeeds but multipart initiation, part transfer, completion or readback fails
- **THEN** the test returns `isConnected=false` and reports the failure even with the default class
- **AND** the HTTP 200 result identifies the failed stage in `multipartStage` as `INITIATE`, `UPLOAD_PART`, `COMPLETE` or `READ_BACK`, respectively, and includes the safe provider diagnostic in `error`
- **AND** both views show translated guidance for that stage, with the diagnostic separate from the guidance and no claim that the storage was unreachable
- **AND** it preserves saved settings and secrets and never falls back to the ordinary check

#### Scenario: The result has no multipart failure

- **WHEN** a check succeeds, fails on the ordinary probe or tests another provider
- **THEN** the result omits `multipartStage`

#### Scenario: A multipart probe is interrupted

- **WHEN** a test has an upload ID and fails or times out before confirmed completion
- **THEN** Databasus makes a bounded attempt to abort that specific upload without replaying completion
- **AND** an abort failure does not hide the original error or authorize deleting any object by key

### Requirement: Probe writes do not replay uncertain commits

Each S3 test SHALL send each probe creation, part and completion request at most once, including when no minimum is requested. A lost commit response SHALL fail the check without any automatic replay or speculative removal.

#### Scenario: A versioned bucket commits the ordinary probe and drops the reply

- **WHEN** a versioned bucket with default retention stores the ordinary PUT and loses its response during a test without an explicit minimum
- **THEN** the check fails after one PUT, only one version remains and no multipart upload or removal starts

### Requirement: Multipart diagnostics protect secrets

Saved and unsaved results SHALL identify the failed stage and preserve the provider diagnostic when safe. Diagnostics and logs SHALL exclude credentials, request headers and signed URLs. If no safe provider message exists, the result SHALL give a safe reason for the failure. Failures to establish requested protection SHALL keep `OBJECT_LOCK_VERIFICATION_FAILED` and the existing protection guidance.

#### Scenario: The provider echoes a credential during completion

- **WHEN** a completion error contains a signed request or credentials
- **THEN** the result still identifies `COMPLETE` and provides a safe diagnostic without exposing the sensitive data to the caller, screen or logs

## MODIFIED Requirements

### Requirement: An S3 connection test verifies the requested protection

Saved and unsaved tests SHALL verify each distinct probe by returned version ID when available. Without an ID they SHALL read by unique key only on confirmed unversioned storage without requested protection. Unverifiable requested protection SHALL fail the test. A refused removal alone SHALL NOT fail a test. Tests SHALL NOT create markers or remove probes without verified ownership.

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
- **THEN** the refusal alone does not fail the test, no bypass is used and the interface explains that the object may need later cleanup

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

### Requirement: The test action discloses persistent files

Both S3 test actions SHALL warn that up to two test files may remain even without a minimum. Protected probes SHALL require one confirmation covering both files and naming the bucket and minimum days. Both views SHALL translate lock failures by code. The editor SHALL show them by the test action. Unsaved probes SHALL send only the confirmed draft. Edits SHALL revoke confirmation and prior approval.

#### Scenario: Invalid protection period

- **WHEN** an editor tries to collapse Advanced settings while the duration is invalid
- **THEN** the disclosure is disabled and the field and validation error remain visible

#### Scenario: Refresh a stale confirmation

- **WHEN** a saved probe is rejected because the settings changed
- **THEN** a neutral status explains that settings are refreshing, then the refreshed settings show a neutral notice and the user can confirm them again
- **AND** a failed refresh offers Retry and prevents testing and editing until the settings load
- **AND** during a retry the refresh status replaces the previous error and Retry button
- **AND** the settings editor cannot open during a saved S3 test
- **AND** an open rename cannot be saved while the S3 test is pending, keeps its draft name through a conflict and saves it with the refreshed settings

#### Scenario: A viewer cancels the saved test

- **WHEN** a viewer cancels confirmation of a protected probe
- **THEN** no request is sent and no file is created

#### Scenario: An editor tests an unsaved duration

- **WHEN** an editor opens the confirmation for an unsaved test with a 30-day minimum
- **THEN** the primary action names the protected test files and the dialog explains that both files can remain protected for at least 30 days even if the editor later cancels editing

#### Scenario: The draft changes before submission

- **WHEN** an editor confirms 30 days for bucket A and changes the bucket to B or changes the duration before dispatch
- **THEN** the stale confirmation sends nothing and the editor must test the new draft with fresh confirmation before saving

#### Scenario: Testing without a requested minimum

- **WHEN** a member views either S3 test action without an explicit minimum
- **THEN** the warning explains that up to two files may remain and no protected-write confirmation is required

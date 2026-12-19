# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup determines connection approval

After both reads, saved and draft S3 tests SHALL return HTTP 200 with `isConnected=true` only after confirming removal of both probes without a requested minimum or protection of both versions under the rules below. Other cleanup outcomes SHALL return HTTP 200 with `isConnected=false` and a safe reason in `error`. Both views SHALL show the failure. Only a successful test of the current settings SHALL enable saving the draft. The response fields stay unchanged.

#### Scenario: An ordinary test completes

- **WHEN** no retention was requested and fresh listings confirm both probes and the original multipart upload are gone after successful deletion
- **THEN** both operations report success without an error and the editor allows saving the tested draft

#### Scenario: Cleanup fails after both reads

- **WHEN** deletion is unsafe or refused, or cleanup cannot be confirmed
- **THEN** both operations report a cleanup error without a multipart stage or a protection failure code
- **AND** `error` names the failed operation and advises checking storage permissions before retesting if access was denied, or checking the storage first if cleanup is uncertain
- **AND** the existing alert shows this diagnostic inline after the shared localized prefix
- **AND** the editor keeps the draft for retesting without offering Save and the saved check leaves settings unchanged

#### Scenario: The bucket rejects cleanup

- **WHEN** a verified probe on unversioned storage cannot be removed
- **THEN** the test fails without retrying the upload

#### Scenario: Protection does not explain another failure

- **WHEN** both versions have verified active retention but a listing is denied or incomplete, either version is missing or the original upload remains
- **THEN** both operations fail the test even though retention was verified

### Requirement: Generic storage test failures

For every storage provider, saved and draft tests SHALL introduce a generic failure with the localized equivalent of `Storage test failed: {{error}}`. The diagnostic SHALL remain unchanged.

#### Scenario: A test fails after connecting

- **WHEN** the storage accepts a connection but a later operation fails with a generic test error
- **THEN** the message identifies the failed test and includes the reason without claiming that the storage was unreachable

### Requirement: Cleanup errors protect storage credentials

Cleanup diagnostics SHALL identify the failed operation, distinguish denied access from an inconclusive check and omit provider response content, object keys, credentials and signed requests.

#### Scenario: A cleanup refusal echoes a secret

- **WHEN** a listing or deletion error contains credentials or a signed URL
- **THEN** the response and logs omit those details

## MODIFIED Requirements

### Requirement: S3 connection tests exercise both upload methods

Each saved or draft S3 test SHALL create one fresh `connection-test-{uuid}/` prefix under the configured prefix. It SHALL verify a small ordinary write to `single` then a small multipart upload to `multipart` with the same settings and no ownership token. Success SHALL require matching both reads and satisfying `storage-file-cleanup`, including with no class specified. The first failed write or verification SHALL stop the test and return the failure through the existing connection result.

#### Scenario: Both uploads succeed

- **WHEN** the service accepts both writes and returns the correct content with any requested protection verified
- **THEN** the test checks cleanup before reporting success
- **AND** both keys share the same run UUID and every subsequent or concurrent test uses a different UUID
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

### Requirement: An S3 connection test verifies the requested protection

Saved and draft S3 tests SHALL verify requested protection first. Try each issued ID first. Each read SHALL match the written bytes. Only probes with neither a requested minimum nor known version history may pass without confirming an issued non-null ID. Unverifiable requested protection SHALL fail the test. Without a minimum, confirmed removal of both probes can substitute for unverifiable inherited retention.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection and returns no ID
- **THEN** read by key and require matching content
- **AND** if protection is requested instead, a missing or literal `null` write ID fails before readback

#### Scenario: A gateway cannot report versioning

- **WHEN** an unprotected test receives no IDs and bucket inspection is unsupported, denied or inconclusive
- **THEN** each read by key can pass with matching bytes, but unknown history at cleanup fails the test without deleting either key
- **AND** different bytes fail the check

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the bucket omits a probe ID and Databasus has confirmed that versioning is enabled or suspended
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test sends no retention headers and requires no bucket lock configuration lookup
- **AND** the test accepts inherited COMPLIANCE or GOVERNANCE only with a future retention deadline on each confirmed immutable version, under the same listing rules as requested protection

#### Scenario: Inherited protection cannot be verified

- **GIVEN** no minimum was requested
- **WHEN** either probe lacks a confirmed immutable ID or its retention is absent, expired, unreadable or ambiguous
- **THEN** neither a bucket default nor protection on a different version establishes active retention for that probe
- **AND** the test can pass only through confirmed removal of both probes

#### Scenario: Retention inspection is denied but removal succeeds

- **GIVEN** no minimum was requested and retention inspection is denied for both exact versions
- **WHEN** both deletions succeed and fresh listings confirm both versions and the original multipart upload are gone
- **THEN** saved and draft tests report success

#### Scenario: Only one probe remains protected

- **WHEN** only one probe has verified active inherited retention
- **THEN** the test leaves that version untouched and attempts removal of the other probe only if safe
- **AND** the test fails with a cleanup error without confirmation listings

#### Scenario: A protected test object

- **WHEN** both exact versions have verified active retention and fresh listings confirm the protected versions remain without the original upload
- **THEN** the test succeeds without attempting to delete either version
- **AND** an explicit minimum still requires verified COMPLIANCE for at least that period on each version and a bucket without a default

#### Scenario: The service lacks Object Lock

- **WHEN** a saved or unsaved test requests protection on a service without Object Lock, with any retention default or with unreadable configuration
- **THEN** the result is HTTP 200 with `isConnected=false` and `failureCode=OBJECT_LOCK_VERIFICATION_FAILED` and saved settings stay unchanged

#### Scenario: A newer version with identical content exists

- **WHEN** the returned version lacks the requested protection and only a newer version with identical bytes has it
- **THEN** verification of the original returned version fails and the newer version remains untouched

#### Scenario: Only the second file lacks the requested protection

- **WHEN** the ordinary probe passes but the multipart object lacks an immutable ID or the required verified retention
- **THEN** the saved or unsaved test returns `isConnected=false` with `OBJECT_LOCK_VERIFICATION_FAILED` without replay or bypass
- **AND** the result identifies the second verification with `multipartStage=READ_BACK` and provides a safe diagnostic separately from the lock guidance
- **AND** the first file's version and retention cannot establish protection for the second file
- **AND** the test makes no attempt to delete the protected first version

#### Scenario: Another writer replaces the multipart probe

- **WHEN** another writer overwrites the unversioned multipart key with identical bytes before readback
- **THEN** readback cannot distinguish the replacement and the usual key deletion rules apply

#### Scenario: A suspended bucket returns the literal `null` ID

- **WHEN** a suspended bucket returns the literal `null` ID for an unprotected probe and the read by ID matches its content
- **THEN** readback can pass, but the replaceable version stays untouched and the test fails
- **AND** any returned version header must match the requested ID exactly once

#### Scenario: A version read appears successful

- **WHEN** a successful read by ID returns a version header
- **THEN** it must contain exactly one nonempty ID matching the requested ID and the response body must match the written bytes
- **AND** an empty, repeated or conflicting header fails verification without another read or removal

#### Scenario: A version read returns 200 without a version header

- **WHEN** a service such as Garage returns HTTP 200 without a version header for an issued non-null ID
- **THEN** matching bytes suffice for readback if protection was not requested and versioning is absent or unknown
- **AND** use that response once without reading again by key or treating the ID as verified

#### Scenario: A service issues an ID it cannot read

- **WHEN** a service such as R2 returns a structured HTTP 501 `NotImplemented` on an unprotected read by ID with no known history
- **THEN** read that key once and require the bytes of that write
- **AND** each probe must try its own issued ID regardless of how the other probe passed, without replaying either upload

#### Scenario: A version must be confirmed

- **WHEN** a probe has an issued non-null ID and either protection was requested or versioning is known to be enabled or suspended
- **THEN** a missing response ID or unsupported version read fails without a key read or removal of that probe
- **AND** unverifiable requested protection returns `OBJECT_LOCK_VERIFICATION_FAILED`
- **AND** a structured HTTP 501 refusal on multipart readback retains the safe `NotImplemented` diagnostic

#### Scenario: An exact read fails for another reason

- **WHEN** a read is denied, times out, returns a malformed error, another code or different bytes
- **THEN** verification fails without reading the latest object or deleting that probe

## REMOVED Requirements

### Requirement: Replaceable probes require independent ownership checks

**Reason**: Both probe keys share a fresh random prefix reserved for that test. The test no longer detects a same-content overwrite of a replaceable probe.

**Migration**: Keep other writers off test keys for the entire check. No stored settings change. The cleanup rules for unversioned keys and suspended buckets still apply.

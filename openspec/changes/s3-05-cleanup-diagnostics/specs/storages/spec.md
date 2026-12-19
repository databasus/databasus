# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup determines connection approval

After both reads, saved and draft S3 tests SHALL return HTTP 200 with `isConnected=true` only after confirming removal of both probes without a requested minimum or protection of both versions under the rules below. Other cleanup outcomes SHALL return HTTP 200 with `isConnected=false` and a safe reason in `error`. Both views SHALL show the failure. Only a successful test of the current settings SHALL enable saving the draft. The response fields stay unchanged.

#### Scenario: An editor chooses a protection period

- **WHEN** the editor shows the Backup lock field
- **THEN** it explains that a minimum requires a bucket without a default protection period
- **AND** leaving it empty uses bucket rules without requesting or verifying a minimum
- **AND** the field visibly warns that even administrators cannot remove protected files early and that clearing days or cancelling edits leaves existing locks in place, including after the editor clears the field

#### Scenario: An ordinary test completes

- **WHEN** no retention was requested and fresh listings confirm both probes and the original multipart upload are gone after successful deletion
- **THEN** both operations report success without an error and the editor allows saving the tested draft

#### Scenario: Cleanup fails after both reads

- **WHEN** deletion is unsafe, a refusal lacks verified active retention or cleanup cannot be confirmed
- **THEN** both operations report a cleanup error without a multipart stage or a protection failure code
- **AND** both views show a neutral localized failure message and retry guidance separately from the safe diagnostic, without assuming a permission or connectivity problem
- **AND** the editor keeps the draft for retesting without offering Save and the saved check leaves settings unchanged

#### Scenario: Protection does not explain another failure

- **WHEN** both protected deletes return 403 but a listing is denied or incomplete, or the original upload remains
- **THEN** both operations fail the test even though retention was verified

#### Scenario: An active lock fails to prevent removal

- **WHEN** the service accepts deletion of either version under verified active requested retention
- **THEN** both operations fail with `OBJECT_LOCK_VERIFICATION_FAILED` even if both files disappear

### Requirement: Cleanup errors protect storage credentials

Cleanup diagnostics SHALL identify the failed operation, distinguish denied access from an inconclusive check and omit provider response content, object keys, credentials and signed requests.

#### Scenario: A cleanup refusal echoes a secret

- **WHEN** a listing or deletion error contains credentials or a signed URL
- **THEN** the response and logs omit those details

## MODIFIED Requirements

### Requirement: S3 connection tests exercise both upload methods

Saved and unsaved S3 tests SHALL verify a small ordinary write and then a small multipart upload under distinct unique keys in the configured prefix, using the same settings. Success SHALL require matching both reads and satisfying the probe cleanup rules in `storage-file-cleanup`, including when no class is specified. The first failed write or verification SHALL stop the test and return the failure through the existing connection result.

#### Scenario: Both uploads succeed

- **WHEN** the service accepts both writes and returns the correct content with any requested protection verified
- **THEN** the test checks cleanup before reporting success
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

Saved and draft S3 tests SHALL verify requested protection first and use fresh `connection-test-{uuid}` keys under the configured prefix. Try each issued ID first. Each read SHALL match the bytes and unique ownership metadata of its write. Only unprotected probes with no known version history may pass readback without confirming an issued non-null ID. Unverifiable protection SHALL fail the test.

#### Scenario: An unversioned service returns no version ID

- **WHEN** a confirmed unversioned service accepts a probe without explicit protection and returns no ID
- **THEN** read by key and require matching content and ownership metadata
- **AND** if protection is requested instead, a missing or literal `null` write ID fails before readback

#### Scenario: A gateway cannot report versioning

- **WHEN** an unprotected test receives no IDs and bucket inspection is unsupported, denied or inconclusive
- **THEN** each read by key can pass with matching bytes and ownership, but unknown history at cleanup fails the test without deleting either key
- **AND** missing metadata, the other write's token or different bytes fail the check

#### Scenario: No version ID on potentially versioned storage

- **WHEN** the bucket omits a probe ID and Databasus has confirmed that versioning is enabled or suspended
- **THEN** verification fails without a key-only read or delete and the connection outcome is unsuccessful

#### Scenario: A probe without an explicit minimum

- **WHEN** a saved or unsaved S3 test has no minimum and the bucket applies its own retention
- **THEN** the test sends no retention headers and requires no bucket lock configuration lookup
- **AND** after a 403 on each exact version, the test accepts active COMPLIANCE or GOVERNANCE retention confirmed on each of those versions under the same listing rules as requested protection

#### Scenario: An unexplained refusal

- **WHEN** a delete returns 403 without a requested minimum and either version lacks a confirmed immutable ID or its retention is absent, expired, unreadable or ambiguous
- **THEN** the test fails with a cleanup error even if the bucket has a default or a different version is protected

#### Scenario: Only one probe remains protected

- **WHEN** no minimum was requested and one delete succeeds while the other returns 403 under inherited retention
- **THEN** the test fails without inspecting retention or listing for confirmation because neither outcome applies to both probes

#### Scenario: A protected test object

- **WHEN** both exact versions have verified active retention, both deletes return 403 and fresh listings confirm the protected versions remain without the original upload
- **THEN** the test succeeds without bypassing protection
- **AND** an explicit minimum still requires verified COMPLIANCE for at least that period on each version and a bucket without a default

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
- **THEN** readback can pass, but the replaceable version stays untouched and the test fails
- **AND** any returned version header must match the requested ID exactly once

#### Scenario: A version read appears successful

- **WHEN** a successful read by ID returns a version header
- **THEN** it must contain exactly one nonempty ID matching the requested ID, with matching bytes and exactly one matching owner
- **AND** an empty, repeated or conflicting header fails verification without another read or removal

#### Scenario: A version read returns 200 without a version header

- **WHEN** a service such as Garage returns HTTP 200 without a version header for an issued non-null ID
- **THEN** matching bytes and ownership suffice for readback if protection was not requested and versioning is absent or unknown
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

### Requirement: Replaceable probes require independent ownership checks

A literal `null` version ID and an unversioned key SHALL be treated as replaceable. Ordinary tests SHALL check a unique per-write ownership value independent of the content. They SHALL skip deletion if ownership cannot be established. After verification they SHALL attempt removal as specified in `storage-file-cleanup`. Identical bytes alone SHALL NOT establish ownership.

#### Scenario: A suspended bucket replaces the probe

- **WHEN** another writer replaces the null version with identical bytes but different ownership metadata before verification
- **THEN** verification fails and the replacement remains untouched

#### Scenario: The bucket rejects cleanup

- **WHEN** a verified probe on unversioned storage cannot be removed
- **THEN** the test fails without retrying the upload

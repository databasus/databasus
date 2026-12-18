# Spec Delta

## ADDED Requirements

### Requirement: R2 signing and cleanup use separate evidence

Databasus SHALL default the signing region to `auto` only for an R2 account endpoint at the root of a certificate-verified HTTPS URL on port 443 with exactly 32 hexadecimal digits followed by `.r2.cloudflarestorage.com`. This identity and unsupported operations SHALL NOT establish absent versioning, authorize key deletion or satisfy protection.

#### Scenario: An account bucket rejects signed version inspection

- **WHEN** the default R2 account endpoint rejects the signed versioning query with 400 InvalidArgument for X-Amz-Algorithm and returns 501 NotImplemented for version listing
- **THEN** preflight fails and cleanup stays pending across restarts without key deletion or confirmation of absence, even with empty current listings
- **AND** after both uploads verify by key, neither probe receives an object DELETE request

#### Scenario: No signing region is configured

- **WHEN** the verified R2 endpoint has no configured region
- **THEN** S3 requests use `auto` without bucket location discovery and an explicit region still takes precedence

#### Scenario: An endpoint resembles R2

- **WHEN** the same errors occur on a different host, a gateway path, a nondefault port, an insecure connection or a connection with certificate checks disabled
- **THEN** the R2 region default does not apply and those errors grant no permission to delete by key

#### Scenario: The evidence changes

- **WHEN** access is denied, a response is malformed, version history appears or protection was requested
- **THEN** the endpoint identity cannot establish absence or satisfy protection

## MODIFIED Requirements

### Requirement: Uncertain S3 deletion stays pending

Preserve the existing Garage and Neon rules below. Otherwise failed, denied, ambiguous or incomplete lookups SHALL NOT establish absent versioning, including paired R2 errors. Cleanup SHALL preserve mandatory version scans, never substitute key deletion for a failed required version operation, retry unconfirmed removal across restarts and reconfirm unversioned status after the final ordinary listing before accepting absence.

#### Scenario: Garage or Neon reports unsupported versioning

- **WHEN** a certificate-verified HTTPS bucket versioning query returns structured 501 NotImplemented with a Server header starting with `Garage/2.` or from a host containing `.storage.` and ending in `.neon.tech`
- **THEN** the existing ordinary path remains available without version listing unless history, markers or a mandatory version scan preclude it
- **AND** only the verified Neon endpoint may omit the multipart listing prefix and every returned key must still match

#### Scenario: Pagination cannot prove absence

- **WHEN** a listing repeats identity or continuation fields, omits a valid truncation flag or reports a final page with a continuation
- **THEN** the request stays pending

#### Scenario: A batch succeeds only in part

- **WHEN** the service accepts a batch but refuses a version or verification finds residual state
- **THEN** the obligation stays pending with a sanitized cause
- **AND** a later pass can finish without recreating already removed versions or markers

#### Scenario: Version access is unavailable

- **WHEN** neither bucket inspection nor a trustworthy version inventory establishes a safe deletion path
- **THEN** cleanup leaves the request pending and issues no key-only delete

#### Scenario: An upgrade finds outstanding work

- **WHEN** the first cleanup pass after an upgrade processes an existing obligation
- **THEN** the same permanent removal rules apply without discovering or deleting unrelated orphan keys

#### Scenario: Version listing is sufficient

- **WHEN** bucket inspection is denied but a complete version inventory identifies the owned versions
- **THEN** cleanup removes those versions by ID and verifies absence

#### Scenario: A crash occurs after the final deletion

- **WHEN** bucket inspection remains denied but the retry confirms a complete empty version inventory and no unfinished uploads for the file
- **THEN** the obligation completes without another delete request

#### Scenario: An R2 error has the expected status but a different meaning

- **WHEN** InvalidArgument names a parameter other than X-Amz-Algorithm or the 501 version listing carries a different error code
- **THEN** neither ordinary deletion nor proof of absence by key is authorized

### Requirement: A connection check owns only its probe version

Cleanup SHALL delete only the verified immutable version by ID at the written key in the configured prefix. Its read must confirm the returned ID, bytes and unique write metadata. It SHALL never create markers or remove probes read by key, literal `null` versions or unsupported IDs, even after a later failure. Readback SHALL NOT establish bucket history or authorize backup removal. A removal refusal SHALL leave successful verification unchanged.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A gateway ignores the version parameter

- **WHEN** a version read returns identical replacement bytes but the response version ID is missing, duplicated or different, or the ownership value is missing or different
- **THEN** the probe fails without retrying by key or deleting the unverified object

#### Scenario: A writer replaces a probe after verification

- **WHEN** a writer overwrites an unversioned or null version with identical content after readback
- **THEN** cleanup leaves the replacement untouched and the successful test result stands

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker

#### Scenario: Probe removal is unsafe

- **WHEN** a bucket with known version history returns no version ID for a probe
- **THEN** verification fails, cleanup issues no delete request and earlier probes remain untouched

#### Scenario: Readback succeeds while bucket history is unknown

- **WHEN** ownership is verified by key but neither ordinary mode nor a complete version inventory can be established
- **THEN** the connection check leaves that probe intact and backup cleanup stays pending without a key-only delete

#### Scenario: The second upload or verification fails

- **WHEN** the first probe passed by key and the multipart upload or its verification fails or is cancelled
- **THEN** neither object receives a delete and only the known unfinished multipart session may be aborted

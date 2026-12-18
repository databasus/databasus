# Spec Delta

## ADDED Requirements

### Requirement: R2 cleanup verifies the destination

The R2 cleanup exception SHALL apply only at the root of a certificate-verified HTTPS endpoint on port 443 with exactly 32 hexadecimal digits followed by `.r2.cloudflarestorage.com`. Neither this identity nor unsupported operations alone SHALL authorize deletion or satisfy protection.

#### Scenario: No independent inventory is available

- **WHEN** the default R2 account endpoint rejects the signed versioning query with 400 InvalidArgument for X-Amz-Algorithm and returns 501 NotImplemented for version listing without independent R2 evidence
- **THEN** preflight fails and cleanup stays pending across restarts without key deletion or confirmation of absence, even with empty current listings
- **AND** after both uploads verify by key, neither probe receives an object DELETE request

#### Scenario: An endpoint resembles R2

- **WHEN** the same errors occur on a different host, a gateway path, a nondefault port, an insecure connection or a connection with certificate checks disabled
- **THEN** those errors grant no permission to delete by key

#### Scenario: The evidence changes

- **WHEN** access is denied, a response is malformed, version history appears or protection was requested
- **THEN** the endpoint identity cannot establish absence or satisfy protection

### Requirement: R2 cleanup requires an authoritative object inventory

Only the verified account endpoint with fresh signed confirmation of the same bucket’s `auto` location and complete, strongly consistent object and upload listings SHALL qualify for R2’s irreversible key deletion contract when the two version operations are unavailable. History, markers, mandatory version scans or requested protection SHALL preclude this path. No region value alone SHALL prove absence of history.

#### Scenario: An ordinary R2 backup can be removed

- **WHEN** the verified bucket reports 400 InvalidArgument for X-Amz-Algorithm and 501 NotImplemented for version listing and the independent R2 evidence is complete
- **THEN** preflight passes and cleanup may remove only owned keys and uploads
- **AND** success requires fresh complete empty listings for the file and renewed bucket confirmation after the final listing

#### Scenario: One file has several objects

- **WHEN** preflight or a cleanup attempt starts, including after a restart
- **THEN** confirm the bucket location at the start and again after the final listing, without repeating the location lookup per key
- **AND** before each key deletion reconfirm the versioning mode and stop if it changes or becomes uncertain

#### Scenario: The independent evidence changes

- **WHEN** the location is missing, denied, ambiguous or different, a listing is incomplete, a delete is refused or a version or marker appears
- **THEN** stop ordinary removal and keep cleanup pending across restarts without claiming absence
- **AND** retain any mandatory version scan even if the R2 evidence later returns

### Requirement: R2 bucket lock refusals leave cleanup pending

For ordinary R2 objects, Databasus SHALL rely on R2 to enforce native bucket locks at deletion. Neither manual deletion nor retention nor background cleanup SHALL probe for those locks. This exception to `backup-deletion-protection` applies only to native R2 bucket locks. S3 Object Lock and inventory checks SHALL remain in force.

#### Scenario: R2 refuses a deletion after catalog removal

- **WHEN** R2 returns 409 `ObjectLockedByBucketPolicy` for a key after another part was deleted
- **THEN** cleanup stops for that file, reports a deletion error and keeps the request pending across restarts
- **AND** the backup stays out of the catalog and deleted parts remain deleted

#### Scenario: The lock expires

- **WHEN** a later attempt repeats discovery and R2 permits deletion
- **THEN** cleanup removes the remaining owned objects and confirms absence before completing

## MODIFIED Requirements

### Requirement: Uncertain S3 deletion stays pending

Preserve the Garage and Neon rules below and the independent R2 inventory requirement. Failed, denied, ambiguous or incomplete lookups alone SHALL NOT establish absent versioning. Cleanup SHALL preserve mandatory version scans, never substitute key deletion for a failed required version operation, retry unconfirmed removal across restarts and reconfirm unversioned status after the final ordinary listing before accepting absence.

#### Scenario: Garage or Neon reports unsupported versioning

- **WHEN** a certificate-verified HTTPS bucket versioning query returns structured 501 NotImplemented with a Server header starting with `Garage/2.` or from a host containing `.storage.` and ending in `.neon.tech` with an empty or `/` endpoint path
- **THEN** the existing ordinary path remains available without version listing unless history, markers or a mandatory version scan preclude it
- **AND** only that verified Neon endpoint with an empty or `/` path may omit the multipart listing prefix and every returned key must still match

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

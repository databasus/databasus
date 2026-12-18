# Spec Delta

## ADDED Requirements

### Requirement: R2 cleanup verifies the destination

The R2 exception SHALL apply only at the root of a certificate-verified HTTPS endpoint on port 443 with exactly 32 hexadecimal digits followed by `.r2.cloudflarestorage.com`. It SHALL require a signed bucket versioning query rejected with 400 InvalidArgument naming X-Amz-Algorithm, R2's irreversible deletion and strongly consistent listing guarantees, complete object and multipart inventories and no requested protection, known history, markers or mandatory version scan.

#### Scenario: An ordinary R2 backup can be removed

- **WHEN** the bucket meets the R2 conditions
- **THEN** read-only preflight and cleanup may use ordinary listings without an extra version listing or location check
- **AND** cleanup removes only owned keys and uploads, checks mode before each key deletion and confirms absence with fresh complete empty listings and a final mode check

#### Scenario: The exception cannot establish safe removal

- **WHEN** the endpoint fails verification, the error names another parameter, inspection is denied or malformed, a listing is incomplete or evidence changes
- **THEN** the exception authorizes neither deletion nor confirmation of absence, even after restart
- **AND** any mandatory version scan remains required

### Requirement: R2 bucket lock refusals leave cleanup pending

R2 SHALL enforce native bucket locks at deletion. Manual deletion, retention and cleanup SHALL skip native lock probes. This exception to `backup-deletion-protection` leaves S3 Object Lock and inventory checks in force.

#### Scenario: A lock blocks part of a file

- **WHEN** verified R2 returns 409 `ObjectLockedByBucketPolicy` after deleting another part
- **THEN** cleanup stops for the file, reports the refusal and keeps the request pending across restarts without restoring the catalog entry or deleted parts
- **AND** after release a fresh scan permits removal of remaining owned objects and confirmation of absence
- **AND** an ambiguous 409 still requires version discovery

## MODIFIED Requirements

### Requirement: Uncertain S3 deletion stays pending

Failed, denied, ambiguous or incomplete lookups alone SHALL NOT establish absent versioning. Only the documented Garage, Neon and R2 exceptions allow ordinary inventory on unsupported versioning. Cleanup SHALL preserve mandatory version scans, never substitute key deletion for a failed required version operation, retry unconfirmed removal across restarts and reconfirm unversioned status after the final ordinary listing before accepting absence.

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

### Requirement: A connection check owns only its probe version

Cleanup SHALL attempt removal only by verified immutable version ID at the written key in the configured prefix. It SHALL never create markers or remove probes read by key, literal `null` versions or unsupported IDs, even after a later failure. Readback SHALL NOT establish bucket history or authorize backup removal. A removal refusal SHALL leave successful verification unchanged.

#### Scenario: Removal of an unprotected probe is allowed

- **WHEN** a verified probe has an immutable version ID and removal is allowed
- **THEN** the probe disappears without creating a marker or removing any other version

#### Scenario: A writer replaces a probe after verification

- **WHEN** a writer overwrites an unversioned or null version with identical content after readback
- **THEN** cleanup leaves the replacement untouched and the successful test result stands

#### Scenario: Concurrent probes remain isolated

- **WHEN** concurrent tests write to an unversioned bucket or a suspended bucket returning the null ID
- **THEN** each check uses a different key and never removes the other probe or creates a marker

#### Scenario: Probe removal is unsafe

- **WHEN** a bucket with known version history returns no version ID for a probe
- **THEN** verification fails, cleanup issues no delete request and earlier probes remain untouched

#### Scenario: A probe passes by key

- **WHEN** verification succeeds by key and the second upload succeeds, fails or is cancelled
- **THEN** cleanup leaves every key-verified probe untouched and may abort only the known unfinished upload
- **AND** without independent evidence for safe removal, backup cleanup stays pending

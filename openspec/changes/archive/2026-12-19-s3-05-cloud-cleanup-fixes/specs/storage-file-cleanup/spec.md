# Spec Delta

## ADDED Requirements

### Requirement: S3 distinguishes an unset protection policy from a missing version

For a version-specific legal hold or retention lookup, deletion preflight and cleanup SHALL accept HTTP 400 or 404 with an unambiguous S3 error code `NoSuchObjectLockConfiguration` as evidence that only the queried policy is unset. Neither operation SHALL infer version absence, bucket configuration or permission to bypass other protection checks from this error.

#### Scenario: An unlocked AWS version has neither policy

- **WHEN** both lookups for the only version of an otherwise eligible backup return 404 with that code
- **THEN** read-only preflight permits removal and cleanup deletes the exact version and verifies absence without creating a marker

#### Scenario: A version has retention but no legal hold

- **WHEN** legal hold returns that 404 and the version has active retention
- **THEN** preflight blocks removal and cleanup preserves the whole file until retention expires and a fresh check succeeds

#### Scenario: A 404 cannot establish an unset policy

- **WHEN** a policy lookup returns a missing key or version, an incomplete error, conflicting codes or another 404
- **THEN** preflight blocks removal and cleanup makes no committed deletion on that evidence
- **AND** a missing version requires fresh discovery

### Requirement: Neon multipart ownership survives concurrent uploads

Only when a verified Neon endpoint omits the multipart response prefix SHALL preflight and cleanup accept well-formed uploads outside the requested prefix. Both SHALL validate every page and count only uploads for the exact base key, manifest and numbered chunks. Only cleanup may abort those uploads. This exception SHALL NOT apply to object or version listings or override mandatory history checks.

#### Scenario: Another backup is uploading

- **WHEN** a prefixless Neon multipart listing contains unrelated uploads on the first page and an owned upload on a later page
- **THEN** preflight permits an otherwise eligible deletion without mutations
- **AND** cleanup follows the continuation even when it names a neighbor, aborts only the owned upload and removes only the target file
- **AND** confirmed absence of the target completes cleanup while the neighbor remains intact

#### Scenario: A listing cannot establish ownership

- **WHEN** a supplied prefix conflicts, an upload lacks its key or ID, pagination is incomplete or a scoped response includes a key outside its prefix
- **THEN** preflight and cleanup reject the inventory before aborting uploads or deleting objects

## MODIFIED Requirements

### Requirement: Uncertain S3 deletion stays pending

Failed, denied, ambiguous or incomplete lookups alone SHALL NOT establish absent versioning. Only the documented Garage, Neon and R2 exceptions allow ordinary inventory on unsupported versioning. Cleanup SHALL preserve mandatory version scans, never substitute key deletion for a failed required version operation, retry unconfirmed removal across restarts and reconfirm unversioned status after the final ordinary listing before accepting absence.

#### Scenario: Garage or Neon reports unsupported versioning

- **WHEN** a certificate-verified HTTPS bucket versioning query returns structured 501 NotImplemented with a Server header starting with `Garage/2.` or from a host containing `.storage.` and ending in `.neon.tech` with an empty or `/` endpoint path
- **THEN** the existing ordinary path remains available without version listing unless history, markers or a mandatory version scan preclude it
- **AND** only that verified Neon endpoint with an empty or `/` path may omit the multipart listing prefix. In that case the Neon multipart ownership rule applies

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

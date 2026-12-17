# Spec Delta

## ADDED Requirements

### Requirement: R2 evidence for ordinary S3 operations

Databasus SHALL apply the R2 exception only to the root of a certificate-verified HTTPS endpoint on port 443 whose host is exactly 32 hexadecimal digits followed by `.r2.cloudflarestorage.com`. Ordinary mode requires documented absence of versioning and both unsupported responses below. Internal upload IDs are replaceable and SHALL NOT authorize probe deletion. The exception SHALL NOT override version history, protection, markers or uncertain deletion.

#### Scenario: An account bucket rejects signed version inspection

- **WHEN** the default R2 account endpoint rejects the signed versioning query with 400 InvalidArgument for X-Amz-Algorithm and returns 501 NotImplemented for version listing
- **THEN** ordinary preflight and cleanup can use complete key and multipart listings and must repeat the evidence check before accepting absence
- **AND** after both uploads verify by key, neither probe receives an object DELETE request

#### Scenario: No signing region is configured

- **WHEN** the verified R2 endpoint has no configured region
- **THEN** S3 requests use `auto` without bucket location discovery and an explicit region still takes precedence

#### Scenario: An endpoint resembles R2

- **WHEN** the same errors occur on a different host, a gateway path, a nondefault port, an insecure connection or a connection with certificate checks disabled
- **THEN** those errors grant no permission to delete by key

#### Scenario: The evidence changes

- **WHEN** access is denied, a response is malformed, version history appears or protection was requested
- **THEN** the R2 exception cannot establish absence or satisfy protection

## MODIFIED Requirements

### Requirement: Uncertain S3 deletion stays pending

Only the complete R2 evidence rule permits treating paired unsupported lookups as proof of ordinary mode. Otherwise a failed, denied, ambiguous or incomplete lookup SHALL NOT establish absent versioning. Cleanup SHALL NOT replace a failed required version operation with key deletion. It SHALL preserve mandatory version scans, retry unconfirmed removal across restarts and reconfirm unversioned status after the final ordinary listing before accepting absence.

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

# Spec Delta

## ADDED Requirements

### Requirement: S3 endpoints can include an HTTPS base path

With path-style addressing Databasus SHALL support an HTTPS endpoint with a fixed base path before the bucket. Saved and draft checks, ordinary and multipart writes, reads, inspection, cancellation and deletion SHALL use that path exactly once. Segments SHALL contain only ASCII letters, digits or `-._~`, with one optional trailing slash. Omitting the scheme SHALL select HTTPS for both host-only and gateway addresses. Existing host-only addressing stays unchanged.

#### Scenario: An editor omits the scheme

- **WHEN** an editor uses `gateway.example.com/storage/v1/s3` with path-style addressing
- **THEN** validation, saved and draft checks and transfers use the same HTTPS destination as the explicit HTTPS form
- **AND** changing the saved endpoint text still requires fresh keys

#### Scenario: An S3 gateway is mounted below the root

- **WHEN** a confirmed unversioned gateway requires a path such as `/storage/v1/s3` and verifies signatures against the full path
- **THEN** both connection checks, a small file, a multipart file and a cancelled upload complete in the configured prefix
- **AND** ordinary cleanup succeeds without a multi-object request

### Requirement: S3 paths preserve destination and response integrity

Requests SHALL honor the configured TLS verification and proxy settings. A changed base path SHALL require fresh credentials and SHALL NOT receive cleanup for the old path. Databasus SHALL reject unsafe or ambiguous base paths before contact. A successful response of the wrong kind SHALL NOT count as version or protection evidence.

#### Scenario: The endpoint could change the destination

- **WHEN** any endpoint contains user information, a query or fragment, or a base path uses HTTP, virtual hosting, an empty interior segment, dot or double-dot segment, escapes, backslashes, other reserved characters or repeated trailing slashes
- **THEN** validation and use fail before contact, including for previously saved invalid addresses

#### Scenario: Only virtual hosting prevents a gateway connection

- **WHEN** an editor enables virtual hosting on a saved, valid HTTPS gateway path and tests the draft
- **THEN** the error directs the editor to turn off virtual hosting
- **AND** reverting that option without changing the saved endpoint allows testing with the stored keys

#### Scenario: Correcting a legacy root URL changes a saved cleanup checkpoint's destination hash

- **GIVEN** cleanup saved a checkpoint requiring version inspection before an operator corrected a previously accepted root URL
- **WHEN** the worker retries after restart and the normalized destination matches but the checkpoint hash differs
- **THEN** it SHALL record the destination mismatch and keep the request pending with the original checkpoint and mandatory version checks intact
- **AND** it SHALL stop before inspection or deletion on each retry

#### Scenario: Inspection is inconclusive

- **WHEN** a gateway accepts signed requests but cannot prove the bucket has never been versioned
- **THEN** cleanup stays pending unless a complete version inventory permits safe version-specific removal

#### Scenario: A gateway ignores query parameters

- **WHEN** version or lock inspection returns a normal object listing or file bytes with status 200
- **THEN** that response proves neither absence nor protection and cannot authorize deletion
- **AND** enabled or suspended versioning still requires complete version checks

## MODIFIED Requirements

### Requirement: An upgrade keeps every storage's secrets

Upgrading Databasus SHALL preserve every supported storage's saved secrets, including encrypted values. Valid endpoints SHALL continue to authenticate with the saved credentials. A rejected legacy S3 endpoint SHALL remain unusable until corrected. Changing the endpoint URL SHALL require both keys again.

#### Scenario: S3 keys and SFTP key after the upgrade

- **WHEN** an instance with a valid S3 endpoint, encrypted S3 keys and an encrypted SFTP private key is upgraded
- **THEN** all stored values remain unchanged and a saved S3 test authenticates with the original keys

#### Scenario: An editor renames a storage with a rejected legacy endpoint

- **WHEN** a rename, settings save or draft test submits that invalid endpoint
- **THEN** the operation returns 400 invalid_request for `settings.s3Endpoint` without contact or changes to saved settings, name or secrets
- **AND** localized guidance identifies forbidden URL components, valid path segments, HTTPS and path-style requirements, and when to re-enter both keys
- **AND** a failed rename identifies the invalid saved S3 endpoint and explains how to cancel and edit Storage settings
- **AND** both views locate the virtual-hosted style option in Advanced settings
- **AND** a saved test with a current revision reports disconnected without contact

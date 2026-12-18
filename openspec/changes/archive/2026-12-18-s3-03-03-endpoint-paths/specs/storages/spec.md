# Spec Delta

## ADDED Requirements

### Requirement: S3 endpoints can include a base path

With path-style addressing Databasus SHALL use the configured HTTP or HTTPS base path exactly once before the bucket for saved and draft checks, ordinary and multipart writes, reads, inspection, cancellation and deletion. Before normalization each segment SHALL be nonempty, differ from `.` and `..` and contain only ASCII letters, digits or `-._~`. One trailing slash is optional. Omitted schemes SHALL default to HTTPS for hosts and gateways. Host-only addressing stays unchanged.

#### Scenario: An editor specifies HTTP

- **WHEN** an editor uses `http://gateway.example.com:9000/s3` with path-style addressing
- **THEN** saved and draft checks, transfers and cleanup use HTTP on port 9000 with `/s3` before the bucket

#### Scenario: An editor omits the scheme

- **WHEN** an editor uses `gateway.example.com/storage/v1/s3` with path-style addressing
- **THEN** validation, saved and draft checks and transfers use the same HTTPS destination as the explicit HTTPS form
- **AND** changing the saved endpoint text still requires fresh keys

#### Scenario: An S3 gateway is mounted below the root

- **WHEN** a confirmed unversioned gateway requires a path such as `/storage/v1/s3` and verifies signatures against the full path
- **THEN** both connection checks, a small file, a multipart file and a cancelled upload complete in the configured prefix
- **AND** ordinary cleanup succeeds without a multi-object request

### Requirement: S3 gateway destinations remain isolated

Databasus SHALL honor proxy settings for both schemes and TLS verification settings for HTTPS. It SHALL isolate region lookups by full endpoint and bucket and require fresh keys for a changed endpoint. It SHALL NOT send cleanup to another path.

#### Scenario: Two paths share an authority

- **WHEN** endpoints share the host, port and bucket but have different paths and regions
- **THEN** each uses its own region and credentials and an explicit region skips discovery

#### Scenario: The path changes during cleanup

- **WHEN** a pending deletion or checkpoint belongs to a different gateway path
- **THEN** the request remains pending without contacting the replacement, even for region discovery
- **AND** existing inventory, cursors and mandatory checks remain intact

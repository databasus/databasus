# Spec Delta

## ADDED Requirements

### Requirement: Google Cloud Storage requests tolerate changes to Accept-Encoding

For S3 storage configured with the endpoint host `storage.googleapis.com`, Databasus SHALL authenticate requests with the configured credentials and region using SigV4 without including `accept-encoding` in SignedHeaders. The exception SHALL apply before bucket addressing and SHALL preserve all other signing, checksum and destination checks.

#### Scenario: An existing storage continues working after upgrade

- **WHEN** an authorized backup uses the saved Google endpoint, HMAC credentials and region `auto`, and Google changes Accept-Encoding before checking the signature
- **THEN** a small upload and a multipart upload both succeed without editing the storage or rotating keys
- **AND** the same signing rule covers connection probes, metadata, reads, listings, cleanup and repeated attempts

#### Scenario: Either bucket address form is used

- **WHEN** the bucket appears in the path or as a subdomain of the Google endpoint
- **THEN** the request signs the final host and path without signing Accept-Encoding

#### Scenario: A different endpoint resembles Google

- **WHEN** the configured host is an AWS endpoint or a custom host such as `storage.googleapis.com.example.org`
- **THEN** its S3 requests retain the existing signing behavior

### Requirement: Google Cloud Storage reads preserve backup bytes

Databasus SHALL read existing and newly saved backups through the Google S3 endpoint without requesting automatic HTTP compression or automatically decompressing response bodies. Full and resumed reads SHALL preserve the bytes served for the requested object or range.

#### Scenario: A response carries a gzip content encoding

- **WHEN** the endpoint returns the stored compressed bytes with `Content-Encoding: gzip`
- **THEN** the backup reader receives exactly those bytes and their original length

#### Scenario: A multipart backup is read back

- **WHEN** Databasus reads the saved parts through the manifest
- **THEN** the reconstructed stream matches the original length and SHA-256 digest

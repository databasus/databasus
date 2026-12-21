## REMOVED Requirements

### Requirement: Google Cloud Storage requests tolerate changes to Accept-Encoding

**Reason**: The same header can change at any S3 endpoint.
**Migration**: The general S3 signing requirement below covers existing Google configurations without user action.

## ADDED Requirements

### Requirement: S3 requests tolerate changes to Accept-Encoding

Databasus SHALL omit Accept-Encoding from outgoing S3 requests and from SigV4 SignedHeaders for every endpoint. It SHALL preserve the configured credentials, signing region, final host and path, all other signing, checksum and destination checks, and the original bytes of stored objects.

#### Scenario: An existing Google storage continues working after upgrade

- **WHEN** an authorized backup uses the saved Google endpoint, HMAC credentials and region `auto`, and Google changes Accept-Encoding before checking the signature
- **THEN** a small upload and a multipart upload both succeed without editing the storage or rotating keys
- **AND** the same signing rule covers connection probes, metadata, reads, listings, cleanup and repeated attempts

#### Scenario: A proxy rewrites the header

- **WHEN** a proxy adds or replaces Accept-Encoding before the storage verifies an otherwise valid request
- **THEN** location and versioning reads, connection probes, uploads, downloads and deletion remain authenticated
- **AND** the downloaded content matches the original bytes

#### Scenario: Either bucket address form is used

- **WHEN** an AWS, Google or custom endpoint uses path or virtual host addressing, including a custom host such as `storage.googleapis.com.example.org`
- **THEN** requests sign the final host and path without sending or signing Accept-Encoding

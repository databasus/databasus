# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup requires consistent protection evidence

A successful response of the wrong kind SHALL NOT count as version or protection evidence. A contradictory header and body SHALL NOT establish that Object Lock is absent.

#### Scenario: Inspection is inconclusive

- **WHEN** a gateway accepts signed requests but cannot prove the bucket has never been versioned
- **THEN** cleanup stays pending unless a complete version inventory permits safe version-specific removal

#### Scenario: A gateway ignores query parameters

- **WHEN** version or lock inspection returns a normal object listing or file bytes with status 200
- **THEN** that response proves neither absence nor protection and cannot authorize deletion
- **AND** enabled or suspended versioning still requires complete version checks

#### Scenario: The lock response contradicts itself

- **WHEN** a header claims Object Lock is absent but the document disagrees or is malformed, or the document claims absence but a header disagrees
- **THEN** cleanup checks protection on every relevant version and defers the file if any check is inconclusive

### Requirement: S3 failures omit signed addresses and secrets

Databasus SHALL keep credentials, signatures and signed addresses out of errors, persisted diagnostics and logs. A redirect SHALL NOT forward credentials. Safe error classification and retry behavior SHALL remain available.

#### Scenario: An operation fails

- **WHEN** a read, write, probe or deletion returns a refusal or redirect that echoes secrets, including gateway credentials
- **THEN** the API, stored errors and logs exclude the sensitive values and signed URL
- **AND** the error still distinguishes temporary refusal, denied access and failed protection verification

#### Scenario: A successful GET fails during streaming

- **WHEN** a malformed trailer interrupts a manifest or object read
- **THEN** the read error and any retry logs omit the trailer content

#### Scenario: HTTP success contains a failure

- **WHEN** a multipart completion returns an error document or a batch contains a failed deletion under HTTP 200
- **THEN** the affected operation fails with a sanitized cause
- **AND** a multipart probe preserves the standard S3 completion error code when available
- **AND** a partial deletion remains pending

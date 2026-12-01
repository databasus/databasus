# Spec Delta

## MODIFIED Requirements

### Requirement: Binary downloads bypass HTTP gzip

Databasus SHALL NOT apply HTTP gzip to the response of any operation in the user or the verification-agent API contract whose successful response the contract describes as binary, that is, as neither JSON nor text. This SHALL hold when a client sends `Accept-Encoding: gzip`, and it SHALL hold for an operation added to a contract later. Successful binary responses SHALL have no `Content-Encoding` header and SHALL deliver exactly the same bytes as a request with `Accept-Encoding: identity`, whatever those bytes contain, including the byte sequence that opens a gzip stream. Backup files and restore-set artifacts SHALL retain their existing compression formats after decryption. A successful verification-agent binary download SHALL retain its exact `Content-Length` and declared download and version headers. A physical restore set SHALL stream without requiring its complete length in advance.

#### Scenario: Logical backup requested with gzip accepted

- **WHEN** a client with a valid download token requests a logical backup file with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the decrypted backup file in its existing compression format

#### Scenario: Physical restore set requested with gzip accepted

- **WHEN** a client with a valid restore token requests a physical restore set with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the restore-set tar archive with the expected artifacts and integrity manifest

#### Scenario: Verification-agent binary requested with gzip accepted

- **WHEN** a client requests an available verification-agent binary for a supported architecture with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the binary for that architecture, its `Content-Length` equals the delivered byte count, and its declared download and version headers are present

#### Scenario: Verification backup stream of a file that starts like gzip

- **WHEN** a verification agent that owns a running verification reads its backup stream with `Accept-Encoding: gzip`, and the stored backup file starts with the bytes `0x1f 0x8b`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body equals the stored backup file byte for byte

#### Scenario: Databasus backup copy requested with gzip accepted

- **WHEN** a client with a valid download token requests the encrypted file of a Databasus backup copy with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is the stored encrypted file

#### Scenario: Master key requested with gzip accepted

- **WHEN** a client with a valid master key download token requests the master key with `Accept-Encoding: gzip`
- **THEN** the response is `200` without `Content-Encoding`
- **AND** its body is exactly the bytes of the installed master key

#### Scenario: A binary operation added to a contract later

- **WHEN** a contract declares an operation whose successful response has a binary media type that no existing operation uses, such as `application/zip`, at a path with parameters, and a client requests that path with `Accept-Encoding: gzip`, with or without a query string
- **THEN** the response has no `Content-Encoding` header and contains the original bytes
- **AND** a neighboring JSON operation and an operation that answers only `204` keep their compression negotiation

### Requirement: Other responses retain compression negotiation

JSON responses and eligible text static assets SHALL remain gzip-compressed when the client sends `Accept-Encoding: gzip`. This includes text responses of contract operations, such as a downloadable shell script. Such a response SHALL declare `Content-Encoding: gzip` and `Vary: Accept-Encoding`, and decompress to the original response content. A request with `Accept-Encoding: identity` SHALL receive a response without HTTP gzip. The existing static-asset exclusions for `.png`, `.gif`, `.jpeg`, `.jpg`, `.ico`, `.svg`, `.pdf` and `.mp4` SHALL remain excluded even when the client accepts gzip. Excluding binary operations SHALL NOT exclude neighboring JSON operations.

#### Scenario: JSON requested with gzip accepted

- **WHEN** a client requests a JSON response with `Accept-Encoding: gzip`
- **THEN** the response declares gzip encoding and varies by `Accept-Encoding`
- **AND** decompressing the body yields the original JSON content

#### Scenario: Text response of a contract operation requested with gzip accepted

- **WHEN** a client requests the physical recovery script with `Accept-Encoding: gzip`
- **THEN** the response declares gzip encoding and varies by `Accept-Encoding`
- **AND** decompressing the body yields the original script

#### Scenario: Eligible static asset requested with gzip accepted

- **WHEN** a client requests an eligible JavaScript or CSS static asset with `Accept-Encoding: gzip`
- **THEN** the response declares gzip encoding and decompresses to the original asset

#### Scenario: Client requests identity encoding

- **WHEN** a client requests a JSON response or text static asset with `Accept-Encoding: identity`
- **THEN** the response has no `Content-Encoding` header and contains the original content

#### Scenario: Excluded static asset requested with gzip accepted

- **WHEN** a client requests a static asset with one of the excluded extensions and sends `Accept-Encoding: gzip`
- **THEN** the response has no `Content-Encoding` header and contains the original asset bytes

#### Scenario: Neighboring JSON operation requested with gzip accepted

- **WHEN** a client requests the logical backup list or the server version with `Accept-Encoding: gzip`
- **THEN** the response is gzip-compressed JSON rather than being excluded with the binary operations

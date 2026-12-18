# Spec Delta

## ADDED Requirements

### Requirement: S3 endpoint validation prevents unsafe submissions

The server SHALL enforce endpoint rules before contact. Validation errors and logs SHALL omit the submitted address and its secrets. Validate both configured and derived addresses. Signed request parameters remain supported.

#### Scenario: The endpoint could change the destination

- **WHEN** an explicit endpoint has no host, has a scheme other than HTTP or HTTPS, includes user information (even a username alone), a query or a fragment (even an empty `?` or `#`), or a base path uses virtual hosting, an empty interior segment, dot or double-dot segment, escapes, backslashes, other reserved characters or repeated trailing slashes
- **THEN** the server rejects use before contact, including for previously saved invalid addresses
- **AND** direct create, update and draft test requests return HTTP 400 `invalid_request` for `settings.s3Endpoint` without creating or changing storage

#### Scenario: The endpoint defaults to AWS

- **WHEN** the endpoint is empty
- **THEN** an absent or empty Region uses HTTPS at `s3.amazonaws.com` for region discovery
- **AND** a nonempty Region selects only `https://s3.<region>.amazonaws.com` with a single 1–63 character ASCII DNS label containing letters, digits or internal hyphens
- **AND** an invalid label rejects create, update and draft tests with HTTP 400 `invalid_request` on `settings.s3Region` before contact or persistence, including drafts using stored keys

#### Scenario: An invalid address change also lacks keys

- **WHEN** an editor submits an invalid new endpoint without keys in an update or a draft test of a saved storage
- **THEN** the same 400 response identifies `settings.s3Endpoint` and each missing key field
- **AND** the stored address and credentials stay intact and no connection is made

#### Scenario: Correcting a legacy root URL changes a saved cleanup checkpoint's destination hash

- **GIVEN** cleanup saved a checkpoint requiring version inspection before an operator corrected a previously accepted root URL
- **WHEN** the worker retries after restart and the normalized destination matches but the checkpoint hash differs
- **THEN** it SHALL record the destination mismatch and keep the request pending with the original checkpoint and mandatory version checks intact
- **AND** it SHALL stop before inspection or deletion on each retry

#### Scenario: An existing storage has an invalid address

- **WHEN** a member reads a storage with an invalid endpoint or derived AWS address
- **THEN** the saved endpoint and region remain visible and the separate S3 keys remain omitted
- **AND** an authorized saved test with the current probe revision returns HTTP 200 with `isConnected=false` and a safe error before provider contact
- **AND** edits and draft tests follow the same address rules as creation and the existing credential reuse rules

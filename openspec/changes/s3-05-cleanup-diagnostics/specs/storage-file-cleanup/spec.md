# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup diagnostics stay within the verified probes

After both probes pass, the connection check SHALL run the same bounded discovery as backup cleanup for each probe. It SHALL preserve exact write ownership and SHALL NOT run unrestricted backup deletion, abort unrelated uploads, retry writes or bypass protection. A successful discovery alone SHALL NOT count as verified removal.

#### Scenario: An ordinary key could be replaced

- **WHEN** the probe passed by key, returned 200 without a version header or has a literal `null` ID
- **THEN** the check leaves the key alone and reports unverified cleanup unless an independent denial takes priority

#### Scenario: Discovery finds a version after verification by key

- **WHEN** a later listing shows one version for a probe verified by key or without a response ID
- **THEN** the check leaves that version intact and cannot claim verified removal

#### Scenario: Discovery stops on the second probe

- **WHEN** discovery finishes for a replaceable first probe but stops on the second without an explicit denial
- **THEN** the result stays UNVERIFIED and cannot qualify for a hosted check that requires complete discovery

#### Scenario: Another writer or an unfinished upload shares the prefix

- **WHEN** discovery finds a second version, a neighboring key or a multipart upload
- **THEN** the check can remove only its verified immutable probe versions
- **AND** only complete evidence for the tested writes and their uploads counts as confirmed absence

#### Scenario: The completed upload is still listed

- **WHEN** both verified versions disappear but the multipart probe key and its original upload ID remain listed
- **THEN** absent an independent denial the check returns connected UNVERIFIED and does not abort any upload
- **AND** a different upload ID on the same key cannot by itself prevent confirmation or authorize an abort

#### Scenario: An acknowledged deletion leaves an owned version

- **WHEN** deletion returns 204 but a fresh complete inventory still contains the probe version and there is no independent denial
- **THEN** saved and draft checks return UNVERIFIED with `isConnected=true`

#### Scenario: A check times out

- **WHEN** readback succeeded, there was no independent denial and a cleanup call times out or returns an unexpected response
- **THEN** the result identifies incomplete cleanup without repeating either upload or recording a backup deletion request

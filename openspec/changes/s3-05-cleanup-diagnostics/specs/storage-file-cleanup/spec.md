# Spec Delta

## ADDED Requirements

### Requirement: S3 cleanup diagnostics stay within the verified probes

After both probes pass, the connection check SHALL exercise ordinary cleanup discovery for each probe within a bounded time. It SHALL preserve exact write ownership and SHALL NOT run unrestricted backup deletion, abort unrelated uploads, retry writes or bypass protection. A successful discovery alone SHALL NOT count as verified removal.

#### Scenario: An ordinary key could be replaced

- **WHEN** a provider cannot bind removal atomically to the verified write
- **THEN** the check leaves the key alone and reports unverified cleanup unless an independent denial takes priority

#### Scenario: Another writer or an unfinished upload shares the prefix

- **WHEN** discovery finds a second version, a neighboring key or a multipart upload
- **THEN** the check can remove only its verified immutable probe versions
- **AND** only complete evidence for the tested writes and their uploads counts as confirmed absence

#### Scenario: An acknowledged deletion leaves an owned version

- **WHEN** deletion returns 204 but a fresh complete inventory still contains the probe version and there is no independent denial
- **THEN** saved and draft checks return UNVERIFIED with `isConnected=true`

#### Scenario: A check times out

- **WHEN** readback succeeded, there was no independent denial and a cleanup call times out or returns an unexpected response
- **THEN** the result identifies incomplete cleanup without repeating either upload or recording a backup deletion request

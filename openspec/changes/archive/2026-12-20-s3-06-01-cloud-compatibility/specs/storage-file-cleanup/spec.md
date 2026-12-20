# Spec Delta

## MODIFIED Requirements

### Requirement: S3 distinguishes an unset protection policy from a missing version

For a version-specific legal hold or retention lookup, deletion preflight and cleanup SHALL accept HTTP 400 or 404 with an unambiguous S3 error code `NoSuchObjectLockConfiguration` as evidence that only the queried policy is unset. On verified regional HTTPS B2 endpoints only, HTTP 404 with unambiguous `ObjectLockConfigurationNotFoundError` SHALL establish the same fact. Both operations SHALL retain all other checks.

#### Scenario: An unlocked AWS version has neither policy

- **WHEN** both lookups for the only version of an otherwise eligible backup return 404 with that code
- **THEN** read-only preflight permits removal and cleanup deletes the exact version and verifies absence without creating a marker

#### Scenario: A version has retention but no legal hold

- **WHEN** legal hold returns that 404 and the version has active retention
- **THEN** preflight blocks removal and cleanup preserves the whole file until retention expires and a fresh check succeeds

#### Scenario: A 404 cannot establish an unset policy

- **WHEN** a policy lookup returns a missing key or version, an incomplete error, conflicting codes or any other 404
- **THEN** preflight blocks removal and cleanup makes no committed deletion on that evidence
- **AND** a missing version requires fresh discovery

#### Scenario: An ordinary version on B2 has no protection

- **WHEN** B2 returns the verified policy-specific 404 for both lookups
- **THEN** cleanup may remove the eligible version
- **AND** an active hold or retention still blocks deletion even if the other lookup reports an unset policy

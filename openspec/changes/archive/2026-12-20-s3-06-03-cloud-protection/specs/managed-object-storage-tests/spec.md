# Spec Delta

## ADDED Requirements

### Requirement: Protected backups stay pending until removal is safe

Separate protected runs SHALL verify explicit per-version COMPLIANCE retention on MinIO, B2 and AWS S3 and a native prefix lock on R2. Only confirmed protection SHALL count as an expected refusal. On failure, a bounded teardown SHALL inspect the owned prefix, remove eligible leftovers and report unconfirmed protection without losing the original failure. The application cleanup checks SHALL prove deferral, restart and eventual deletion without bypassing protection.

#### Scenario: A version is protected

- **WHEN** Databasus writes with a one-day minimum on an Object Lock bucket without default retention
- **THEN** independent reads confirm the exact immutable versions, content, mode and minimum deadline
- **AND** preflight and deletion must each identify active retention, leaving the file intact without a new marker

#### Scenario: An unrelated error leaves a protected file intact

- **WHEN** either operation reports denied access, incomplete inventory or uncertain protection
- **THEN** the protection check fails even if the version still reads back intact

#### Scenario: R2 refuses a locked key

- **WHEN** an ordinary write without S3 retention succeeds under the locked R2 prefix and Databasus attempts to delete that key
- **THEN** require HTTP 409 `ObjectLockedByBucketPolicy` from that delete and confirm the original content remains readable
- **AND** a failure before deletion, a permissions error or a different conflict fails the check
- **AND** earlier removal of an unlocked part cannot establish completion

#### Scenario: Cleanup resumes

- **WHEN** a recorded deadline blocks a claim or the provider reports active protection
- **THEN** the request survives restart and no protected version is removed
- **AND** once protection ends a fresh attempt removes the remaining file, confirms absence and clears the request

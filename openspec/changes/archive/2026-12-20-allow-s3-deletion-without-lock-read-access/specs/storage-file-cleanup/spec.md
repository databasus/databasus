# Spec Delta

## MODIFIED Requirements

### Requirement: S3 cleanup verifies the entire file before removal

Before deleting any committed object, cleanup SHALL check all owned data versions for protection. An active lock, hold or unresolved check SHALL defer the whole file. Permitted restricted policy reads count as checked. Incomplete multipart sessions can still be aborted. Discovery and verification SHALL resume across timeouts and restarts without treating a partial listing as complete. Each attempt that deletes committed objects SHALL complete the whole file’s protection checks in that attempt.

#### Scenario: Only the last page contains a protected version

- **WHEN** cleanup finds an unlocked first chunk and a held version or an unresolved check on the last page
- **THEN** no committed version or marker is deleted before all checks permit removal

#### Scenario: A version has only one protection policy

- **WHEN** the service explicitly reports that one policy is unset but a hold or retention period still applies
- **THEN** the whole file remains pending until the other policy permits removal

#### Scenario: Protection checks time out

- **WHEN** an attempt ends before all owned data versions have been checked for protection
- **THEN** cleanup leaves every committed object intact and keeps the request pending
- **AND** each retry checks protection from the first version, even if this repeatedly delays cleanup
- **AND** once a complete check succeeds in one attempt, cleanup can remove the file

#### Scenario: Matching a prefix takes several attempts

- **WHEN** unrelated keys consume more than one attempt during discovery and final verification
- **THEN** subsequent attempts resume scanning, leave unrelated keys untouched and finish only after complete verified absence

## ADDED Requirements

### Requirement: Restricted policy reads allow only ordinary version deletion attempts

Across S3 providers, preflight and cleanup SHALL tolerate a consistent S3 403 AccessDenied or 501 NotImplemented on Object Lock configuration, legal hold or retention reads only for writes without requested protection. They SHALL check both policies on every owned version unless the bucket confirms no Object Lock. A restricted read permits an attempt and SHALL NOT prove absence of protection, version history or data.

#### Scenario: An ordinary version has hidden policies

- **WHEN** only the specified policy reads fail and complete inventory identifies the owned versions
- **THEN** preflight permits removal without mutations and cleanup may delete exact versions without bypass
- **AND** a readable active policy on any version blocks the whole file even if a different check was denied or unsupported

#### Scenario: Databasus requested protection on upload

- **WHEN** a required version policy is unreadable after the storage minimum was cleared or the recorded deadline passed
- **THEN** the original request still excludes the exception and the entire file stays intact

#### Scenario: Inspection fails for another reason

- **WHEN** protection remains unresolved due to a timeout, throttling, another server error, malformed or conflicting evidence, or an unexplained denial
- **THEN** preflight blocks removal and cleanup defers the file
- **AND** the exception never authorizes skipping destination, version, multipart or ownership checks

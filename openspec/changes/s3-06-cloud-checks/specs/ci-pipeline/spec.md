# Spec Delta

## ADDED Requirements

### Requirement: Weekly S3 checks report managed service drift independently

CI SHALL run R2 and Supabase S3 cycles weekly from the trusted default branch. Each target SHALL be required in its own job and report independently even when the other fails. Their results SHALL NOT control release selection or publishing. Existing release coverage including Neon SHALL remain mandatory.

#### Scenario: A successful process skips a target

- **WHEN** tests exit successfully but the exact target in the provider package has no passing cycle result
- **THEN** that job fails even if the parent passed or a different package reported success

#### Scenario: A scheduled cycle finishes

- **WHEN** a scheduled backend check runs
- **THEN** race detection is enabled and each finished test and subtest has a credential-free duration artifact for its group and architecture on success or failure

#### Scenario: An outage affects one service

- **WHEN** a managed cycle fails or lacks its required configuration
- **THEN** the weekly workflow fails, still reports the other target and starts no publication

#### Scenario: A local compatibility check fails

- **WHEN** Garage or either offline cloud scenario fails in release CI
- **THEN** release selection remains blocked without needing R2 or Supabase secrets

### Requirement: Scheduled S3 credentials stay private

Only the trusted scheduled test step for a target SHALL receive its dedicated settings. The workflow SHALL use read-only repository access. Pull requests, builds, release jobs, caches, artifacts and workflow outputs SHALL receive no managed test credentials for these targets.

#### Scenario: One test receives its credentials

- **WHEN** an R2 or Supabase job prepares tools and runs its cycle
- **THEN** only the cycle step receives that service's settings and neither job receives the other's keys

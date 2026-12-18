# Spec Delta

## ADDED Requirements

### Requirement: Release CI requires five real S3 cycles

On native amd64 and arm64 the `storage-providers` group SHALL require a passing result from the exact file cycle for each of MinIO, Garage, Neon Object Storage, R2 and Supabase in the provider package. A missing, skipped or failed cycle on either architecture SHALL fail the group and block version selection and publication. A successful process or parent test alone SHALL NOT count.

#### Scenario: A single provider result is missing

- **WHEN** four cycles pass but the fifth result is absent, skipped, failed or belongs to another package
- **THEN** the group fails even if the corresponding weekly check and parent test passed

#### Scenario: Release CI runs manually

- **WHEN** a maintainer runs release CI on develop
- **THEN** both architectures require the same five cycles as a push to main without publishing

### Requirement: Release cloud settings stay in the storage test step

Release CI SHALL supply the five dedicated repository secrets and enable required mode for each cloud target only in the step running the storage provider group. Missing settings, unreachable buckets and refused credentials SHALL fail the group. Credentials SHALL stay out of logs, preparation, other groups, caches, outputs and artifacts.

#### Scenario: The storage group starts

- **WHEN** the runner prepares its required tests and then executes the group
- **THEN** only the test step receives the Neon, R2 and Supabase S3 settings
- **AND** the separate Neon database credentials remain limited to the logical group

## MODIFIED Requirements

### Requirement: Weekly S3 checks report managed service drift independently

CI SHALL run R2 and Supabase S3 cycles weekly from the trusted default branch. Each target SHALL be required in its own job and report independently even when the other fails. Weekly results SHALL NOT control release selection or publishing. Release CI SHALL require its own results for the tested commit.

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
- **THEN** release selection remains blocked even if the hosted cycles pass

### Requirement: Scheduled S3 credentials stay private

Within the weekly workflow only the trusted scheduled test step for a target SHALL receive its dedicated settings. The workflow SHALL use read-only repository access. Pull requests, builds, publication jobs, caches, artifacts and workflow outputs SHALL receive no managed test credentials.

#### Scenario: One test receives its credentials

- **WHEN** a scheduled R2 or Supabase job prepares tools and runs its cycle
- **THEN** only the cycle step receives that service's settings and neither job receives the other's keys

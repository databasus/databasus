# Spec Delta

## ADDED Requirements

### Requirement: Release CI requires five real S3 cycles

On native amd64 and arm64 the `storage-providers` group SHALL require a passing result from the exact file cycle for each of MinIO, Garage, Neon Object Storage, R2 and Supabase in the provider package. A missing, skipped or failed cycle on either architecture SHALL fail the group and block version selection and publication. A successful process or parent test alone SHALL NOT count.

#### Scenario: A single provider result is missing

- **WHEN** four cycles pass but the fifth result is absent, skipped, failed or belongs to another package
- **THEN** the group fails even if the parent test and process passed

#### Scenario: Release CI runs manually

- **WHEN** a maintainer runs release CI on develop
- **THEN** both architectures require the same five cycles as a push to main without publishing

### Requirement: Release cloud settings stay in the storage test step

Release CI SHALL supply the dedicated repository secrets (four for R2 and five each for Neon and Supabase) and enable required mode for each cloud target only in the step running the storage provider group. Missing settings, unreachable buckets and refused credentials SHALL fail the group. Credentials SHALL stay out of logs, preparation, other groups, caches, outputs and artifacts.

#### Scenario: The storage group starts

- **WHEN** the runner prepares its required tests and then executes the group
- **THEN** only the test step receives the Neon, R2 and Supabase S3 settings
- **AND** the separate Neon database credentials remain limited to the logical group

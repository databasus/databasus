# Spec Delta

## ADDED Requirements

### Requirement: Release CI requires a real R2 file cycle

Every release CI run SHALL require the exact R2 file cycle in the storage provider package alongside Neon in `storage-providers` on native amd64 and arm64. Either architecture missing a passing result or reporting a failed process SHALL block version selection and publication.

#### Scenario: The parent passes without R2

- **WHEN** the R2 child is absent, skipped, failed or passes only in a different package
- **THEN** the group fails even if the parent, process and Neon all pass

#### Scenario: A maintainer starts CI manually

- **WHEN** release CI runs on develop
- **THEN** both architectures require the same R2 result as a push to main without publishing

### Requirement: Release R2 credentials stay in the storage test step

Release CI SHALL supply the four dedicated R2 settings from repository secrets and set `TEST_IS_R2_S3_REQUIRED=true` only in the step running the storage provider group. Pull requests, preparation, other groups, builds, publication, logs, caches, outputs and artifacts SHALL receive no R2 credentials.

#### Scenario: A repository secret is missing

- **WHEN** any required R2 setting is unavailable
- **THEN** the group fails without skipping R2 or using credentials from another service

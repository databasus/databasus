# Spec Delta

## MODIFIED Requirements

### Requirement: Release cloud settings stay in the storage test step

Release CI SHALL supply dedicated repository secrets for all seven clouds, including GCS with its five `TEST_GCS_S3_*` settings and separate restricted B2 settings, and set `TEST_IS_CLOUD_S3_REQUIRED=true` only in the storage provider test step. Credentials SHALL stay out of pull requests, preparation, other groups, builds, publication, logs, caches, outputs and artifacts.

#### Scenario: The storage group starts

- **WHEN** the runner prepares its required tests and executes the group
- **THEN** only the test step receives storage credentials and the shared required flag
- **AND** the separate Neon database credentials remain limited to the logical group

#### Scenario: A cloud setting is missing or unusable

- **WHEN** any required setting is absent, a bucket remains unreachable or a required operation is refused outside the expected policy denials
- **THEN** the group fails naming the variable or operation without skipping the target or using another service's credentials

### Requirement: Release CI also requires restricted B2 deletion

The storage-providers group SHALL require a distinct passing restricted B2 lifecycle result alongside the nine base cycles, the GCS cycle and four protection checks. All fifteen results SHALL meet the same package, child, uncached race, architecture and exit status requirements.

#### Scenario: Only the original B2 checks pass

- **WHEN** restricted B2 is missing, skipped, failed or reported by the wrong package on either native architecture
- **THEN** release verification fails even if the ordinary B2 and COMPLIANCE checks pass

## ADDED Requirements

### Requirement: Release CI requires a live Google Cloud Storage cycle

Every release run on main and every manual verification on develop SHALL require the exact storage provider package and passing GCS lifecycle child on both native amd64 and arm64. The storage provider group SHALL run it uncached with race detection and require a successful test process. Manual verification SHALL remain unpublished.

#### Scenario: Parent success masks a missing GCS result

- **WHEN** either architecture reports a skipped, missing or failed GCS child, a pass in the wrong package, or an unsuccessful process exit
- **THEN** the group fails even if the parent and all other required checks pass
- **AND** version selection and all publication remain blocked

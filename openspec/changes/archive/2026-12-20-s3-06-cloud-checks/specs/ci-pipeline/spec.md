# Spec Delta

## ADDED Requirements

### Requirement: Release CI requires nine real S3 cycles

Every release workflow run SHALL require the exact passing provider package and child test for each ordinary cycle on Garage, MinIO, Backblaze B2, Cloudflare R2, Supabase Storage, Neon Object Storage, UpCloud Managed Object Storage and each AWS S3 bucket (versioned and plain). It SHALL require separate protection results for MinIO, B2, R2 and versioned AWS S3. The storage-providers group SHALL run these checks uncached with race detection on native amd64 and arm64.

#### Scenario: An individual result is missing

- **WHEN** a required child is absent, skipped, failed or belongs to the wrong package on either architecture
- **THEN** the group fails and blocks version selection and all publication even if every parent passed

#### Scenario: The test process fails

- **WHEN** all required children pass but the process exits unsuccessfully
- **THEN** publication stays blocked

#### Scenario: Release CI runs manually

- **WHEN** a maintainer runs the workflow on develop
- **THEN** both architectures require the same results as a push to main without publishing

### Requirement: Release cloud settings stay in the storage test step

Release CI SHALL supply dedicated repository secrets for all six clouds and set `TEST_IS_CLOUD_S3_REQUIRED=true` only in the storage provider test step. Credentials SHALL stay out of pull requests, preparation, other groups, builds, publication, logs, caches, outputs and artifacts.

#### Scenario: The storage group starts

- **WHEN** the runner prepares its required tests and executes the group
- **THEN** only the test step receives storage credentials and the shared required flag
- **AND** the separate Neon database credentials remain limited to the logical group

#### Scenario: A cloud setting is missing or unusable

- **WHEN** any required setting is absent, a bucket remains unreachable or access is refused
- **THEN** the group fails naming the variable or operation without skipping the target or using another service's credentials

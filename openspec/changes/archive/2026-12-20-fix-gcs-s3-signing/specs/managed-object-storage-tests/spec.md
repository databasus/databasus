# Spec Delta

## MODIFIED Requirements

### Requirement: One flag requires all cloud S3 checks

`mise run test` and `mise run test-change` SHALL load cloud settings from `.env`. Each of NEON, R2, SUPABASE, B2, B2_RESTRICTED, UPCLOUD, GCS and AWS uses `TEST_<service>_S3_` with ENDPOINT, BUCKET, ACCESS_KEY, SECRET_KEY and, except for R2 and UPCLOUD, REGION. `TEST_IS_CLOUD_S3_REQUIRED` SHALL accept only `true`, `false` or empty. Setting it to `true` SHALL require all eight configurations. The Garage and MinIO containers SHALL always run in the shared suite.

#### Scenario: Local settings are optional

- **WHEN** the flag is absent, empty or `false`
- **THEN** run each configured target and skip only entirely unconfigured targets, naming their variables

#### Scenario: Configuration or access fails

- **WHEN** the flag is invalid, a cloud is partially configured or required settings are missing
- **THEN** every test using that cloud, including the R2 cleanup restart check, fails naming the invalid or missing variables before sending credentials

#### Scenario: A configured cloud is unavailable

- **WHEN** the endpoint is unreachable, the bucket is missing or credentials are refused
- **THEN** fail the cycle naming the operation even in optional mode

## ADDED Requirements

### Requirement: Google Cloud Storage runs the shared S3 file cycle

The shared cloud matrix SHALL include GCS under the same flag and lifecycle requirements as the other ordinary targets. Use the S3-compatible XML API, bucket-scoped HMAC credentials and a dedicated private bucket with versioning, soft delete and retention off. The independent inspector SHALL confirm unversioned storage before writes.

#### Scenario: The dedicated bucket is configured

- **WHEN** the shared matrix runs with all five GCS settings and signing region `auto`
- **THEN** GCS runs the shared cycle defined in “Nine S3 targets prove the same file lifecycle” and reports its own result

#### Scenario: Versioning cannot be confirmed

- **WHEN** bucket versioning is enabled, suspended or indeterminate
- **THEN** fail before writing probes or attempting removal and leave bucket settings unchanged

### Requirement: GCS test credentials stay on the Google endpoint

Before signing, both clients SHALL accept only `https://storage.googleapis.com` as the configured `TEST_GCS_S3_ENDPOINT`, with optional explicit port 443 and an optional trailing slash. Both SHALL validate the TLS certificate for the final request host, including when the provider adds the bucket as a subdomain. Neither client SHALL forward credentials on redirects.

#### Scenario: An unsafe destination is supplied

- **WHEN** the endpoint uses HTTP, another host or port, userinfo, a non-root path, query or fragment
- **THEN** reject the configuration naming only the offending variable without contacting that destination or exposing credentials

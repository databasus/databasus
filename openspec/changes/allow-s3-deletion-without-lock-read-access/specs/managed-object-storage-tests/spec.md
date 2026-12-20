# Spec Delta

## MODIFIED Requirements

### Requirement: One flag requires all cloud S3 checks

`mise run test` and `mise run test-change` SHALL load cloud settings from `.env`. Each of NEON, R2, SUPABASE, B2, B2_RESTRICTED, UPCLOUD and AWS uses `TEST_<service>_S3_` with ENDPOINT, BUCKET, ACCESS_KEY, SECRET_KEY and, except for R2 and UPCLOUD, REGION. `TEST_IS_CLOUD_S3_REQUIRED` SHALL accept only `true`, `false` or empty. Setting it to `true` SHALL require all seven configurations. Both containers SHALL always run in the shared suite.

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

### Requirement: A tenth S3 cycle exercises restricted B2 permissions

The restricted B2 target SHALL run the same ordinary lifecycle and independent inventory checks as the other nine targets using a separate private, versioned bucket with Object Lock disabled and its own bucket-scoped Read and Write key. The original B2 cycle and COMPLIANCE check SHALL retain their original credentials and bucket.

#### Scenario: The restricted key can delete versions

- **WHEN** a real ordinary version exists
- **THEN** the test must independently confirm HTTP 403 and an explicit, consistent XML AccessDenied code in each original response for bucket Object Lock, version retention and legal hold
- **AND** both deletion preflights and actual cleanup must pass, leaving the run prefix empty before teardown

#### Scenario: The wrong permissions would hide the regression

- **WHEN** any expected denial is missing or the restricted and regular B2 targets share a bucket or key
- **THEN** the test fails without substituting credentials or exposing secrets

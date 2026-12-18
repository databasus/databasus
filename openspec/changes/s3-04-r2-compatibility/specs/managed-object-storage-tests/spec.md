# Spec Delta

## ADDED Requirements

### Requirement: A real R2 bucket runs the shared S3 file cycle

The storage provider suite SHALL exercise the same file cycle as Neon against a dedicated Cloudflare R2 bucket through ordinary S3 settings. Connection, both writes and reads, deletion preflight, deletion and cancellation SHALL succeed. Independent listings SHALL confirm absence before teardown. Local substitutes SHALL NOT count as R2 results.

#### Scenario: An R2 run succeeds

- **WHEN** both connection probes pass on R2 with the storage region left empty
- **THEN** a 1 KiB file and a 20 MiB multipart file read back with the original lengths and SHA-256 digests and both pass deletion preflight and deletion
- **AND** cancellation interrupts a separate upload after a confirmed part
- **AND** after deletion and again after cancellation no backup objects, parts, manifests, versions, markers or incomplete uploads remain under the run prefix

#### Scenario: R2 exposes its ordinary object inventory

- **WHEN** version operations are unavailable under the R2 cleanup rules
- **THEN** a separate client using `auto` must independently confirm the bucket and list both stored files under the exact prefix before deletion
- **AND** it must repeat the R2 evidence checks and find no remaining data or uploads after deletion and cancellation, before teardown

#### Scenario: A delete marker hides a backup

- **WHEN** current keys are absent but a version or marker survives, or discovery cannot establish absence
- **THEN** the cycle fails even if teardown later succeeds
- **AND** unavailable version listings permit current key and upload checks alone only on independently confirmed unversioned storage

### Requirement: R2 settings follow the Neon skip policy

The R2 test SHALL read `TEST_R2_S3_ENDPOINT`, `TEST_R2_S3_BUCKET`, `TEST_R2_S3_ACCESS_KEY` and `TEST_R2_S3_SECRET_KEY`. Only absent or empty settings for all four with `TEST_IS_R2_S3_REQUIRED` unset, empty or `false` SHALL skip R2. Required mode (`true`) SHALL fail on missing settings. Partial or invalid settings SHALL fail in either mode.

#### Scenario: A developer has no R2 configuration

- **WHEN** a local run has no R2 settings or required flag
- **THEN** R2 reports a skip naming the variables and the MinIO and Garage cycles still run

#### Scenario: The run cannot reach a real R2 bucket

- **WHEN** a flag is invalid, a setting is missing from a partial configuration, the endpoint is not R2, the bucket is unreachable or credentials are refused
- **THEN** the test fails naming the variable or failed operation without revealing credentials

### Requirement: R2 checks isolate credentials and objects

Each R2 run SHALL use a dedicated test destination and fresh unique prefix. Cleanup SHALL run after success and failure and touch only owned test data. Logs, failures, outputs and retained files SHALL exclude both keys, signed requests and provider response bodies.

#### Scenario: The gateway rejects batch removal

- **WHEN** an ordinary run leaves owned replaceable test objects after success or failure
- **THEN** teardown removes them individually without a batch and checks for remaining objects and uploads
- **AND** where versioning applies teardown removes owned versions by ID before their markers

#### Scenario: Overlapping runs or refused cleanup

- **WHEN** two runs overlap and one cannot remove an object or abort an upload
- **THEN** the affected run fails with a safe diagnostic and leaves other prefixes untouched

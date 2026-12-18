# Spec Delta

## ADDED Requirements

### Requirement: A real R2 bucket runs the shared S3 file cycle

The storage provider suite SHALL exercise the same file cycle as Neon against a dedicated unversioned Cloudflare R2 bucket through ordinary S3 settings. Connection, both writes and reads, deletion preflight, deletion and cancellation SHALL succeed. Independent listings SHALL confirm absence before teardown. Local substitutes SHALL NOT count as R2 results.

#### Scenario: An R2 run succeeds

- **WHEN** the user leaves the region empty, ordinary S3 discovery succeeds and both R2 probes pass
- **THEN** a 1 KiB file and a 20 MiB multipart file read back with the original lengths and SHA-256 digests and both pass deletion preflight and deletion
- **AND** cancellation interrupts a separate upload after a confirmed part
- **AND** after deletion and again after cancellation no backup objects, parts, manifests or incomplete uploads remain under the run prefix

#### Scenario: R2 exposes its ordinary object inventory

- **WHEN** version operations are unavailable under the R2 cleanup rules
- **THEN** a separate client using `auto` must independently confirm the bucket and list both stored files under the exact prefix before deletion
- **AND** it must repeat the R2 evidence checks and find no remaining data or uploads after deletion and cancellation, before teardown

#### Scenario: The R2 test bucket no longer qualifies

- **WHEN** the independent client encounters version history, a delete marker or inconclusive evidence of unversioned storage
- **THEN** the run fails even if the ordinary listing is empty
- **AND** the test issues no further deletes, including during teardown

### Requirement: R2 settings follow the Neon skip policy

The R2 test SHALL read `TEST_R2_S3_ENDPOINT`, `TEST_R2_S3_BUCKET`, `TEST_R2_S3_ACCESS_KEY` and `TEST_R2_S3_SECRET_KEY`. It SHALL skip R2 only when all four settings are missing or empty and `TEST_IS_R2_S3_REQUIRED` is unset, empty or `false`. Required mode (`true`) SHALL fail on missing settings. Partial or invalid settings SHALL fail in either mode.

#### Scenario: R2 is unconfigured

- **WHEN** a run has no R2 settings or required flag
- **THEN** R2 reports a skip naming the variables and the MinIO and Garage cycles still run

#### Scenario: The run cannot reach a real R2 bucket

- **WHEN** a flag is invalid, a setting is missing from a partial configuration, the endpoint is not R2, the bucket is unreachable or credentials are refused
- **THEN** the test fails naming the variable or failed operation without revealing credentials

### Requirement: R2 checks isolate credentials and objects

Each R2 run SHALL use a dedicated test destination and fresh unique prefix. Cleanup SHALL recheck the bucket after success and failure and remove only owned test data on confirmed unversioned storage. Logs, failures, outputs and retained files SHALL exclude both keys, signed requests and provider response bodies.

#### Scenario: The test leaves ordinary objects

- **WHEN** an ordinary run leaves owned replaceable test objects after success or failure
- **THEN** teardown removes them individually without a batch and checks for remaining objects and uploads

#### Scenario: Overlapping runs or refused cleanup

- **WHEN** two runs overlap and one cannot remove an object or abort an upload
- **THEN** the affected run fails with a safe diagnostic and leaves other prefixes untouched

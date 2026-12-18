# Spec Delta

## ADDED Requirements

### Requirement: Five S3 services prove the same file lifecycle

MinIO, Garage, Neon Object Storage, R2 and Supabase SHALL run the same connection, small file, multipart file, deletion and interrupted upload checks. Independent listings at the configured destination SHALL confirm both files before deletion and prove absence after deletion and cancellation before teardown. A failed operation or incomplete evidence SHALL fail the cycle even if teardown succeeds.

#### Scenario: An ordinary file and a multipart file are saved

- **WHEN** both connection probes pass under the managed cycle rules
- **THEN** the provider saves both files, reads each back with matching length and SHA-256 and passes deletion preflight for each
- **AND** an independent listing must show the small object, the streamed file's manifest and its data parts under this run's prefix before provider deletion

#### Scenario: The run checks for leftovers

- **WHEN** the provider deletes the files or cancels an upload after a confirmed part
- **THEN** no backup object, part, manifest, historical version, delete marker or unfinished upload may remain under the run prefix
- **AND** only independently established unversioned storage can dispense with unavailable version listings
- **AND** missing evidence, including the paired R2 inspection errors alone, fails the run

#### Scenario: Test files are removed separately

- **WHEN** the connection check leaves replaceable probes after complete discovery
- **THEN** isolated probe cleanup must remove them safely and the final independent inventory must confirm the entire run prefix is empty
- **AND** a later cleanup cannot turn an earlier failure into a pass

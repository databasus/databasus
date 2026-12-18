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

## MODIFIED Requirements

### Requirement: Managed S3 checks run the same cycle on R2 and Supabase

Each configured target SHALL exercise ordinary S3 connection, byte-exact small and multipart reads, deletion preflight, deletion, cancellation and absence of backup data and uploads before teardown. Only VERIFIED or UNVERIFIED solely because complete discovery found replaceable probes unsafe to remove SHALL pass. Missing optional settings skip only that target. Partial, required missing or invalid settings SHALL fail.

#### Scenario: Two probes report the same public status

- **WHEN** a replaceable probe yields UNVERIFIED after full discovery and another yields UNVERIFIED after interrupted discovery
- **THEN** only the first qualifies to pass, and only if actual backup removal and absence succeed
- **AND** a timeout, surviving immutable probe, denial or unavailable discovery fails the run even when the backup disappears

#### Scenario: An endpoint changes its behavior

- **WHEN** a managed service stops accepting a required operation or leaves a file or upload behind
- **THEN** the check fails naming the target and operation even if teardown later succeeds

#### Scenario: A delete marker hides a backup version

- **WHEN** current keys are absent but independent version discovery finds a retained backup version or marker
- **THEN** the cycle fails before teardown even if teardown later removes all owned versions and markers
- **AND** incomplete required version discovery cannot prove absence

#### Scenario: No remote settings are available

- **WHEN** a local run has neither settings nor a required flag for a cloud target
- **THEN** only unconfigured cloud targets skip and both container cycles remain required
- **AND** release CI instead fails for any missing cloud settings

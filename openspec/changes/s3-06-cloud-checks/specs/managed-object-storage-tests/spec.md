# Spec Delta

## ADDED Requirements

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

- **WHEN** a local or release run has no R2 or Supabase test settings
- **THEN** those remote cycles skip and the required offline checks still run

### Requirement: Hosted checks isolate credentials and objects

Each run SHALL use a dedicated test destination and fresh unique prefix. Cleanup SHALL run after success and failure and touch only owned test data. Logs, failures, outputs and retained files SHALL exclude both keys, signed requests and provider response bodies.

#### Scenario: The gateway rejects batch removal

- **WHEN** an ordinary run leaves owned replaceable test objects after success or failure
- **THEN** teardown removes them individually without a batch and checks for remaining objects and uploads
- **AND** where versioning applies teardown removes owned versions by ID before their markers

#### Scenario: Overlapping runs or refused cleanup

- **WHEN** two runs overlap and one cannot remove an object or abort an upload
- **THEN** the affected run fails with a safe diagnostic and leaves other prefixes untouched

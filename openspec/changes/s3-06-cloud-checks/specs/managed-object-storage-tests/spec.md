# Spec Delta

## ADDED Requirements

### Requirement: Managed S3 checks run the same cycle on R2 and Supabase

Each configured target SHALL exercise ordinary S3 connection, byte-exact small and multipart reads, deletion preflight, deletion, cancellation and absence of backup data and uploads before teardown. Only VERIFIED or UNVERIFIED solely because complete discovery found replaceable probes unsafe to remove SHALL pass. Supabase SHALL follow the R2 skip and failure rules with its own settings.

#### Scenario: Two probes report the same public status

- **WHEN** a replaceable probe yields UNVERIFIED after full discovery and another yields UNVERIFIED after interrupted discovery
- **THEN** only the first qualifies to pass, and only if actual backup removal and absence succeed
- **AND** a timeout, surviving immutable probe or unavailable discovery fails the run even when the backup disappears

#### Scenario: Cleanup is refused

- **WHEN** inspection or unprotected deletion explicitly denies access
- **THEN** DENIED fails the managed run even if a replaceable probe also remains

#### Scenario: An endpoint changes its behavior

- **WHEN** a managed service stops accepting a required operation or leaves a file or upload behind
- **THEN** the check fails naming the target and operation even if teardown later succeeds

#### Scenario: A delete marker hides a backup version

- **WHEN** current keys are absent but independent version discovery finds a retained backup version or marker
- **THEN** the cycle fails before teardown even if teardown succeeds
- **AND** incomplete required version discovery cannot prove absence
- **AND** on disposable versioned MinIO, the test leaves retained versions and markers untouched until container disposal

#### Scenario: No remote settings are available

- **WHEN** a run has neither settings nor a required flag for a cloud target
- **THEN** only unconfigured targets skip and both container cycles remain required
- **AND** any target marked required fails without its settings

### Requirement: Supabase isolates credentials and test objects

Supabase SHALL follow R2's credential isolation, prefix and teardown rules. Before signing or sending requests, tests SHALL accept only `https://<project-ref>.storage.supabase.co/storage/v1/s3` with one DNS label for the project, port 443, no userinfo, query or fragment. Both clients SHALL preserve that base path. Tests and recovery SHALL use only a dedicated Supabase bucket that has never had versioning enabled.

#### Scenario: An unrelated host is configured

- **WHEN** otherwise complete settings point to `https://example.storage.supabase.co.invalid/storage/v1/s3`
- **THEN** validation fails naming `TEST_SUPABASE_S3_ENDPOINT` before signing or sending any request

#### Scenario: A Supabase bucket may retain hidden versions

- **WHEN** setting up a dedicated test bucket or recovering a stopped run
- **THEN** the operator must confirm `DISABLED` in the native Supabase bucket settings before writing or deleting anything
- **AND** enabled, suspended or unknown status stops the procedure even if both S3 listings are empty

#### Scenario: Supabase refuses batch deletion

- **WHEN** a run leaves ordinary probe objects or backup data under its prefix
- **THEN** teardown removes only those objects individually, rechecks the prefix and preserves any earlier failure
- **AND** failure output contains neither credential, signed requests nor response bodies

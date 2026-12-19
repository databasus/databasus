# Spec Delta

## ADDED Requirements

### Requirement: Managed S3 checks run the same cycle on R2 and Supabase

Each configured target SHALL exercise ordinary S3 connection, byte-exact small and multipart reads, deletion preflight, deletion, cancellation and absence of backup data and uploads before teardown. Before saving backups the cycle SHALL pass the connection test without requesting Object Lock and independently confirm an empty run prefix. Supabase SHALL follow the R2 skip and failure rules with its own settings.

#### Scenario: Probe cleanup is incomplete

- **WHEN** the connection test fails because deletion was refused or cleanup could not be confirmed
- **THEN** the cycle fails before backup writes even if teardown later empties the prefix

#### Scenario: The connection result disagrees with the bucket

- **WHEN** the connection check succeeds but independent inspection finds any object or unfinished upload anywhere under the run prefix, or cannot prove absence
- **THEN** the cycle fails before backup writes and before teardown, even if teardown later succeeds
- **AND** this also applies to protected probes left by bucket defaults

#### Scenario: An endpoint changes its behavior

- **WHEN** a managed service stops accepting a required operation or leaves a file or upload behind
- **THEN** the check fails naming the target and operation even if teardown later succeeds
- **AND** failures and logs exclude credentials, signed requests and provider response bodies

#### Scenario: A delete marker hides a backup version

- **WHEN** current keys are absent but independent version discovery finds a retained backup version or marker
- **THEN** the cycle fails before teardown even if teardown succeeds
- **AND** incomplete required version discovery cannot prove absence
- **AND** on disposable versioned MinIO, the test leaves retained versions and markers untouched until container disposal

#### Scenario: Only a delete marker remains

- **WHEN** the ordinary listing is empty and the only remaining entry in the run prefix is a delete marker
- **THEN** the cycle fails before teardown even though no data version remains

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

#### Scenario: A Supabase run stops abruptly

- **WHEN** a run starts writing to the dedicated bucket
- **THEN** its exact non-secret prefix must already be retrievable from the checkout independently of buffered test output
- **AND** the record survives process termination until cleanup is confirmed

#### Scenario: Supabase refuses batch deletion

- **WHEN** a failed run leaves ordinary probe objects or backup data under its prefix
- **THEN** teardown removes only those objects individually, rechecks the prefix and preserves any earlier failure
- **AND** failure output contains neither credential, signed requests nor response bodies

## MODIFIED Requirements

### Requirement: R2 checks isolate credentials and objects

Each R2 run SHALL validate the account endpoint before sending credentials, use a unique prefix and exclude credentials, signed requests and response bodies from logs, errors, outputs and retained files.

#### Scenario: Runs overlap or fail

- **WHEN** a run ends in success or failure on confirmed unversioned R2
- **THEN** teardown removes any remaining owned objects, aborts only owned uploads and confirms the entire run prefix is empty
- **AND** incomplete cleanup fails that run, preserves earlier failures and leaves other prefixes untouched

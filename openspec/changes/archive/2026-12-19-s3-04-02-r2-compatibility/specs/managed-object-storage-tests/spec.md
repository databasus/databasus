# Spec Delta

## ADDED Requirements

### Requirement: A real R2 bucket runs the shared S3 file cycle

The shared cycle SHALL check both probes, file contents, deletion preflight, deletion and cancellation on each target. R2 SHALL use a dedicated unversioned Cloudflare bucket with an empty provider region. Only a live run counts as R2 verification.

#### Scenario: A run succeeds

- **WHEN** the 1 KiB file and 20 MiB multipart stream read back with matching lengths and SHA-256 digests
- **THEN** both files must pass preflight and an independent listing must show the small object, manifest and numbered data objects before deletion
- **AND** independent listings must show no backup objects or unfinished uploads after deletion
- **AND** cancelling a separate upload after a confirmed part must leave the same empty inventory before teardown

#### Scenario: The R2 test bucket no longer qualifies

- **WHEN** independent R2 checks before probe or backup removal, after deletion or cancellation, or at teardown find history, a marker or inconclusive evidence under the R2 cleanup rules
- **THEN** the run fails and stops all further deletion, including teardown, even with empty ordinary listings

### Requirement: R2 settings follow the Neon skip policy

R2 SHALL use `TEST_R2_S3_ENDPOINT`, `TEST_R2_S3_BUCKET`, `TEST_R2_S3_ACCESS_KEY` and `TEST_R2_S3_SECRET_KEY`. The test SHALL skip only when all four are absent or empty and `TEST_IS_R2_S3_REQUIRED` is unset, empty or `false`. Setting it to `true` requires all four.

#### Scenario: Settings are optional

- **WHEN** R2 is unconfigured and optional
- **THEN** the skip names the variables and both container cycles still run

#### Scenario: Configuration or access fails

- **WHEN** a flag or endpoint is invalid, a partial or required configuration lacks a value, access is refused or the bucket is unreachable
- **THEN** the test fails naming the variable or operation

### Requirement: Unversioned test targets support individual cleanup

The shared test harness SHALL remove owned keys one at a time without batch requests on unversioned targets. It SHALL check each decoded key against the selected prefix before deleting an object or aborting an upload.

#### Scenario: An individual delete fails

- **WHEN** a target refuses removal of a key during cleanup of the current run
- **THEN** the run fails naming the key, preserves any earlier failure and leaves other prefixes untouched
- **AND** a failure during Neon's separate sweep of abandoned prefixes remains a log entry

### Requirement: R2 checks isolate credentials and objects

Each R2 run SHALL validate the account endpoint before sending credentials, use a unique prefix and exclude credentials, signed requests and response bodies from logs, errors, outputs and retained files.

#### Scenario: Runs overlap or fail

- **WHEN** a run ends in success or failure on confirmed unversioned R2
- **THEN** shared cleanup removes the isolated replaceable probes, aborts only owned uploads and confirms the entire run prefix is empty
- **AND** incomplete cleanup fails that run, preserves earlier failures and leaves other prefixes untouched

# Managed Object Storage Tests Specification

## Purpose

Checks Databasus S3 storage against a real managed object storage service, Neon Object Storage, so that S3 behavior that a MinIO container cannot reproduce stays verified.

## Requirements

### Requirement: A Neon Object Storage file cycle runs through the S3 storage

With Neon Object Storage settings available, a storage provider test SHALL use the Databasus S3 storage, configured as the storage form configures a Neon Object Storage storage, against a real Neon bucket. The test SHALL:

- pass the storage's connection test;
- save a file small enough to be stored as one object and read it back byte for byte;
- save a file large enough to be split into several multipart pieces, read it back and find the same SHA-256 digest as the saved content;
- delete both files and then find no object and no incomplete multipart upload left under the run's key prefix;
- cancel a save of a large file after its first pieces were uploaded and then find no object and no incomplete multipart upload left for that file.

The same scenario SHALL also run against a MinIO server in a container of the test harness, so that the scenario's own setup, assertions and cleanup are verified on every run without Neon. Both SHALL belong to the storage provider tests, so that `mise run test` runs them.

#### Scenario: The cycle passes

- **WHEN** the test runs with a reachable Neon bucket and valid credentials
- **THEN** every save, read and delete succeeds, both files read back intact, and nothing of the run remains in the bucket

#### Scenario: A file reads back different

- **WHEN** the content read back differs from the content saved
- **THEN** the test fails naming the file and the size or digest that differs

#### Scenario: Something of a file remains

- **WHEN** an object or an incomplete multipart upload remains under the run's prefix after a delete or after the cancelled save
- **THEN** the test fails naming each remaining key and, for an upload, its upload identifier

#### Scenario: The cycle runs without Neon

- **WHEN** `mise run test` runs without Neon Object Storage settings
- **THEN** the scenario still runs against MinIO and passes

### Requirement: Concurrent runs share one Neon bucket without interference

Several local worktrees and both CI architectures SHALL be able to run the test at once against one Neon bucket. Each run SHALL write only under its own key prefix, which carries the test's marker, a run-unique part and its creation time. When its test ends, whether it passed or failed, a run SHALL remove every object and incomplete multipart upload under its prefix, and SHALL fail naming each key it could not remove. A run killed before its cleanup leaves its objects to later runs: before its own work, a run SHALL remove the objects and incomplete multipart uploads under marked prefixes whose creation time is older than one hour, reading the time from the prefix, and SHALL leave younger ones alone. A sweep that cannot remove an object or upload of an old prefix SHALL log the key and let the run continue, because another run may be sweeping the same prefix at the same moment; only a failure of the run's own cleanup fails the test. The test SHALL NOT change or remove any object outside a marked prefix.

#### Scenario: Two runs overlap

- **WHEN** two runs of the test execute at the same time against one Neon bucket
- **THEN** both pass and neither reads or removes the other's objects

#### Scenario: A killed run left objects behind

- **WHEN** a run starts while the bucket holds objects under a marked prefix created two hours earlier and under another created five minutes earlier
- **THEN** the run removes the older prefix's objects and keeps the younger ones

#### Scenario: The sweep cannot remove an old object

- **WHEN** a run's sweep fails to remove an object of a marked prefix created two hours earlier
- **THEN** the run logs that key and goes on with its own work, and its result does not depend on the sweep

#### Scenario: Objects without the marker

- **WHEN** a run starts while the bucket holds an object created long ago outside any marked prefix
- **THEN** the run leaves it unchanged

#### Scenario: Cleanup cannot remove an object

- **WHEN** a run cannot remove one of its objects at the end
- **THEN** the test fails with a message naming that key

### Requirement: Missing Neon Object Storage settings skip locally and fail where they are required

The test SHALL read the Neon Object Storage settings from the environment variables `TEST_NEON_S3_ENDPOINT`, `TEST_NEON_S3_REGION`, `TEST_NEON_S3_BUCKET`, `TEST_NEON_S3_ACCESS_KEY` and `TEST_NEON_S3_SECRET_KEY`; `mise run test` and `mise run test-change` SHALL provide them from `.env` like the other test settings. When all five are empty or missing, the Neon test SHALL skip with a message that names them. When only some are set, the test SHALL fail naming the missing ones, so a mistyped name never turns the test off silently. `TEST_IS_NEON_S3_REQUIRED` SHALL accept `true`, `false` or an empty value; any other value SHALL fail the test with a message naming the variable. When it is `true`, missing settings SHALL fail the test instead of skipping it. An unreachable endpoint, a missing bucket or refused credentials SHALL fail the test whether or not it is required; they SHALL NOT be reported as a skip.

#### Scenario: A local run without the settings

- **WHEN** a developer runs `mise run test` without the Neon Object Storage variables in `.env`
- **THEN** the Neon test is reported as skipped with a message naming the variables
- **AND** the MinIO twin and the other tests are unaffected

#### Scenario: Settings are partly filled

- **WHEN** the test runs with the endpoint, region and bucket set but without the secret key
- **THEN** the test fails with a message naming `TEST_NEON_S3_SECRET_KEY`

#### Scenario: A required run without the settings

- **WHEN** the test runs with `TEST_IS_NEON_S3_REQUIRED=true` and no Neon Object Storage settings
- **THEN** the test fails with a message naming the missing variables

#### Scenario: An invalid required flag

- **WHEN** the test runs with `TEST_IS_NEON_S3_REQUIRED=yes`
- **THEN** the test fails with a message naming `TEST_IS_NEON_S3_REQUIRED`

#### Scenario: Wrong credentials

- **WHEN** the settings hold a secret key that the storage refuses
- **THEN** the test fails rather than skips

### Requirement: The Neon Object Storage secret key never reaches test output

Neither the secret key nor the access key SHALL appear in test output, failure messages, test logs or files the run keeps. The endpoint, the region, the bucket and object keys MAY appear, because a reader needs them to tell which bucket failed. The MinIO twin SHALL check this on every run with a deliberately wrong secret key. The testing documentation SHALL say that the Neon tests use a dedicated Neon project that holds no production data.

#### Scenario: Credentials are refused

- **WHEN** the scenario connects with a secret key that the storage refuses, Neon or its MinIO twin
- **THEN** its failure message contains neither the secret key nor the access key, and names the endpoint and the bucket

### Requirement: Garage exercises the ordinary S3 lifecycle in release checks

The required provider suite SHALL check Garage 2.6.0 compatibility exclusively through the shared file cycle on an isolated local Garage server with ordinary S3 settings and no cloud credentials. It SHALL check actual bytes, multipart completion, interrupted uploads and absence after cleanup before fixture teardown.

#### Scenario: An unversioned Garage bucket holds a backup

- **WHEN** the connection check, small file, multipart file and cancellation run on Garage
- **THEN** both files read back intact and no backup objects or uploads survive cleanup
- **AND** test teardown removes any isolated connection probes and the disposable server even after failure

#### Scenario: The real Garage check cannot complete

- **WHEN** Garage cannot start or backup deletion reports an error even though a subsequent listing is empty
- **THEN** the required check fails even if every simulated S3 failure scenario passes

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

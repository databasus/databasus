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

#### Scenario: A proxy changes Accept-Encoding on the way to Garage

- **WHEN** the same file cycle runs through a local proxy that sets Accept-Encoding to gzip on each request
- **THEN** Garage SHALL verify the original request signatures and the cycle SHALL complete with intact bytes and no leftover files or uploads
- **AND** independent inventory checks SHALL reach Garage directly without contacting Cloudflare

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

### Requirement: Unversioned test targets support individual cleanup

The shared test harness SHALL remove owned keys one at a time without batch requests on unversioned targets. It SHALL check each decoded key against the selected prefix before deleting an object or aborting an upload.

#### Scenario: An individual delete fails

- **WHEN** a target refuses removal of a key during cleanup of the current run
- **THEN** the run fails naming the key, preserves any earlier failure and leaves other prefixes untouched

### Requirement: R2 checks isolate credentials and objects

Each R2 run SHALL validate the account endpoint before sending credentials, use a unique prefix and exclude credentials, signed requests and response bodies from logs, errors, outputs and retained files.

#### Scenario: Runs overlap or fail

- **WHEN** an ordinary run ends in success or failure on confirmed unversioned R2
- **THEN** teardown removes any remaining owned objects, aborts only owned uploads and confirms the entire run prefix is empty
- **AND** incomplete cleanup fails that run, preserves earlier failures and leaves other prefixes untouched

#### Scenario: A protected run ends

- **WHEN** the native lock still applies
- **THEN** only explicitly verified locked objects may remain in the separate protected prefix when the test ends

### Requirement: Cloud retries preserve failure evidence

Only requests owned by the independent test client SHALL have a three-attempt limit including its client retries, with increasing backoff inside the deadline. Only transient failures on safe reads or conclusively uncommitted repeatable operations qualify. The harness SHALL preserve production retry and replay rules and SHALL NOT retry a provider call or a failed cycle.

#### Scenario: A response is lost

- **WHEN** an independent inspection read times out or the service throttles a test listing
- **THEN** retry within budget and fail on exhaustion
- **AND** never replay an uncertain write, multipart completion or ambiguous delete

#### Scenario: The provider violates the contract

- **WHEN** authentication, authorization, content, inventory or protection evidence fails
- **THEN** report the target and operation immediately without retrying the assertion

### Requirement: Nine S3 targets prove the same file lifecycle

Garage, MinIO, Backblaze B2, Cloudflare R2, Supabase Storage, Neon Object Storage, UpCloud Managed Object Storage and both AWS S3 buckets SHALL run the same ordinary Databasus cycle. Independent inspection of the configured bucket SHALL establish the contents of the entire run prefix before teardown. Any failed operation or incomplete evidence SHALL fail the cycle even if teardown succeeds.

#### Scenario: The connection test leaves a probe

- **WHEN** the connection test without requested retention fails or inspection cannot confirm an empty prefix immediately afterwards
- **THEN** the cycle fails before any backup write or fixture removal, even for a probe protected by a bucket default

#### Scenario: A small file and a multipart stream are saved

- **WHEN** the connection test and the empty prefix check pass
- **THEN** the cycle saves 1 KiB and 20 MiB files, checks both lengths and SHA-256 digests and verifies both deletion preflights
- **AND** before deletion an independent listing must match exactly the small object, manifest and numbered data parts

#### Scenario: An expected key has an older version

- **WHEN** current keys and content match and no marker exists but an expected key also has a noncurrent data version
- **THEN** the cycle fails before provider deletion even if teardown could remove both versions

#### Scenario: A backup disappears from the ordinary listing

- **WHEN** Databasus deletes both files or cancels another save after a confirmed part
- **THEN** each operation must leave no object, unfinished upload, historical version or delete marker before teardown
- **AND** a hidden version, a lone marker, incomplete pagination or unavailable required inspection fails the cycle
- **AND** the dedicated Supabase test bucket uses the unversioned inventory. Other targets can omit version listings only when independently established as unversioned. The two R2 inspection errors alone do not prove absence.

### Requirement: One flag requires all cloud S3 checks

`mise run test` and `mise run test-change` SHALL load cloud settings from `.env`. Each of NEON, R2, SUPABASE, B2, B2_RESTRICTED, UPCLOUD, GCS and AWS uses `TEST_<service>_S3_` with ENDPOINT, BUCKET, ACCESS_KEY, SECRET_KEY and, except for R2 and UPCLOUD, REGION. `TEST_IS_CLOUD_S3_REQUIRED` SHALL accept only `true`, `false` or empty. Setting it to `true` SHALL require all eight configurations. The Garage and MinIO containers SHALL always run in the shared suite.

#### Scenario: Local settings are optional

- **WHEN** the flag is absent, empty or `false`
- **THEN** run each configured target and skip only entirely unconfigured targets, naming their variables

#### Scenario: Configuration or access fails

- **WHEN** the flag is invalid, a cloud is partially configured or required settings are missing
- **THEN** every test using that cloud, including the R2 cleanup restart check, fails naming the invalid or missing variables before sending credentials

#### Scenario: A configured cloud is unavailable

- **WHEN** the endpoint is unreachable, the bucket is missing or credentials are refused
- **THEN** fail the cycle naming the operation even in optional mode

### Requirement: Cloud checks isolate credentials and data

Local and CI runs SHALL share dedicated test buckets. Each run SHALL use a unique random prefix without a timestamp. Validate destinations before signing and keep access keys, secret keys, signed requests and response bodies out of diagnostics and retained files.

#### Scenario: A destination belongs to another service

- **WHEN** the endpoint fails the configured service's validation
- **THEN** fail naming the variable before using credentials

#### Scenario: Cleanup follows a failure

- **WHEN** cleanup can establish ownership and protection status
- **THEN** abort only owned uploads and remove only eligible owned objects, by exact version where applicable
- **AND** verify the final inventory, preserve neighbors and report any unexpected remainder

#### Scenario: Neon runs share a bucket

- **WHEN** local worktrees and both CI architectures run concurrently against one Neon bucket
- **THEN** each uses its own unique marked prefix and leaves other runs' files and unmarked objects untouched
- **AND** on success or failure each run removes its own objects and aborts its own uploads, failing with each affected key if cleanup fails

#### Scenario: A Neon run stops before cleanup

- **WHEN** another run starts in that bucket
- **THEN** it leaves the interrupted run's objects and uploads untouched regardless of age

### Requirement: AWS covers two distinct bucket configurations

AWS SHALL require `TEST_AWS_S3_PLAIN_BUCKET` alongside `TEST_AWS_S3_BUCKET`. Both use the same credentials, region and endpoint. The original bucket SHALL run the ordinary and COMPLIANCE checks with versioning and Object Lock enabled. The plain bucket SHALL run only the ordinary cycle without versioning or Object Lock.

#### Scenario: The plain bucket cannot be confirmed

- **WHEN** the bucket names match or the plain bucket reports enabled, suspended or indeterminate versioning
- **THEN** fail before writing to the plain target, without changing bucket settings

#### Scenario: The plain bucket has never been versioned

- **WHEN** the ordinary AWS plain cycle runs
- **THEN** delete owned keys individually and verify that no objects or unfinished uploads remain under the run prefix

### Requirement: UpCloud uses the service S3 endpoint

Both clients SHALL use `https://<service>.upcloudobjects.com` with one service DNS label, port 443 and no path beyond the root, userinfo, query or fragment. The ordinary cycle SHALL discover the region and verify the inventory of a dedicated unversioned bucket.

#### Scenario: An UpCloud endpoint points to another API or host

- **WHEN** the endpoint uses the IAM or STS port or path, or a lookalike host
- **THEN** reject TEST_UPCLOUD_S3_ENDPOINT before signing or sending any request

#### Scenario: UpCloud runs without a region setting

- **WHEN** the four UpCloud connection settings are valid
- **THEN** run the shared cycle using region discovery and require an empty final inventory of objects and unfinished uploads under the run prefix

### Requirement: Supabase uses a dedicated test bucket

Both clients SHALL use `https://<project-ref>.storage.supabase.co/storage/v1/s3` with one project DNS label, port 443 and no userinfo, query or fragment. The dedicated test project SHALL use a bucket with versioning off.

#### Scenario: An unrelated host is configured

- **WHEN** the endpoint is `https://example.storage.supabase.co.invalid/storage/v1/s3` or the expected base path differs
- **THEN** reject TEST_SUPABASE_S3_ENDPOINT before signing or sending any request

#### Scenario: A version request returns an ordinary listing

- **WHEN** Supabase returns `ListBucketResult` for `ListObjectVersions`
- **THEN** the response cannot establish empty history or authorize deletion
- **AND** any required version inspection fails closed

#### Scenario: Supabase encodes the run prefix

- **WHEN** the object listing uses URL encoding
- **THEN** compare the prefix and keys after exactly one decoding step and reject mismatches before removal
- **AND** preserve literal escapes in unencoded listings

#### Scenario: The production client cannot establish safe deletion

- **WHEN** the standard read-only deletion preflight fails before a Supabase run
- **THEN** fail the cycle before writing a connection probe or attempting cleanup

#### Scenario: A stopped run leaves objects behind

- **WHEN** manual cleanup follows an interrupted Supabase run
- **THEN** remove only objects and uploads under the confirmed stopped run's unique prefix and verify both listings
- **AND** leave data untouched if ownership is uncertain or there is evidence of versioning

### Requirement: Protected backups stay pending until removal is safe

Separate protected runs SHALL verify explicit per-version COMPLIANCE retention on MinIO, B2 and AWS S3 and a native prefix lock on R2. Only confirmed protection SHALL count as an expected refusal. On failure, a bounded teardown SHALL inspect the owned prefix, remove eligible leftovers and report unconfirmed protection without losing the original failure. The application cleanup checks SHALL prove deferral, restart and eventual deletion without bypassing protection.

#### Scenario: A version is protected

- **WHEN** Databasus writes with a one-day minimum on an Object Lock bucket without default retention
- **THEN** independent reads confirm the exact immutable versions, content, mode and minimum deadline
- **AND** preflight and deletion must each identify active retention, leaving the file intact without a new marker

#### Scenario: An unrelated error leaves a protected file intact

- **WHEN** either operation reports denied access, incomplete inventory or uncertain protection
- **THEN** the protection check fails even if the version still reads back intact

#### Scenario: R2 refuses a locked key

- **WHEN** an ordinary write without S3 retention succeeds under the locked R2 prefix and Databasus attempts to delete that key
- **THEN** require HTTP 409 `ObjectLockedByBucketPolicy` from that delete and confirm the original content remains readable
- **AND** a failure before deletion, a permissions error or a different conflict fails the check
- **AND** earlier removal of an unlocked part cannot establish completion

#### Scenario: Cleanup resumes

- **WHEN** a recorded deadline blocks a claim or the provider reports active protection
- **THEN** the request survives restart and no protected version is removed
- **AND** once protection ends a fresh attempt removes the remaining file, confirms absence and clears the request

### Requirement: A tenth S3 cycle exercises restricted B2 permissions

The restricted B2 target SHALL run the same ordinary lifecycle and independent inventory checks as the other nine targets using a separate private, versioned bucket with Object Lock disabled and its own bucket-scoped Read and Write key. The original B2 cycle and COMPLIANCE check SHALL retain their original credentials and bucket.

#### Scenario: The restricted key can delete versions

- **WHEN** a real ordinary version exists
- **THEN** the test must independently confirm HTTP 403 and an explicit, consistent XML AccessDenied code in each original response for bucket Object Lock, version retention and legal hold
- **AND** both deletion preflights and actual cleanup must pass, leaving the run prefix empty before teardown

#### Scenario: The wrong permissions would hide the regression

- **WHEN** any expected denial is missing or the restricted and regular B2 targets share a bucket or key
- **THEN** the test fails without substituting credentials or exposing secrets

### Requirement: Google Cloud Storage runs the shared S3 file cycle

The shared cloud matrix SHALL include GCS under the same flag and lifecycle requirements as the other ordinary targets. Use the S3-compatible XML API, bucket-scoped HMAC credentials and a dedicated private bucket with versioning, soft delete and retention off. The independent inspector SHALL confirm unversioned storage before writes.

#### Scenario: The dedicated bucket is configured

- **WHEN** the shared matrix runs with all five GCS settings and signing region `auto`
- **THEN** GCS runs the shared cycle defined in “Nine S3 targets prove the same file lifecycle” and reports its own result

#### Scenario: Versioning cannot be confirmed

- **WHEN** bucket versioning is enabled, suspended or indeterminate
- **THEN** fail before writing probes or attempting removal and leave bucket settings unchanged

### Requirement: GCS test credentials stay on the Google endpoint

Before signing, both clients SHALL accept only `https://storage.googleapis.com` as the configured `TEST_GCS_S3_ENDPOINT`, with optional explicit port 443 and an optional trailing slash. Both SHALL validate the TLS certificate for the final request host, including when the provider adds the bucket as a subdomain. Neither client SHALL forward credentials on redirects.

#### Scenario: An unsafe destination is supplied

- **WHEN** the endpoint uses HTTP, another host or port, userinfo, a non-root path, query or fragment
- **THEN** reject the configuration naming only the offending variable without contacting that destination or exposing credentials

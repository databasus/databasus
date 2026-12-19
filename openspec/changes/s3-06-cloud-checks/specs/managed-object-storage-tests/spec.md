# Spec Delta

## ADDED Requirements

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

### Requirement: Protected backups stay pending until removal is safe

Separate protected runs SHALL verify explicit per-version COMPLIANCE retention on MinIO, B2 and AWS S3 and a native prefix lock on R2. Only confirmed protection SHALL count as an expected refusal. The application cleanup checks SHALL prove deferral, restart and eventual deletion without bypassing protection.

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

### Requirement: Cloud retries preserve failure evidence

Only requests owned by the independent test client SHALL have a three-attempt limit including its client retries, with increasing backoff inside the deadline. Only transient failures on safe reads or conclusively uncommitted repeatable operations qualify. The harness SHALL preserve production retry and replay rules and SHALL NOT retry a provider call or a failed cycle.

#### Scenario: A response is lost

- **WHEN** an independent inspection read times out or the service throttles a test listing
- **THEN** retry within budget and fail on exhaustion
- **AND** never replay an uncertain write, multipart completion or ambiguous delete

#### Scenario: The provider violates the contract

- **WHEN** authentication, authorization, content, inventory or protection evidence fails
- **THEN** report the target and operation immediately without retrying the assertion

### Requirement: One flag requires all cloud S3 checks

`mise run test` and `mise run test-change` SHALL load cloud settings from `.env`. Each of NEON, R2, SUPABASE, B2, UPCLOUD and AWS uses `TEST_<service>_S3_` with ENDPOINT, BUCKET, ACCESS_KEY, SECRET_KEY and, except for R2 and UPCLOUD, REGION. `TEST_IS_CLOUD_S3_REQUIRED` SHALL accept only `true`, `false` or empty. Setting it to `true` SHALL require all six. Both containers SHALL always run in the shared suite.

#### Scenario: Local settings are optional

- **WHEN** the flag is absent, empty or `false`
- **THEN** run each configured cloud and skip only entirely unconfigured clouds, naming their variables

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

## MODIFIED Requirements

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
- **THEN** only explicitly verified locked objects may remain in the separate protected prefix until expiry

## REMOVED Requirements

### Requirement: Concurrent runs share one Neon bucket without interference

**Reason**: The shared isolation requirement covers concurrency and cleanup. Neon storage tests no longer sweep older prefixes.

**Migration**: Manually remove leftover objects and abort incomplete uploads only under a confirmed stopped run's prefix.

### Requirement: Missing Neon Object Storage settings skip locally and fail where they are required

**Reason**: The shared cloud settings rule replaces the Neon-specific switch.

**Migration**: Remove `TEST_IS_NEON_S3_REQUIRED`. Use `TEST_IS_CLOUD_S3_REQUIRED=true` to require all six clouds. Keep the existing Neon connection settings.

### Requirement: R2 settings follow the Neon skip policy

**Reason**: R2 follows the same shared flag as the other clouds.

**Migration**: Remove `TEST_IS_R2_S3_REQUIRED`. Keep the four R2 connection settings and use the shared flag for mandatory runs.

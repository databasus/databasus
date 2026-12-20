# Test plan

## Scenario matrix

Each ordinary cycle checks connection, upload, readback, cancellation, deletion and final inventory. Local regression cases supplement the nine cycles and four protection checks. See [Development verification](#development-verification) for live results.

| Environment | Target | Versioning | Scenarios |
|---|---|---|---|
| Cloud | AWS S3 | Enabled | Ordinary cycle and explicit COMPLIANCE on the Object Lock bucket |
| Cloud | AWS S3 plain | Never enabled | Ordinary cycle with individual deletes and no Object Lock |
| Cloud | Backblaze B2 | Enabled | Ordinary cycle and explicit COMPLIANCE |
| Cloud | Cloudflare R2 | Off | Ordinary cycle and native lock refusal on deletion after a write without S3 retention |
| Local run with cloud credentials | Cloudflare R2 | Off | Cleanup stays pending after clearing the minimum and restarting. Outside the thirteen required CI results. |
| Cloud | Supabase | Off | Deletion preflight before writes and ordinary cycle |
| Cloud | Neon | Off | Ordinary cycle and isolation of concurrent prefixes |
| Cloud | UpCloud | Off | Region discovery and ordinary cycle |
| Container | Garage | Off | Ordinary cycle, interruption and isolated probe cleanup |
| Container | MinIO | Off | Ordinary cycle, overlapping runs, preservation of an interrupted Neon prefix, region discovery and refused cleanup |
| Container | MinIO | Enabled without Object Lock | Hidden versions, delete markers and cancellation after a committed chunk |
| Container | MinIO | Enabled with Object Lock | COMPLIANCE, default retention, restart and legal hold on one chunk until released |
| Local HTTP fixture | R2 responses | Off | Partial deletion followed by a bucket lock refusal and successful resumption after release |
| Local HTTP fixture | S3 responses | Suspended | Old and null versions, failed deletion and preservation of markers |
| Local HTTP fixture | S3 responses | Varies | Governance, missing or conflicting protection evidence, incomplete listings, transient errors and lost responses |

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared cycle and inventory | [06.02 test plan](../2026-12-20-s3-06-02-cloud-cycles/tests.md) | The required children reuse every ordinary cycle, including prefix isolation, deletion and cancellation. |
| Cloud clients | [06.01 test plan](../2026-12-20-s3-06-01-cloud-compatibility/tests.md) | The four protection checks rely on the same compatibility rules and independent clients. |
| Protection and gateway errors | [06.03 test plan](../2026-12-20-s3-06-03-cloud-protection/tests.md) | Verify all four protection results and reject false positives before rollout. |
| Workflow | scripts suite | Check the thirteen declarations under `REQUIRED_TESTS`, both architectures and credential isolation in `neon_secret_test.py`. Assert distinct AWS plain and versioned declarations. Check uncached serial race runs, shared flag, commented examples, and logical Neon isolation. The existing `ReleaseGateTest` verifies that version selection and publishing depend on every release gate. |
| Required results | scripts suite | Exercise the runner with real Go tests in `native_runner_selection_test.py:195–289`. Skip each required child in turn with the other passing. With a passing required peer, a child missing, skipped, failed or passing only in another package must cause a nonzero exit and the exact `required CI check did not pass: <package> <child>` diagnostic. Expect success when all tests pass and the process exits zero. |
| Process exit | Same Go fixture | After successful preflight, enable a mode where `TestMain` calls `os.Exit(1)` after `m.Run()` returns zero. Confirm all required children passed and no individual test failed. Require a nonzero group exit without a missing-result diagnostic. |

## Development verification

On 2026-12-19 read-only checks confirmed UpCloud access, Object Lock without default retention on B2 and AWS, and no versioning status on the plain AWS and Supabase buckets. The operator confirmed the one-day R2 rule covers only `databasus_locked/`. These prerequisites do not count as passing cycles.

On 2026-12-19 the [task 1.1 command](tasks.md) passed on Linux amd64 with the [release runner flags](../../../../scripts/testing/backend_runs.py#L15-L24). All thirteen children passed in the serial run (229.915 s). Supabase passed the read-only deletion preflight before the connection probe. Each cycle verified the entire prefix was empty after deletion and cancellation. Protection tests used a direct write and read instead of a connection probe.

| Target | Child | Connection | Independent inventory | Protection | Result |
|---|---|---|---|---|---|
| Garage | `TestGarageObjectStorage/removes_backup_files_and_unfinished_uploads_after_cancellation` | Pass | Empty | — | Pass |
| MinIO | `TestNeonObjectStorageCycleOnContainer/passes_both_runs_and_leaves_nothing_when_two_runs_share_a_bucket` | Pass | Empty | — | Pass |
| Neon | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_NEON` | Pass | Empty | — | Pass |
| R2 | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_R2` | Pass | Empty | — | Pass |
| Supabase | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_SUPABASE` | Pass | Empty | — | Pass |
| B2 | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_B2` | Pass | Empty | — | Pass |
| UpCloud | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_UPCLOUD` | Pass | Empty | — | Pass |
| AWS versioned | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_AWS` | Pass | Empty | — | Pass |
| AWS plain | `TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_AWS_plain` | Pass | Empty | — | Pass |
| MinIO | `TestMinIOObjectStorageProtection/retains_the_original_version_with_explicit_compliance` | Write and read passed | Original version only | COMPLIANCE | Pass |
| B2 | `TestCloudObjectStorageProtection/preserves_the_backup_when_deletion_is_locked_on_B2` | Write and read passed | Original version only | COMPLIANCE | Pass |
| R2 | `TestCloudObjectStorageProtection/preserves_the_backup_when_deletion_is_locked_on_R2` | Write and read passed | Original key only | Native 409 | Pass |
| AWS versioned | `TestCloudObjectStorageProtection/preserves_the_backup_when_deletion_is_locked_on_AWS` | Write and read passed | Original version only | COMPLIANCE | Pass |

Earlier runs reproduced B2's 404 for unset version policies and the final AWS upload markers on both buckets. The local regressions and the live checks passed after the [compatibility fixes](../2026-12-20-s3-06-01-cloud-compatibility/design.md#compatibility-evidence). Separate race runs failed at the connection probe on R2 and UpCloud. Both passed in isolation and in an earlier full run at the original 10-second limit. The main probe deadline is now 30 seconds. On failure, aborting the multipart upload and cleaning the first verified probe can each take another two seconds. TestTestConnectionMultipartFailure exercises the deadline with a stalled part and verifies cleanup. The R2 gateway fixture counts a throttled read followed by a terminal unsupported response. The harness never repeats a provider call or cycle. The pre-split task 1.1 run with the 30-second connection budget passed all thirteen checks in 185.934 seconds.

A local Go overlay delayed the first commit response in `TestTestConnection/isolates_concurrent_probes_when_versioning_is_disabled` by 11 seconds. The race run passed with all the original write, read and removal assertions. A second overlay stalled UpCloud region discovery after HTTP 200 on the second attempt. The client timed out after 15 seconds and both clients reused the third response. The race test passed in 16.47 seconds. The permanent fixture interrupts the body immediately to avoid adding this wait to CI. Another local response returned `AccessDenied` for UpCloud location. The SDK selected `us-east-1` until the inspection client started rejecting the denial. The permanent case now verifies one request and a failure. The live UpCloud cycle passed with `-race` in 18.45 seconds after this change. An interrupted HTTP 429 body initially stopped listing before the first retry. With buffering, the fixture recovered after interrupted 429 and 503 responses. A local overlay stalled the 503 body until the 30-second timeout. The third request succeeded and the race test passed in 30.26 seconds. All gateway fixtures passed ten consecutive runs with `-race -count=10 -shuffle=on`.

`mise run lint` and `mise run test-change s3-06-cloud-checks` passed on Linux amd64. Two local MinIO overlays forced mismatches in the provider and independent readbacks. Both tests reported the mismatch and the protected object remaining after teardown. The independent error reported lengths and omitted the injected payload.

Two local Supabase overlays exercised the refusal fixture. Allowing cleanup after failed preflight caused the test to detect an unexpected listing. Adding a second diagnostic left the test passing.

Each of the four changes passed its own `mise run test-change` selection. The final combined selection ran 434 Go tests. Of 370 script tests, 369 passed and the Windows account management check skipped on Linux.

One local serial race run overlapped other local and hosted tests and failed during the protected B2 save. The other twelve children passed. The failure did not identify which save request failed. The isolated B2 check passed in 6.06 seconds with a local HTTP trace recording three responses during save. A later race run on B2 passed the protected write and the ordinary cycle in 34.507 seconds. No write retry or timeout change was introduced for this failure.

A protection run during local linting failed at the 1 KiB save on R2 after 16 seconds. The redacted failure did not identify whether region discovery or the PUT failed. An isolated race test using request timings recorded two responses in the first second of the save and passed the full protection case in 3.24 seconds. The cause remains unknown. The harness does not replay a failed save.

### Native CI verification

[Temporary S3 checks](https://github.com/databasus/databasus/actions/runs/50541964231) ran the storage group twice per architecture on 2026-12-19. Each of the four independent jobs passed 99 tests, including all thirteen required children, on its first attempt. The temporary branch used the remote develop revision plus the S3 dependencies and provider files. At the time of this run all 110 provider files matched the working tree. The subsequent split extracted the independent client constructor and separated its cancellation test from the unreachable endpoint case. The workflow reused the storage group preflight and test step with read-only repository permissions. It had no release jobs. We removed the branch after the run.

| Native Linux runner | First Go package run | Second Go package run |
|---|---:|---:|
| amd64 | 205.805 s | 194.831 s |
| arm64 | 327.439 s | 329.022 s |

[The run with the revised child names](https://github.com/databasus/databasus/actions/runs/50545405312) passed 101 tests per architecture, including the independent protected reads and the failed first UpCloud region request. The Go package took 227.287 seconds on amd64 and 302.105 seconds on arm64. We removed the temporary branch. Later local checks covered interrupted response bodies, bounded protected reads, failure cleanup after a content mismatch and the exact request count for denied versioning.

These samples cover concurrent use of the shared buckets and the configured credentials. They cannot rule out failures during a longer outage. The release workflow itself was not dispatched.

## Series comparison

Line counts include pending files, moves and removals. The implementation column includes workflow code. Test support includes test fixtures, script tests, test images and the example environment. Counts exclude prose, generated files, dependency manifests and locks. We compared the union of affected files using `git diff --no-renames --name-only` and `git show`. For the series baseline we applied unrelated desktop changes to shared workflow and translation files in a temporary Git index.

| Scope | Implementation before → after | Test support before → after |
|---|---:|---:|
| 06 from `f0290b85` | 2,621 → 2,670 | 5,975 → 6,739 |
| 01–06 from `e93e4826` | 26,397 → 27,450 | 12,908 → 16,078 |

The 06 comparison now includes the deleted key redactor and the two existing S3 tests sharing the cancellation reader. These files already belonged to the wider series. On the same expanded scope the follow-up reduced test support from 6,856 to 6,739 lines. Production and workflow code stayed at 2,670 lines.

Each change has its own additions budget. Measured from the individual proposal baselines with `git diff --numstat -M`, 01 added 350 lines, 02 added 210, 03.01–05 added 1,250, 499, 500, 337 and 373, 04.01–02 added 356 and 500, and the two 05 changes added 499 and 208. The budget script measured 500 additions for 06.01, 606 for 06.02, 488 for 06.03 and 200 for 06.04. These figures measure different scopes and cannot be summed to get net growth.

The series replaced the production MinIO client with AWS SDK for Go v2 and the Garage simulation with a real container. MinIO remains an independent test client. This change removes the Neon prefix sweep, the two per-service flags and the simulated CI child process. The real Go fixture checks required results and process exit. See the exclusions below for lost coverage.

## Not selected

We deliberately exclude cloud lifecycle configuration and automatic deletion of protected test objects after retention ends. The Databasus cleanup and restart tests remain required.

Remove the MinIO cases that replace file contents or deny multipart listing before cancellation. The two diagnostics lose dedicated coverage. Skip artificial removal of a numbered part. The shared cycle still checks SHA-256, the exact inventory and an uploaded part before cancellation.

UpCloud Object Lock requires separate closed beta access. Only the ordinary cycle is required there.

No engines, UI, HTTP contracts or release triggers change. Local fixtures cannot certify native CI. Skips provide no hosted evidence. Interrupted Neon Object Storage and Supabase runs require manual cleanup.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage
backend ./internal/modules/storages/internal/providers/s3 -run TestCheckDeletion|TestDeleteFile|TestResumeLegacyDeletion|TestTestConnection|TestSaveFile|TestOpenFile|TestEndpointRouting|TestDiscoverRegion|TestGateway
backend ./internal/modules/storages -run TestStorageFileCleanup|TestS3Compliance|TestTestStorageProtection|TestS3MultipartProbe|TestS3Gateway|TestS3SettingsRevisions|TestS3Publication|TestS3Endpoint|TestS3SavedEndpoint
backend ./internal/modules/storages/internal/files -run TestRunPass|TestClaimDue
suite scripts
```

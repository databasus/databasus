# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed scenarios, configuration and guide | ObjectStorage tests and TestKeyRedactor in the provider root | Run configured Supabase and the existing R2 cycle. Check partial, invalid, optional and required Supabase settings, encoding and redaction. Reject an unrelated host, a lookalike suffix and a wrong path before signing or sending requests. Verify both clients preserve the valid hosted path. Require actual backup absence. Retain Garage and Neon coverage. |
| Probe cleanup | Shared ObjectStorage cycles | Require success without requested retention and independent absence before backup writes. Seed a leftover probe, a key outside the probe subdirectory and an unfinished upload in separate isolated runs. Fail before backup writes on each, interrupted discovery or denied deletion, even if teardown succeeds. Preserve neighbors and history checks. |
| Independent inventory | TestNeonObjectStorageCycleOnContainer and R2 | Keep R2 restricted to confirmed unversioned storage. In one versioned MinIO bucket use two isolated prefixes. Hide a data version under a marker in one. In the other leave only a marker after deleting the exact data version. Verify each fixture by version listing and require an empty ordinary listing in each. Check each prefix independently and require two failures before teardown. Preserve both inventories and hidden keys until container disposal. Incomplete required version inspection must also fail. |
| Individual teardown | TestGarageObjectStorage and TestNeonObjectStorageCycleOnContainer | Add an owned unfinished upload alongside the interrupted Garage probe. Require only the original failure, empty final inventory and unchanged neighbor bytes. In the existing MinIO delete refusal, keep the batch rejection and key assertion. Verify the refused object alone remains and the owned upload is aborted. |
| Failure diagnostics | TestNeonObjectStorageCycleOnContainer | Exercise the managed detail policy in the MinIO refusal with synthetic credentials, a signed URL and distinctive response text in the error. Require the bucket, endpoint and operation in that failure. Exclude both keys, the signed request and response text from failures and logs. Check target and operation on inventory failure too. |
| Interrupted run | One-time local check with the existing gateway | Hold the first write, read the exact prefix from the checkout’s `temp/supabase-runs/` and match it to the request. Accept the write, terminate the isolated test process abruptly before cleanup and recover the same prefix without test output. Verify the record excludes credentials. Clean that prefix and its record, leaving a concurrent run intact. Record the outcome here. |
| Supabase setup and recovery | Review the procedure in docs/testing.md | Verify the guide explains project-wide key access and the dedicated project boundary. Require native `DISABLED` on the dedicated bucket at setup and again before recovery. With enabled, suspended or unreadable status, stop without writes, deletes, aborts or an absence claim despite empty S3 listings. For a confirmed stopped run use the prefix recorded before writing, exclude a live neighbor and verify both final listings. |

## Not selected

- No release trigger, engine, user interface or production client changes. Live tests may skip without settings locally. A local skip leaves hosted compatibility unverified. Release workflow checks belong to 07.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
```

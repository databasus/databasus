# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed scenarios, configuration and guide | ObjectStorage tests and TestKeyRedactor in the provider root | Run configured Supabase and the existing R2 cycle. Check partial, invalid, optional and required Supabase settings, encoding and redaction. Reject an unrelated host, a lookalike suffix and a wrong path before signing or sending requests. Verify both clients preserve the valid hosted path. Require actual backup absence. Run without requested retention. Require success and independent absence before backup writes. Reuse the leftover case from 05 and include objects outside the probe subdirectory. Fail on interrupted discovery, denied deletion or a leftover probe or upload even if teardown succeeds. Retain Garage and Neon coverage. |
| Independent inventory | TestNeonObjectStorageCycleOnContainer and R2 | Keep R2 restricted to confirmed unversioned storage. In one versioned MinIO bucket use two isolated prefixes. Hide a data version under a marker in one. In the other leave only a marker after deleting the exact data version. Verify each fixture by version listing and require an empty ordinary listing in each. Check each prefix independently and require two failures before teardown. Preserve both inventories and hidden keys until container disposal. Incomplete required version inspection must also fail. |
| Individual teardown | TestGarageObjectStorage and the shared cycle from 05 | Keep individual probe deletes and no extra deletes on success. In the interrupted Garage run add an unfinished upload alongside the probe. Through the existing proxy assert zero batch calls, one individual delete for the probe and one abort for that upload ID. Require only the original interruption failure, an empty final inventory of objects and uploads and unchanged neighbor bytes. |
| Interrupted run | One-time local check with the existing gateway | Hold the first write, read the exact prefix from the checkout’s `temp/supabase-runs/` and match it to the request. Accept the write, terminate the isolated test process abruptly before cleanup and recover the same prefix without test output. Verify the record excludes credentials. Clean that prefix and its record, leaving a concurrent run intact. Record the outcome here. |
| Supabase setup and recovery | Review the procedure in docs/testing.md | Verify the guide explains project-wide key access and the dedicated project boundary. Require native `DISABLED` on the dedicated bucket at setup and again before recovery. With enabled, suspended or unreadable status, stop without writes, deletes, aborts or an absence claim despite empty S3 listings. For a confirmed stopped run use the prefix recorded before writing, exclude a live neighbor and verify both final listings. |

## Not selected

- No release trigger, engine, user interface or production client changes. Live tests may skip without settings locally. A local skip leaves hosted compatibility unverified. Release workflow checks belong to 07.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
```

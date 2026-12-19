# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed scenarios, configuration and guide | ObjectStorage tests and TestKeyRedactor in the provider root | Run configured Supabase and the existing R2 cycle. Check partial, invalid, optional and required Supabase settings, encoding and redaction. Reject an unrelated host, a lookalike suffix and a wrong path before signing or sending requests. Verify both clients preserve the valid hosted path. Require actual backup absence. Require VERIFIED and independent absence before backup writes. Fail on interrupted discovery, denied deletion or a leftover probe or upload even if teardown succeeds. Retain Garage and Neon coverage. |
| Independent inventory and teardown | ObjectStorage cycles with a versioned MinIO bucket and a batch-rejecting gateway | Keep R2 restricted to confirmed unversioned storage. On MinIO hide an owned version under a marker. Require an empty ordinary listing and a failed verdict before teardown. Verify that both version and marker remain untouched and the key stays hidden until container disposal. Incomplete required version inspection also fails before teardown. On confirmed ordinary storage require zero batch calls, individual probe deletion by the connection check, no extra deletes on success, scoped cleanup of leftovers and uploads after injected failure, clean final inventory and intact neighbors. |
| Interrupted run | One-time local check with the existing gateway | Hold the first write, read the exact prefix from the checkout’s `temp/supabase-runs/` and match it to the request. Accept the write, terminate the isolated test process abruptly before cleanup and recover the same prefix without test output. Verify the record excludes credentials. Clean that prefix and its record, leaving a concurrent run intact. Record the outcome here. |
| Supabase setup and recovery | Review the procedure in docs/testing.md | Require native `DISABLED` on the dedicated bucket at setup and again before recovery. With enabled, suspended or unreadable status, stop without writes, deletes, aborts or an absence claim despite empty S3 listings. For a confirmed stopped run use the prefix recorded before writing, exclude a live neighbor and verify both final listings. |

## Not selected

- No release trigger, engine, user interface or production client changes. Live tests may skip without settings locally. A local skip leaves hosted compatibility unverified. Release workflow checks belong to 07.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
```

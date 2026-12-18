# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed scenarios, configuration and guide | ObjectStorage tests and TestKeyRedactor in the provider root | Run configured Supabase and the existing R2 cycle. Check partial, invalid, optional and required Supabase settings, endpoint paths, encoding and redaction. Require actual backup absence. With identical UNVERIFIED status, allow only replaceable probes with complete discovery and fail on interruption or residual immutable versions. Separately require DENIED and a failed cycle on explicit refusal. Retain Garage and Neon coverage. |
| Independent inventory and teardown | ObjectStorage cycles with a versioned MinIO bucket and a batch-rejecting gateway | Keep R2 restricted to confirmed unversioned storage. On MinIO hide an owned version under a marker. Require an empty ordinary listing and a failed verdict before teardown. Check the marker still exists when the data version delete arrives. Refuse that delete and confirm both remain and the key is hidden. Allow deletion and verify by listing that the data version is gone before marker removal. Confirm final absence. Incomplete required version inspection fails. On confirmed ordinary storage require zero batch calls, individual removal of owned probes and leftovers on success and injected failure, scoped aborts, clean final inventory and intact neighbors. |
| Supabase setup and recovery | Review the procedure in docs/testing.md | Require native `DISABLED` on the dedicated bucket at setup and again before recovery. With enabled, suspended or unreadable status, stop without writes, deletes, aborts or an absence claim despite empty S3 listings. For a confirmed stopped run use the prefix recorded before writing, exclude a live neighbor and verify both final listings. |

## Not selected

- No release trigger, engine, user interface or production client changes. Live tests may skip without settings locally. A local skip leaves hosted compatibility unverified. Release workflow checks belong to 07.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
```

# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed scenarios, configuration and guide | ObjectStorage tests and TestKeyRedactor in the provider root | Run configured Supabase and the existing R2 cycle. Check partial, invalid, optional and required Supabase settings, endpoint paths, encoding and redaction. Require actual backup absence. With identical UNVERIFIED status, allow only replaceable probes with complete discovery and fail on interruption or residual immutable versions. Separately require DENIED and a failed cycle on explicit refusal. Retain Garage and Neon coverage. |
| Independent inventory and teardown | ObjectStorage cycles with a versioned MinIO bucket and a batch-rejecting gateway | Hide an owned version under a marker. Require an empty ordinary listing, a failed verdict before teardown and subsequent removal by version ID including the marker. Incomplete required version inspection fails. On confirmed ordinary storage require zero batch calls, individual removal of owned probes and leftovers on success and injected failure, scoped aborts, clean final inventory and intact neighbors. Confirm the prefix is available before writing and that recovery for a stopped run excludes a live neighbor. |

## Not selected

- No release trigger, engine, user interface or production client changes. Live tests may skip without settings locally. A local skip leaves hosted compatibility unverified. Release workflow checks belong to 07.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
```

# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Managed scenarios, configuration and guide | ObjectStorage tests and TestKeyRedactor in the provider root | Use local MinIO and controlled gateways to verify both target decisions, endpoint paths, cleanup before and after failure, foreign prefixes, encoding and redaction. Require actual backup absence. With identical UNVERIFIED status, allow only replaceable probes with complete discovery and fail on interruption, residual immutable versions or denial. Include mandatory Garage and unchanged Neon checks. |
| Independent inventory and teardown | ObjectStorage cycles with a versioned MinIO bucket and a batch-rejecting gateway | Hide an owned version under a marker. Require an empty ordinary listing, a failed verdict before teardown and subsequent removal by version ID including the marker. Incomplete required version inspection fails. On confirmed ordinary storage require zero batch calls, individual removal of owned probes and leftovers on success and injected failure, scoped aborts, clean final inventory and intact neighbors. |
| Workflow and secret policy | scripts suite | Check weekly event, workflow permissions, required settings, pinned actions, independent failures and release isolation. Simulate a passing parent with missing, wrong-package, skipped, failed or passing child. Only the exact child pass qualifies. Require race detection and credential-free architecture and group timing artifacts for tests and subtests on success and failure. |

## Not selected

- No release trigger, engine, user interface or production client changes. Live tests may skip without settings locally. Local checks do not establish hosted compatibility or actual schedule execution.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
suite scripts
```

# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared lifecycle | ObjectStorage cycles and TestKeyRedactor in the provider root | Require TestNeonObjectStorageCycleOnContainer/passes_both_runs_and_leaves_nothing_when_two_runs_share_a_bucket for MinIO. Check both recorders and both prefixes. Run Garage and each configured cloud. Check connect, both stored layouts, length and digest, preflight, deletion, cancellation after a confirmed part and independent absence before teardown. Verify the isolated probe prefix is empty too. Preserve overlap, failure cleanup and credential redaction. |
| One-time development verification | Real R2 and Supabase children from 06 | Require the named child pass and independent proof of absence per service in task 1.2. Record the date, child, outcome and safe failure stage here. No raw output or credentials. |
| Independent evidence | MinIO and gateway scenarios from 06 | After successful readback omit the small key, manifest or numbered part from the raw listing in turn. Fail even when later cleanup succeeds. Cover hidden versions, markers, unfinished uploads, incomplete pagination and the paired R2 refusals. Check foreign prefixes survive. |
| CI results | scripts suite, including neon_secret_test.py | Assert all five exact declarations on both architectures. Run one combined five-pass fixture. In separate variants omit MinIO, give Garage the wrong package, skip Neon, fail R2 or omit Supabase. Keep parents and peers passing. Require nonzero exit naming the offending package and child each time. Preserve the logical Neon check, weekly isolation and release prerequisites. |
| Settings and guide | Cloud settings tests and scripts suite | Check absent optional, partial, refused and required missing settings per cloud. Verify commented examples preserve injected values. Assert the exact group, step, flags and secrets, and no credentials in preparation, logs, artifacts or unrelated jobs. |

## Development verification

- R2 and Supabase are both outstanding until task 1.2 records their individual results. Routine local runs may skip unconfigured targets.

## Not selected

- No production code, engine or UI changes. Offline checks cannot certify hosted behavior or native CI execution. An unconfigured local cloud skip gives no evidence of a hosted pass.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
suite scripts
```

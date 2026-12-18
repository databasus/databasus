# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared lifecycle | ObjectStorage cycles and TestKeyRedactor in the provider root | Require TestNeonObjectStorageCycleOnContainer/passes_both_runs_and_leaves_nothing_when_two_runs_share_a_bucket for MinIO. Require both complete cycles, one discovering the region with a blank setting and one using an explicit region. Check both recorders and prefixes. Run Garage and each configured cloud. Check connect, both stored layouts, length and digest, preflight, deletion, cancellation after a confirmed part and independent absence before teardown. Verify the isolated probe prefix is empty too. Preserve overlap, failure cleanup and credential redaction. |
| One-time development verification | Real Supabase child from 06 | Require the named child pass and independent proof of absence in task 1.1. Record the date, child, outcome and safe failure stage here. No raw output or credentials. |
| Independent evidence | MinIO and shared inventory from 04 and 06 | After successful readback omit the small key, manifest or numbered part from the raw listing in turn. Fail even when later cleanup succeeds. Cover hidden versions, markers, unfinished uploads, incomplete pagination and unavailable version inspection. Check foreign prefixes survive. |
| CI results | scripts suite, including neon_secret_test.py | Assert all five exact declarations on both architectures. Run one combined five-pass fixture. In separate variants omit MinIO, give Garage the wrong package, skip Neon, fail R2 or omit Supabase. Keep parents and peers passing. Require nonzero exit naming the offending package and child each time. Preserve the logical Neon check and release prerequisites. |
| Settings and guide | Cloud settings tests and scripts suite | Check absent optional, partial, refused and required missing settings per cloud. Verify commented examples preserve injected values. Assert the exact group, step, flags and secrets (four R2, five Neon and five Supabase), and no credentials in preparation, logs, artifacts or unrelated jobs. |

## Development verification

- Supabase is outstanding until task 1.1 records its result. R2 may skip locally without settings. Release CI requires the real R2 result from 04 on both architectures.

## Not selected

- No production code, engine or UI changes. Offline checks cannot certify hosted behavior or native CI execution. An unconfigured local cloud skip gives no evidence of a hosted pass.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
suite scripts
```

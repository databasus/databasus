# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared lifecycle | ObjectStorage cycles and TestKeyRedactor in the provider root | Require TestNeonObjectStorageCycleOnContainer/passes_both_runs_and_leaves_nothing_when_two_runs_share_a_bucket for MinIO. Require both complete cycles, one discovering the region with a blank setting and one using an explicit region. Check both recorders and prefixes. Run Garage and each configured cloud. Require a successful connection test without requested retention and independently confirm an empty run prefix before backup writes. Check both stored layouts, length and digest, preflight, deletion, cancellation after a confirmed part and independent absence before teardown. Preserve overlap, failure cleanup and credential redaction. |
| One-time development verification | Real Supabase child from 06 | Require the named child pass and independent proof of absence in task 1.1. Record the date, child, connection test outcome, independent absence checks, outcome and any safe failure stage here. No raw output or credentials. |
| Independent evidence | MinIO and shared inventory from 04-02 and 06 | Require the exact small key, manifest and numbered part in every successful cycle. In one MinIO run omit the numbered part from the raw listing after readback. Require failure before provider deletion even when later cleanup succeeds. Cover hidden versions, markers, unfinished uploads, incomplete pagination and unavailable version inspection. Check foreign prefixes survive. |
| CI results | scripts suite, including neon_secret_test.py | Assert all five exact declarations and uncached race execution on both architectures. Extend the existing fixture with one run where all five pass. In four separate runs omit MinIO, give Garage the wrong package, skip R2 or fail Supabase. Keep parents and peers passing. Require nonzero exit naming the offending package and child each time. Also reject a failed process with five passing children. Preserve the logical Neon check and release prerequisites. |
| Settings and guide | Cloud settings tests and scripts suite | Check absent optional, partial, refused and required missing settings per cloud. Verify commented examples preserve injected values. Assert the exact group, step, flags and secrets (four R2 without a region, five Neon and five Supabase), and no credentials in pull requests, preparation, logs, caches, outputs, artifacts or unrelated jobs. Fail on each missing R2 secret without borrowing another target’s settings. |

## Development verification

- Local Supabase access is a prerequisite for starting 07. The live pass is outstanding until task 1.1 records its result. R2 may skip locally without settings. Once 07 is active, release CI requires both hosted results alongside Neon on both architectures.

## Not selected

- No production code, engine or UI changes. Offline checks cannot certify hosted behavior or native CI execution. An unconfigured local cloud skip gives no evidence of a hosted pass.

## Selection

```tests
backend ./internal/modules/storages/internal/providers -run Test.*ObjectStorage|TestKeyRedactor
suite scripts
```

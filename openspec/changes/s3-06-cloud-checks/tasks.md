# Tasks

## 1. Run isolated managed cycles

- [ ] 1.1 Add R2 and Supabase targets to the existing cycle. Share preflight and diagnostic checks across targets. Compare complete discovery of replaceable probes with interrupted discovery under the same UNVERIFIED result. Only the former may pass. Verify missing, partial and required settings, scoped cancellation, independent inventory, cleanup failure and redaction with local targets. Check for hidden versions and markers before teardown. Exercise an empty current listing hiding an owned version and require failure even after exact-version cleanup. Test individual probe and leftover deletion after success and failure on a gateway rejecting batches. Confirm the original Neon settings and scenario stay intact with `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -p=1 -parallel=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'`.

## 2. Schedule both checks

- [ ] 2.1 Add the weekly workflow and tests covering triggers, secret isolation, race detection, sanitized per-test durations on success and failure, independent results and release separation. Reuse Neon result tests to require the exact package and child pass. Reject missing, wrong-package, skipped and failed children with a passing parent. Document dedicated settings, cleanup and rotation in docs/testing.md. Verify locally with `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise run python:lint` and `mise run lint`.

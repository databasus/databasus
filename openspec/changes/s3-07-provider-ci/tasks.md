# Tasks

Start 07 only after 06 is archived and the five local Supabase settings give access to its dedicated bucket with native versioning status `DISABLED`.

## 1. Prove the same file lifecycle

- [ ] 1.1 Keep the exact inventory comparison. Omit a numbered part once and verify failure before provider deletion despite successful teardown. Move blank-region discovery to one overlapping MinIO target copy, keep the other explicit and drop only the standalone MinIO child. Before 2.1 verify both full cycles and Supabase together with `mise exec -- env TEST_IS_SUPABASE_S3_REQUIRED=true go -C backend test -v -count=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'`. Record the Supabase child result, connection test outcome and independent absence checks in tests.md. Missing Supabase settings, a skip, failure or inconclusive removal block activation. Unconfigured R2 may skip locally. Run `mise run backend:lint`.

## 2. Require every result in release CI

- [ ] 2.1 Require all five exact results in ci-release.yml. Supply dedicated R2 and Supabase secrets and required flags only in the storage test step. Extend neon_secret_test.py for secret scope, local defaults and result checks. Update docs/testing.md and verify the commented .env.example settings. Verify with `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise run python:lint` and `mise run lint` (includes workflow lint).

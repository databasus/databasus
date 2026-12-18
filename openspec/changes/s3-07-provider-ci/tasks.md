# Tasks

## 1. Prove the same file lifecycle

- [ ] 1.1 Extend the shared cycle with independent inventory before removal. Move blank-region discovery to one overlapping MinIO target copy, keep the other explicit and drop the standalone case. Before 2.1 verify both full cycles and Supabase together with `mise exec -- env TEST_IS_SUPABASE_S3_REQUIRED=true go -C backend test -v -count=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'`. Record the Supabase child result and cleanup verdict in tests.md. Missing Supabase settings, a skip, failure or inconclusive removal block activation. Unconfigured R2 may skip locally. Run `mise run backend:lint`.

## 2. Require every result in release CI

- [ ] 2.1 Extend the Neon and R2 workflow checks for five simultaneous results, secret scope and local defaults. Update ci-release.yml, .env.example and docs/testing.md. Verify with `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise run python:lint` and `mise run lint`.

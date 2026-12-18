# Tasks

## 1. Prove the same file lifecycle

- [ ] 1.1 Extend the shared cycle from 06 with independent inventory before removal. Keep the two-run MinIO scenario and remove the standalone success case. Verify tests.md with `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -p=1 -parallel=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'`. Run `mise run backend:lint`.
- [ ] 1.2 Before 2.1, run both dedicated cloud targets locally once with `mise exec -- env TEST_IS_R2_S3_REQUIRED=true TEST_IS_SUPABASE_S3_REQUIRED=true go -C backend test -v -count=1 -p=1 -parallel=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage'`. Record each exact child outcome and cleanup verdict in tests.md. Missing credentials, skips, failures or inconclusive removal leave this task open and block gate activation.

## 2. Require every result in release CI

- [ ] 2.1 Extend the Neon workflow checks for five simultaneous results, secret scope and local defaults. Update ci-release.yml, .env.example and docs/testing.md. Verify with `mise exec -- python3 -m unittest discover -s scripts/ci/tests -t scripts -p '*_test.py'`, `mise run python:lint` and `mise run lint`.

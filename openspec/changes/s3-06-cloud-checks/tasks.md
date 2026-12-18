# Tasks

## 1. Extend the shared cycle

- [ ] 1.1 Add Supabase using the settings and cleanup from 04. Check marker preservation on MinIO through successful and refused version deletion. Record the safe run prefix before writing. Preserve endpoint paths and verify individual teardown on a batch-rejecting gateway. Check diagnostic outcomes from 05 across targets, including incomplete discovery. Document setup, rotation and recovery in docs/testing.md. At setup and recovery require native Supabase confirmation of `DISABLED` for the dedicated bucket. Stop otherwise. Include the exact prefix of a confirmed stopped run, scoped multipart aborts, individual deletes and final listings. Comment the examples in .env.example. Run `mise exec -- go -C backend test -count=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`.

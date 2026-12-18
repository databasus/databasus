# Tasks

## 1. Extend the shared cycle

- [ ] 1.1 Add Supabase using the settings and cleanup from 04. Record the safe run prefix before writing. Preserve endpoint paths and verify individual teardown on a batch-rejecting gateway. Check diagnostic outcomes from 05 across targets, including incomplete discovery. Document settings, rotation and recovery in docs/testing.md. Include the exact prefix of a confirmed stopped run, scoped multipart aborts, individual deletes and final listings. Comment the examples in .env.example. Run `mise exec -- go -C backend test -count=1 -timeout 40m ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`.

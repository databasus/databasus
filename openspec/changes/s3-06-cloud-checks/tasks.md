# Tasks

## 1. Extend the shared cycle

- [ ] 1.1 Replace immediate probe cleanup with independent inspection of the entire run prefix after a successful test without requested retention. Stop before backup writes on leftovers or incomplete inspection. Cover visible objects, uploads, hidden versions and lone markers separately. Leave versioned MinIO fixtures for container disposal. Check upload cleanup after Garage interruption and MinIO delete refusal. Identify the target and operation in failures, including preflight and inventory. Verify sensitive details stay hidden. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage'`.

## 2. Add Supabase

- [ ] 2.1 Reuse the shared settings checks and individual cleanup. Validate the hosted endpoint before authentication and preserve its path in both clients. Record the prefix before writing. Verify interrupted recovery as described in tests.md. Document project-wide key access, rotation, native `DISABLED` checks at setup and recovery, and scoped cleanup in docs/testing.md. Comment the examples in .env.example. Run `go -C backend test -count=1 ./internal/modules/storages/internal/providers -run 'Test.*ObjectStorage|TestKeyRedactor'` and `mise run backend:lint`.

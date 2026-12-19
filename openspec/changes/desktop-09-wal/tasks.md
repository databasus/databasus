# Tasks

## 1. Start the private database after WAL loss

- [ ] 1.1 Extend the crash scenario in `desktop/postgres.test.js`. Verify ordinary replay without reset, then remove a required WAL segment from the stopped test cluster. Reproduce the startup failure with `pnpm --dir desktop test:postgres`.
- [ ] 1.2 Add the single-user open and one locked reset to Desktop startup. Recognize stale single-user PID files on reopen. Document the trigger, data loss risk and failure behavior in `docs/architecture.md`. Run the Desktop checks and interruption experiments in `tests.md` and `mise run desktop:lint`.

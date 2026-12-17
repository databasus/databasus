# Tasks

## 1. Initialize once

- [ ] 1.1 Adapt the installed-host journey to exercise a real empty cluster. Replace the prepared internal database in the child fixture with first-launch authorization. Adapt the shared Go reopen fixture for a valid installation. Check fresh setup, reopen without key rotation, interruption and preservation with unsafe or missing credentials and missing history as described in tests.md. Run `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'` and `pnpm --dir desktop test:backend`.
- [ ] 1.2 Connect the launcher’s one-time permission to Go initialization, migration checks and existing journal ordering. Reject broken key ownership and unfinished setup, including for console database commands. Define Desktop profile initialization in docs/glossary.md as first creation of the internal database, schema and master key. Explain the recovery procedure in desktop/README.md and docs/architecture.md. Run `mise run lint` and the installed-host journey.

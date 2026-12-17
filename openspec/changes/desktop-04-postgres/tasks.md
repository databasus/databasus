# Tasks

## 1. Manage the local cluster

- [ ] 1.1 Add `pnpm --dir desktop test:postgres` using the prepared PostgreSQL 17 tools and an isolated profile. Verify loopback access with the generated password, rejection of a wrong password, survival across relaunch and port replacement after clean shutdown and crash. Check published connection settings after each port change. Require refusal on conflicting process evidence even with a free port, or a missing cluster in an established profile.
- [ ] 1.2 Implement bounded initialization, reuse, normal crash replay and shutdown with one lock and current-attempt logs. Force directory and file privacy checks to fail before writing credentials. Require cleanup without a secret write or initdb launch. Verify cleanup on success, failed initialization and cancellation using the actual supplied password path. Exercise an unverified stop and require bounded failure without signaling a different process. Document uncertain shutdown in desktop/README.md. Run `pnpm --dir desktop test:postgres` and `pnpm --dir desktop lint`.

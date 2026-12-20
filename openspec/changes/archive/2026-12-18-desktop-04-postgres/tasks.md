# Tasks

## 1. Manage the local cluster

- [x] 1.1 Add `pnpm --dir desktop test:postgres` with the prepared PostgreSQL 17 tools. Cover authentication, reuse, port changes, crash replay and log append in one restart journey. Exercise missing data, conflicting ownership, uncertain shutdown and password cleanup as described in tests.md.
- [x] 1.2 Reuse the profile lock, access checks and settings publication. Give `initdb` a temporary password file in the profile. Bound initialization, startup and shutdown, verify ownership before reuse or stop and append to one `postgres.log`. Document uncertain shutdown in docs/architecture.md. Run `pnpm --dir desktop test:profile`, `pnpm --dir desktop test:postgres` and `mise run lint`.

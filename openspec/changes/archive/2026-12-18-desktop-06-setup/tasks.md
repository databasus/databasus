# Tasks

## 1. Start Desktop without a precreated database

- [x] 1.1 Remove database creation from the launcher fixture. Exercise first launch and retry with saved settings in the existing signup scenarios. Build the tools with `python3 scripts/desktop_tools.py` and confirm `pnpm --dir desktop test:backend` exposes the missing database.
- [x] 1.2 After successful recovery handling, create the missing database for managed Desktop servers through the internal PostgreSQL engine. Extend `checkDesktopConnection` to reject any readiness report on failure. Run `pnpm --dir desktop test:backend`, `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'` and `mise run lint`.

## Verification

After task 1.1, with the backend still at `87420daf`, I ran `python3 scripts/desktop_tools.py && pnpm --dir desktop test:backend` on Linux x64. Both signup scenarios failed before readiness. PostgreSQL reported `FATAL: database "databasus" does not exist (SQLSTATE 3D000)` for the fresh profile and the saved profile containing only `databasus_other`. The stalled connection test passed. The command exited with status 1.

After task 1.2, all checks passed on Linux x64.

- `pnpm --dir desktop test:backend` passed all three tests.
- `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'` passed, including the failed connection and restart checks.
- `mise run lint` exited successfully.
- `mise run test-change desktop-06-setup` ran 46 command tests, 3 application tests and 9 internal PostgreSQL tests with no failures.

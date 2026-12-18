# Tasks

## 1. Start Desktop without a precreated database

- [ ] 1.1 Remove database creation from the launcher fixture. Exercise first launch and retry with saved settings in the existing signup scenarios. Build the tools with `python3 scripts/desktop_tools.py` and confirm `pnpm --dir desktop test:backend` exposes the missing database.
- [ ] 1.2 After successful recovery handling, create the missing database for managed Desktop servers through the internal PostgreSQL engine. Extend `checkDesktopConnection` to reject any readiness report on failure. Document the startup order and limits of automatic creation in docs/architecture.md. Run `pnpm --dir desktop test:backend`, `go -C backend test ./cmd/databasus -run '^TestDesktopProfile$'` and `mise run lint`.

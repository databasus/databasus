# Tasks

## 1. Share the Electron launcher

- [x] 1.1 Separate `desktop/src/` and `desktop/tests/`. Update entry, imports, child paths and development resources. Copy the source tree in `build.js`. Extract `src/platform/linux.js` and prepare one locked profile per launch. Run `node --test desktop/tests/profile.test.js`.
- [x] 1.2 Implement `src/platform/windows.js` for private Unicode paths, inherited locks, PostgreSQL ownership and ordinary startup without forced WAL reset. Report contention through the startup dialog. Pin Koffi in Desktop, refresh the lock and replace the four scripts with automatic test discovery. Run `mise run desktop:build` and inspect all targets per `tests.md`.
- [x] 1.3 Replace the temporary test installation with the host package. Gate native setup by platform. Implement the shared and Windows scenarios in `tests.md` covering ACLs, Unicode paths, PostgreSQL ownership, inherited locks, platform-specific WAL recovery and relaunch. Run `pnpm --dir desktop test` on Linux x64 and an agent-accessible native Windows x64 runner. Record results separately in `tests.md` and require both suites to pass. Update `docs/architecture.md`, `docs/testing.md` and `docs/how-to-upgrade-deps.md`. Run `mise run lint`.

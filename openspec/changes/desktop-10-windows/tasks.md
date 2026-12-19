# Tasks

## 1. Share the Electron launcher

- [ ] 1.1 Separate `desktop/src/` and `desktop/tests/`. Update entry, imports, child paths and development resources. Copy the source tree in `build.js`. Extract `src/platform/linux.js` and prepare one locked profile per launch. Run `node --test desktop/tests/profile.test.js`.
- [ ] 1.2 Implement `src/platform/windows.js` for private Unicode paths, inherited locks, PostgreSQL ownership and exit reporting. Show the busy dialog on contention. Pin Koffi and Playwright in Desktop, refresh the lock and replace the four scripts with automatic test discovery. Run `mise run desktop:build` and inspect all targets per `tests.md`.
- [ ] 1.3 Use the host package for all integration tests. Remove the test installation and frontend import. Gate native setup by platform. Update `docs/architecture.md`, `docs/testing.md` and `docs/how-to-upgrade-deps.md`. Run `pnpm --dir desktop test` on Linux as described in `tests.md` and `mise run lint`.

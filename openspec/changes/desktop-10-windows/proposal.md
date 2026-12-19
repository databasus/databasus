# Proposal

## Why

The Windows x64 package already builds, but its launcher relies on Linux permissions, locks and process checks. Windows users need a private workspace under an ordinary account.

## What Changes

- Prepare the current user's private profile once. Share the Electron launcher across Linux and Windows, including PostgreSQL reuse, shutdown and automatic WAL recovery.
- Package the launcher source tree separately from tests. Use the same build for PostgreSQL, backend and window tests. Give Desktop its own Playwright dependency.
- **BREAKING** Replace the four Desktop test scripts with `pnpm --dir desktop test`. Integration tests now require a current package for the host.
- Apply after `desktop-09-wal`. The series baseline is `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Windows profile access and service isolation.

## Impact

Root `AGENTS.md` applies. Estimate 350 additions for Desktop including Linux extraction, source moves, packaging and dependencies, 130 for tests and 15 for guidance. Measure moves against step 09 and keep one change within 500 additions.

Size rationale: Reusing the package removes the test installation and separate Go build. Node discovers tests. The remaining platform checks protect secrets and prevent a second writer after launcher exit.

**Out of scope**
- Shared profiles across OS accounts, Go and CLI changes, helper processes, custom native modules, installers, services, elevation and Windows ARM.
- VM automation and CI workflow changes.

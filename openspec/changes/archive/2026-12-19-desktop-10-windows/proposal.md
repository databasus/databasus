# Proposal

## Why

The Windows x64 package already builds, but its launcher relies on Linux permissions, locks and process checks. Windows users need a private workspace under an ordinary account.

## What Changes

- Prepare the current user's private profile once. Share the Electron launcher across Linux and Windows, including PostgreSQL reuse and shutdown. On Windows, stop if PostgreSQL cannot recover normally. Only Linux attempts a forced WAL reset.
- Package the launcher source tree separately from tests. Use the same build for PostgreSQL, backend and window tests.
- **BREAKING** Replace the four Desktop test scripts with `pnpm --dir desktop test`. Integration tests now require a current package for the host.
- Apply after `desktop-09-wal`. The series baseline is `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `desktop-wal-recovery` — restrict automatic WAL reset to Linux.
- `runtime-configuration` — Windows profile access and service isolation.

## Impact

Change baseline: dca331a64cb5049c02a93e077be3b0a4e40fb0a2

Owned paths:
- desktop/backend-cluster.js
- desktop/backend-launcher.js
- desktop/backend.js
- desktop/backend.test.js
- desktop/build.js
- desktop/conflicting-pid.js
- desktop/listener.js
- desktop/main.cjs
- desktop/package.json
- desktop/password-observer.js
- desktop/pnpm-lock.yaml
- desktop/pnpm-workspace.yaml
- desktop/ports.js
- desktop/postgres-owner.js
- desktop/postgres-recovery.js
- desktop/postgres.js
- desktop/postgres.test.js
- desktop/preload.cjs
- desktop/profile.js
- desktop/profile.test.js
- desktop/recovery.js
- desktop/settings.js
- desktop/src/backend.js
- desktop/src/main.cjs
- desktop/src/platform.js
- desktop/src/platform/linux.js
- desktop/src/platform/windows.js
- desktop/src/ports.js
- desktop/src/postgres-owner.js
- desktop/src/postgres-recovery.js
- desktop/src/postgres.js
- desktop/src/preload.cjs
- desktop/src/profile.js
- desktop/src/recovery.js
- desktop/src/settings.js
- desktop/src/tools.js
- desktop/src/window.js
- desktop/tests/backend-cluster.js
- desktop/tests/backend-launcher.js
- desktop/tests/backend.test.js
- desktop/tests/conflicting-pid.js
- desktop/tests/listener.js
- desktop/tests/password-observer.js
- desktop/tests/postgres.test.js
- desktop/tests/profile.test.js
- desktop/tests/resets.js
- desktop/tests/window.test.js
- desktop/tests/windows.test.js
- desktop/window.js
- desktop/window.test.js
- docs/architecture.md
- docs/how-to-upgrade-deps.md
- docs/testing.md

Root `AGENTS.md` applies. Against step 09, Git counts 616 additions for Desktop and packaging, 253 for tests and 16 for guidance. It counts the extracted Linux checks and the rewritten profile and owner files as new files. The user approved exceeding 500 additions for this change and requested that it stay together.

Size rationale: Reusing the package removes the test installation and separate Go build. Node discovers tests. The remaining platform checks protect secrets and prevent a second writer after launcher exit.

**Out of scope**
- Shared profiles across OS accounts, Go and CLI changes, helper processes, custom native modules, installers, services, elevation and Windows ARM.
- VM automation and CI workflow changes.

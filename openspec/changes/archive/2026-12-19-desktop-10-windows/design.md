# Design

## Context

The launcher owns profile access and service startup (`docs/architecture.md:330-338`). Both `desktop/main.cjs:18-25` and `desktop/profile.js:63-83` prepare the profile and browser directory. The build lists every launcher file (`desktop/build.js:46-60`).

## Goals / Non-Goals

Keep one Electron launcher under root `AGENTS.md`. Leave Go, CLI overrides, the control pipe and Linux [automatic WAL recovery](../../specs/desktop-wal-recovery/spec.md) unchanged.

## Decisions

Move launcher files to `desktop/src/` and tests with fixtures to `desktop/tests/`. Copy `src/` intact under `resources/app/`. The same manifest selects `src/main.cjs` in development and packaged builds. This removes the file list and excludes tests.

Select `src/platform/linux.js` or `src/platform/windows.js` once. Share settings, ports, window behavior and lifecycle decisions. Only the Windows adapter calls Win32 via [Koffi](https://koffi.dev/), avoiding a helper process. [Pin](../../../docs/how-to-upgrade-deps.md#desktop-application) and package Koffi with its x64 binding only for Windows.

Validate `LOCALAPPDATA` before resolving paths. Reject remote drives and reparse points. Create private directories with owner-only ACLs and inspect existing permissions without rewriting them. Pass full Unicode paths for executables and profile data. PostgreSQL 17 [embeds the path to sql_features.txt in SQL](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/bin/initdb/initdb.c#L1963-L1967). On Windows this can put system code page bytes in UTF-8 SQL. For a non-ASCII installation, pass the short name of the bundled share directory to `initdb -L`. Initialization can fail if NTFS does not supply a usable alias.

Let `withProfile` own startup through shutdown. Pass the locked profile to PostgreSQL and the backend. Prepare browser storage once under lock and set [Electron paths before ready](https://www.electronjs.org/docs/latest/api/app#appsetpathname-path). Recheck safety before writing secrets or publishing settings. On contention, use the existing profile's Electron instance lock to focus the running window before reporting a busy profile.

Electron's window lock ends with the launcher. The backend inherits the profile lock on both platforms. On Windows, detach it so launcher death does not interrupt an accepted request. The control pipe still signals shutdown. Linux also passes the lock to the single-user probe and WAL reset.

Windows relies on ordinary PostgreSQL recovery during startup. If WAL is damaged, stop before launching the backend and show the database log path. The user may need to recover from backup.

Keep one ownership decision in `postgres-owner.js`. Adapters supply OS evidence. One account can run several servers, so check the profile's PID first (`desktop/postgres-owner.js:57-81`). Reuse or stop only a ready server matching the account, bundled executable, data directory and listener. Only a missing or stale PID needs a wider check for processes using that directory. Refuse recovery, startup and port changes on uncertain ownership. An independent PostgreSQL process can hold the data directory without inheriting the Desktop lock, as the [Windows experiment](tests.md#results) showed.

### Desktop tests

Resolve the host package once from `temp/desktop/<platform>-<arch>/`. Use its Electron executable, backend and PostgreSQL tools with disposable profiles. Remove the intermediate tool paths (`desktop/postgres.test.js:12-14`, `desktop/backend-cluster.js:5-7`) and temporary installation, symlink and Go build (`desktop/backend.test.js:16-25`). Rebuild after changing packaged inputs so tests exercise current binaries.

Replace `test:profile`, `test:postgres`, `test:backend` and `test:window` (`desktop/package.json:7-10`) with `test` running `node --test --test-concurrency=1`. Node discovers `*.test.js` files. Sequential runs avoid port races. Keep fixtures and opt-in scenarios outside discovery. [Skip](https://nodejs.org/docs/latest-v24.x/api/test.html#skipping-tests) unsupported targets before setup. Disable telemetry in test child environments on both platforms.

## Risks / Trade-offs

Windows PostgreSQL can [inherit controller pipes](../archive/2026-12-15-desktop-tool-bundles/tests.md#L103). Redirect output to the private log so startup can finish. Cross-building cannot prove native module loading, ACLs or handle lifetime. Check those properties on a native runner. The working directory check uses the x64 process parameter layout. If reading the process fails, refuse startup.

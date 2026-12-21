# Proposal

## Why

A developer checking the Linux x64 Desktop application must also assemble Linux arm64 and Windows x64. The build downloads three application runtimes and prepares three sets of database tools. An unavailable Windows application runtime download can therefore block a Linux test.

## What Changes

- Allow one optional target on the existing Ubuntu build command. For example, `mise run desktop:build linux-x64` prepares only the Linux x64 application and its tools. Leave other targets untouched. Reject unknown or extra targets before preparation.
- Keep the no-argument build of all three applications for developers and release CI. Each application still carries both Linux SQLite readers because the remote SSH machine determines which one runs.
- Check that required programs are present before replacing tool bundles. If packaging fails later, keep the completed tool bundles. Record the build target and source revision only with a completed application so a later test job can reject a mismatched build. Building a target does not establish that it runs on that platform.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-distribution` gains single-target builds and identifies the resulting application.

## Impact

Change baseline: e26432796b440268137cbc1e18aecf3998cfafd8

Owned paths:
- desktop/build.js
- mise.toml
- scripts/desktop_build.py
- scripts/desktop_tools.py
- scripts/desktop/tests/desktop_tools_test.py

Part 01 of 02 enables `02-run-desktop-tests` to prepare just the host application. It has no earlier change dependency. Assembly and verification require Ubuntu, the pinned tools, patchelf, checked-in client inputs and access to uncached dependencies and runtimes. Native execution belongs to part 02.

Estimate 135 handwritten lines for the mise task, tool preparation and packaging (130) and adapting the existing rollback test (5). Root `AGENTS.md` governs these paths. No module AGENTS.md applies to edits in this part. The build consumes the existing backend and frontend unchanged. No caller, API, schema or dependency pin changes are required.

Out of scope

- Running Desktop tests, changing CI jobs or publishing artifacts.
- Installers, dependency updates and new platforms.

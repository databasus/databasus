# Backend, frontend and browser checks on Linux and Windows

## Why

A Windows build alone cannot tell us whether Databasus can restore a backup or stop a running client. Some tests depend on Linux even when Desktop users perform the same operation on Windows. The frontend and browser test controllers also depend on Linux commands and signals.

## What Changes

- Developers run `go test`, `mise run test`, `mise run test-change <change>` and `mise run test-group <group>` on the machine they want to check. Each run covers the host's operating system and architecture.
- The mise commands share a Python runner for scheduling, reporting and cleanup. Remove `scripts/test.sh`. Keep eight everyday commands in the `mise run` menu. Call `test-change` and `test-group` by name.
- For local verification, the agent selects only tests the change could break in `tests.md`. On Ubuntu, `test-change` runs the applicable part of the plan. CI uses `test-group` to run every CI suite for that platform independently of the plan. `review-hooks` and the separate `lifecycle-interruption-checks` stay local. Developers can repeat a group or shard locally.
- Each CI job declares mandatory checks. Before setup, the runner verifies parent tests and explicit exclusions. After execution it requires a passing result for each mandatory check, including the full names of subtests. The first checks cover Neon storage and PostgreSQL restores on Neon.
- **BREAKING** Remove the internal `backend:test-group-packages` and `backend:test-group-tests` tasks. Use `mise run test-group other-1-of-3` to repeat a CI shard. These tasks no longer provide standalone package lists or Go filters. Use `go test` or a change plan for custom selections.
- Go selects nested tests. Each scenario checks applicability before requesting its server. Reports use actual test events without a separate subtest catalog.
- The runner and browser lifecycle checks share a Python process management library. Each suite owns its data and containers.
- Plans can select tests in `frontend/src/` and `frontend/tooling/` with the same `-t` filter. For example, `frontend tooling/runChild.test.ts` checks child process management without a browser. `suite browser-ui` runs browser scenarios separately.
- One file defines platform test groups and supported platforms. CI test groups distribute selected backend packages across jobs. Both local runs and CI first select groups for the current OS and architecture. Every test in a selected group runs by default. Each exclusion must identify an inapplicable scenario and explain why.
- Linux x64 and arm64 keep all existing checks, including the server distribution, and run Desktop scenarios. A full Windows x64 run covers all applicable Desktop backend tests. All three platforms run frontend, browser and lifecycle tests, including interruptions. New shared tests join automatically.
- On Windows developers use mise and local Docker for test services. Go, the backend and client tools run on Windows. Once configured, a package needs only `go test`.
- Vitest and browser controllers run natively on Windows. The browser stays in a pinned Linux container. End-to-end tests exercise the application image, including physical recovery inside Linux. Windows Desktop still lacks physical backups.
- Port shared scenarios including profile startup, logical restores and cancellation through the API. Reproduce Windows prototype issues on current code and repair confirmed defects in these scenarios.
- **BREAKING** Windows `pg_restore` 12 and 13 need space for the entire archive even for one requested core without filters. Insufficient space returns `409 insufficient_disk_space` before startup. Other clients retain streaming.
- Organize `scripts/` modules and tests by purpose. Go plans backend runs and Python executes them. Keep developer commands and CI checks and consolidate repetitive runner tests.
- Stage 5 included a one-time Windows x64 VM run. Verify affected scenarios separately during reorganization.
- Explain selection in `docs/testing.md`, generate a three-platform table from the shared rules and include Windows setup and rerun examples.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-development-workflow` replaces two internal selection commands with `mise run test-group` for named groups and shards. It defines consistent mise behavior and shared selection and exclusion rules for local runs and CI.
- `change-test-plans` allows explicit `tooling/` selections and describes how one plan runs across platforms and distinguishes exclusions from selector errors.
- `backup-streaming` specifies when incompatible Windows clients require temporary archive storage.
- `restores` extends the existing preflight disk check to these cases.

## Impact

This affects mise tasks and selection before service setup in existing CI jobs in `.github/workflows/ci-release.yml`. Losing a required check blocks release. Other changes cover execution and reporting in `scripts/`, test packages and dependencies in `backend/`, client setup, Vitest and browser runs in `frontend/` and `e2e/browser/`, and documentation. `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md` apply. `docs/glossary.md` distinguishes the terms. `docs/architecture.md` explains file selection by requested core count, including TimescaleDB. Include the Windows exception only after confirmation. Other developer commands, API request and response shapes, backup formats and database schema stay unchanged.

### Outside stage 04

- VM and SSH management by project commands, test EXE delivery, remote platform selection and arbitrary filters through `test-group`.
- Porting the entire Ubuntu environment to Windows, including the website, scripts and review hook tests. macOS support comes separately.
- The Desktop plan separately covers client bundles (06), Electron and installers, instance recovery after a database switch on Windows (09) and installed application checks (13).
- Stage 14 covers new runners and the CI matrix. Stage 15 covers publishing releases. This stage moves the existing Linux jobs to the shared command.

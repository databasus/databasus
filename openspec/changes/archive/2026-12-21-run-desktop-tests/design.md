# Design

## Context

The plan parser lists eight suites (`scripts/test_plan.py:24-33`). Full selection iterates the same list and explicit groups resolve against the platform inventory (`scripts/testing/test_selection.py:157-206`). CI saves and verifies that selection for a job, revision and host (`scripts/ci/ci_selection.py:36-98`). The Desktop row in `backend/internal/lib/testplatform/groups.json:33-37` covers backend targets only. CI builds Desktop in the scripts job (`.github/workflows/ci-release.yml:483-509`).

Root `AGENTS.md` governs runner and test changes. Keep platform applicability in the existing library under `backend/AGENTS.md`. The distribution and private profile boundaries in `docs/architecture.md:31,332-342` stay intact. The runner controls test inputs and processes. The application still owns access checks, port selection and service shutdown.

## Goals / Non-Goals

Use one selection and execution path for full runs, plans and CI replay. Keep the existing host-specific test cases and direct commands. The group exercises unpacked builds. It neither installs the application nor certifies the release matrix.

## Decisions

### Select one group and report two steps

Register a dedicated Desktop suite row for all three native platforms, separate from the Go startup targets so exclusions never alter backend coverage. Add only `desktop` to the plan grammar. Use the existing preflight and group lookup. A second selectable suite would let a plan silently omit scheduled recovery.

Keep the two commands in `desktop/package.json:6-8` as the sole case filters. Run them sequentially against one application as `desktop` and `desktop-offline`. Concurrent starts could compete for the same first available ports (`desktop/src/ports.js:18-38`). Continue after an ordinary failure, stop scheduling on interruption. Require a completed, non-skipped case from the Node test reporter in each step and the scheduled recovery case in the second. Ignore file-level successes. With the pinned Node version (`mise.toml:216`), a name filter matching no cases in `desktop/tests/profile.test.js` still reports one passing file. Check case results before printing a pass. Preserve names and timings, give OS skips explicit reasons and fail on missing results. A process exit code alone cannot establish that the intended test ran.

### Prepare once and keep unrelated suites independent

Route Desktop through the existing frontend installation in `scripts/run_tests.py:23-41,121-123`. The window tests import the frontend's Playwright installation (`desktop/tests/window.test.js:8`). Start selected frontend and browser checks independently of the Desktop work after that install. Install locked Desktop dependencies with scripts disabled for fresh builds and Windows tests. The Windows platform module loads Koffi (`desktop/src/platform.js:3-5`, `desktop/src/platform/windows.js:5`). A supplied Linux application provides its own executable (`desktop/tests/window.test.js:45-58`). The package commands use Node's test runner (`desktop/package.json:7-8`), so installing packaging and lint tools for Linux replay would add an unnecessary dependency. Disable pnpm’s implicit install for those two Linux replay commands. The public build task would install frontend dependencies a second time and overwrite developer outputs. Use part 01's shared steps with a private build root for the tools, UI output and packaged application. Pass the private output directory to the UI build. Keep the checkout's existing public builds intact.

Use `DATABASUS_DESKTOP_APP` for the absolute path to a supplied application. A CI job that built the target can pass its directory directly. Windows can use a Windows x64 build copied from a Linux host. Only local Linux builds fresh when the variable is absent. Rebuilding in CI could hide a missing candidate.

Read `build.json` and compare the target and revision with the host and checkout. Reuse part 01's file presence check for just the Electron executable, `resources/app/src/main.cjs` and the backend executable, with platform suffixes where applicable. Reject invalid inputs without fallback. Part 01 checks required tools as it builds and stages them. Repeating that inventory in the runner would duplicate work and still miss programs that exist but cannot run. The backend checks required clients at startup (`backend/cmd/databasus/main.go:128-134`, `backend/internal/app/client_tools.go:24-72`). Damage after assembly can surface during a test or go undetected for unused files.

Require an absolute input and resolve symlinks before validation and mounting. PostgreSQL ownership checks compare the executable path with the canonical path from /proc. Pass the validated path to both commands via the shared installation lookup in `desktop/tests/backend-cluster.js:15-16`. Keep its default for direct pnpm runs. The test scripts and some service checks use checkout sources while real windows launch the packaged runtime (`desktop/tests/window.test.js:45-58`). Revision matching catches accidental mixing of commits. Exact replay also requires matching local edits. Preflight can select the group before a candidate arrives. Check the candidate during execution, after validating the saved selection.

### Locate the Linux test server in each installation

The PostgreSQL scenario hardcodes the x64 executable for both process ownership and the conflicting copy (`desktop/tests/postgres.test.js:14-23,95`). On arm64 this can miss a running server and then fail to copy it. Derive the server path from `getTools` in `desktop/src/tools.js:6-9` for each resources root, including the temporary conflicting installation. Compare the live executable and cluster directory as before. Preserve the refusal, recovery and cleanup assertions. Another architecture switch in the test would duplicate the application's mapping.

### Keep the host security model

Use Bubblewrap on Linux to give each step private PID and IPC namespaces, its own /proc and private mounts for /tmp and /dev/shm. A killed PostgreSQL server cannot run its cleanup handlers, so shared memory must disappear with the step. A TimescaleDB HA container can run PostgreSQL with the developer's UID but deny access to its working directory. Desktop must reject an unverifiable owner. Limiting visibility to the test processes keeps this protection and lets agent tests run concurrently. Bind the checkout and application back at the same paths when they live under /tmp. Keep the network namespace so port conflicts remain real. After a simulated PostgreSQL crash, assert that the cluster has no users and wait for the former PID to disappear. Node's test context treats a returned false value as a completed wait.

On Linux use Xvfb with automatic display selection and the documented AppArmor profile where user namespaces are restricted (`docs/testing.md:544-545`). A missing prerequisite fails setup. Keep the window sandbox enabled. On Windows, run the tests natively in an ordinary interactive user session with the unpacked application on NTFS. Do not start Docker or a shared database for this suite.

The scheduled test currently passes an existing temporary directory to the cluster (`desktop/tests/window.test.js:386-390`). On Windows inherited permissions can cause the legitimate rejection exercised in `desktop/tests/windows.test.js:14-33`. Use `profileRoot(cluster.path)` from `desktop/tests/backend-cluster.js:17`, as the backend tests do. This lets the application create the protected child itself. Relaxing access checks would invalidate that coverage.

### Finish cleanup while the run is locked

Use `Execution.run`, its process tree and redacted log (`scripts/testing/test_execution.py:78-125`) for both steps. Forward Desktop directory removal errors to `Execution.fail` so the existing summary retains all failures. Escape characters that a redirected console cannot represent so the reader keeps draining Node output and the UTF-8 log keeps the original text. A separate supervisor or error collector would duplicate that lifecycle. Scope temporary directories and Windows local application data to the test children. Preserve distinct scenario homes, including the separate source cluster and application home. Keep the existing port allocator. A global process-name search or deletion by directory prefix could affect a live user.

Place the disposable build and Windows homes below a unique run directory on an executable filesystem. On Windows, prevent new job members during forced termination and check each recorded PID and start time. Job accounting can reach zero while descendants are exiting. Reuse the backend's bounded wait for Windows file locks because Electron can still hold its profile open. Stop owned processes before removing that directory. Explicitly time and report removal inside the machine lock, including after failed preparation or interruption. The outer temporary directory in `scripts/run_tests.py:286-307` otherwise exits after the summary and lock. Preserve both the original failure and cleanup failure. Leave supplied applications, dependency installations and the run log intact.

## Risks / Trade-offs

- A real window can pass while an interruption leaks its database. Interrupt a live run with a neighboring process and profile present and check both ownership boundaries.
- The current parser rejects a plan containing the new suite. Start part 02 with existing selectors and direct Desktop verification. Add `suite desktop` to this change's selection as soon as the parser and execution path support it, before final verification.
- Use one table in the isolated runner to compare the plan, local group and saved CI selection. They converge on `run_suites` (`scripts/run_tests.py:220-246`). Repeating the full application for each entry point adds no coverage of selection once the same commands and filters are verified. Record native execution separately.

## Migration Plan

Part 01 already supplies the single-target build commands. Update the test guide, generated platform table and Ubuntu prerequisites with the runner. Existing package commands stay callable. To roll back, remove Desktop from dependent plans before reverting the runner, then revert part 01 only if single-target builds are no longer needed.

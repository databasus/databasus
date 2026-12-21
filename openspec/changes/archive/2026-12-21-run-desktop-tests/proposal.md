# Proposal

## Why

Developers run the Desktop window and service tests directly after a build. A second command checks whether a scheduled encrypted backup can be restored while Desktop runs in the background. The shared test runner cannot select either command, so even a full local run misses both. A developer also cannot repeat the same Desktop selection that a CI job would use.

## What Changes

- Add one `desktop` group for Linux x64, Linux arm64 and Windows x64. A change plan selects it with `suite desktop`. The full local run includes it once. Developers and CI can invoke `mise run test-group desktop`.
- Report general checks and scheduled recovery separately. Run both against the same unpacked application. A failure in either fails the run and preserves the other result. Keep both direct package commands. Use the packaged PostgreSQL executable for each Linux architecture when checking process ownership and testing conflicting installations.
- Build the local Linux target when no application is supplied. Windows and CI require a matching unpacked application. A job that built it locally can pass the directory directly. Share frontend dependency installation with other selected checks. Replaying a supplied Linux application needs no Desktop dependency installation.
- Check the target, revision and launch files before running either step. The builder checks required tools during compilation, copying and staging. If a tool goes missing after assembly, startup or the test that uses it can fail later. A successful replay cannot certify every file in a transferred application.
- Give each run private data and clean up its own resources even on interruption. Let Desktop create the private Windows cluster directory for the scheduled test. The existing temporary parent can inherit permissions the application must reject.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-test-plans` accepts the Desktop selector and defines the two results.
- `local-development-workflow` covers native execution, candidate selection, isolation and reporting. Both changes are necessary so a valid plan executes the same tests as a group replay.

## Impact

Change baseline: d6db2f18a47140dc0d67cc7359faf1f62ae6cfe4

Owned paths:
- backend/AGENTS.md
- backend/internal/lib/testplatform/groups.json
- backend/internal/lib/testplatform/groups_test.go
- desktop/package.json
- desktop/tests/backend-cluster.js
- desktop/tests/window.test.js
- desktop/tests/profile.test.js
- desktop/tests/postgres.test.js
- desktop/tests/windows.test.js
- desktop/tests/reporter.js
- docs/how-to-setup-vm.md
- docs/testing.md
- mise.toml
- scripts/processes/windows.py
- scripts/processes/tests/native_runner_processes_test.py
- scripts/test_plan.py
- scripts/run_tests.py
- scripts/testing/desktop_runs.py
- scripts/testing/test_execution.py
- scripts/testing/tests/native_runner_selection_test.py
- scripts/testing/tests/runner_linux_test.py
- scripts/testing/tests/runner_project.py
- scripts/testing/tests/test_plan_test.py

Part 02 of 02 requires `01-build-desktop-target` for native Linux builds and identification of supplied builds. Verification needs pinned tools, Linux build prerequisites, Bubblewrap, Xvfb and xauth on Linux, and a matching unpacked build on NTFS in an ordinary interactive Windows session. **BREAKING** Full runs now require Desktop prerequisites. Windows users must supply an unpacked Windows build matching the checkout revision on every full run. Linux users need Bubblewrap, Xvfb, xauth and sandbox support, plus build tools unless they supply a build. Existing command syntax and direct tests remain available.

Revised estimate after native verification: 485 added lines for selection, execution and process cleanup (215), Desktop test setup and reporting (45), integration checks (200) and guidance (25). Root `AGENTS.md` and `backend/AGENTS.md` apply to the runner and platform rules. No frontend source changes or new application dependencies are needed.

Size rationale: The patch reuses build steps, process supervision and the two package commands. One fixture compares all three entry points. Client detection stays in the backend tests and the arm64 path check is a one-time experiment. The real pnpm run catches implicit installs, empty recovery results and output reader failures on redirected Windows consoles. Replacing it with a command recorder would miss all three. The remaining runner checks cover build identity, independent failures and cleanup under the lock. The Windows supervisor must wait for descendants to exit because a real interruption left Electron holding the profile open. Linux process isolation prevents an unrelated TimescaleDB container under the same UID from blocking cluster ownership checks.

Out of scope

- Adding hosted jobs, changing release gates or transferring build artifacts. The full native CI matrix belongs to stage 17.
- Installers, installed application scenarios, additional storage providers, OS integration and virtual machine provisioning.
- Changing application behavior, profile security, supported database versions or browser test coverage.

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

Part 02 of 02 requires `01-build-desktop-target` for native Linux builds and identification of supplied builds. Verification needs pinned tools, Linux build prerequisites, Xvfb and xauth on Linux, and a matching unpacked build on NTFS in an ordinary interactive Windows session. Full runs now need these Desktop prerequisites on their respective platforms. Existing command syntax and direct tests remain available.

Estimate 350 handwritten lines for selection, preparation and execution (135), Desktop test setup and reporting (55), integration checks (135) and guidance (25). Root `AGENTS.md` and `backend/AGENTS.md` apply to the runner and platform rules. No frontend source changes or new package dependencies are planned.

Size rationale: Reuse the build steps, process supervision, logs and window tests. Compare selections in the runner, rely on existing CI identity and error reporting tests, and check only launch files after transfer. Further cuts would leave a wrong build, an empty recovery run or leaked test data undetected.

Out of scope

- Adding hosted jobs, changing release gates or transferring build artifacts. The full native CI matrix belongs to stage 17.
- Installers, installed application scenarios, additional storage providers, OS integration and virtual machine provisioning.
- Changing application behavior, profile security, supported database versions or browser test coverage.

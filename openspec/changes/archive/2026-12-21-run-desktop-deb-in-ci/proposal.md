# Proposal

## Why

Release CI builds Desktop without installing it. A package can omit a dependency or lose access to backups during an upgrade and still pass that build.

## What Changes

Part 03 lets developers opt into the Debian 12 check on Linux x64. It verifies installation, upgrade, reinstall and recovery of the same encrypted backup on a clean machine. Release CI requires a successful native amd64 result before version selection or publication.

## Capabilities

### Modified Capabilities

- `local-development-workflow` provides the Linux x64 command.
- `change-test-plans` accepts its selector.
- `ci-pipeline` requires its result.

## Impact

Root AGENTS.md and backend/AGENTS.md apply. 235 additions. Use native Linux x64 with Docker and Xvfb. Parts 01 and 02 supply the installed journey. Release checks cover configured jobs. Removing a matrix entry can now go undetected. No package uploads or release trigger changes.

Change baseline: c2098c9749c4ae5d1bb3a93b755f59609d6d2373
Owned paths:
- .github/workflows/ci-release.yml
- backend/internal/lib/testplatform/groups.json
- backend/internal/lib/testplatform/groups_test.go
- docs/testing.md
- openspec/changes/03-run-desktop-deb-in-ci/.openspec.yaml
- openspec/changes/03-run-desktop-deb-in-ci/design.md
- openspec/changes/03-run-desktop-deb-in-ci/proposal.md
- openspec/changes/03-run-desktop-deb-in-ci/specs/change-test-plans/spec.md
- openspec/changes/03-run-desktop-deb-in-ci/specs/ci-pipeline/spec.md
- openspec/changes/03-run-desktop-deb-in-ci/specs/local-development-workflow/spec.md
- openspec/changes/03-run-desktop-deb-in-ci/tasks.md
- openspec/changes/03-run-desktop-deb-in-ci/tests.md
- openspec/changes/verify-desktop-deb/.openspec.yaml
- openspec/changes/verify-desktop-deb/design.md
- openspec/changes/verify-desktop-deb/proposal.md
- openspec/changes/verify-desktop-deb/specs/change-test-plans/spec.md
- openspec/changes/verify-desktop-deb/specs/ci-pipeline/spec.md
- openspec/changes/verify-desktop-deb/specs/local-development-workflow/spec.md
- openspec/changes/verify-desktop-deb/tasks.md
- openspec/changes/verify-desktop-deb/tests.md
- scripts/ci/tests/frontend_ci_test.py
- scripts/desktop_e2e_debian.py
- scripts/release/tests/native_release_test.py
- scripts/release/tests/release_gate_test.py
- scripts/run_tests.py
- scripts/test_plan.py
- scripts/testing/desktop_runs.py
- scripts/testing/test_selection.py
- scripts/testing/tests/native_runner_selection_test.py
- scripts/testing/tests/test_plan_test.py

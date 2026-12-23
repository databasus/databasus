# Proposal

## Why

The Ubuntu 24.04 GNOME KVM graphical-session verifier (`desktop-session-gnome` change) needs to be runnable as an opt-in suite through the shared test runner (`mise run test-group desktop-session-gnome`) and enforced as a release CI gate in `.github/workflows/ci-release.yml` so regressions in host AppArmor, sign-in autostart, or GNOME system tray behavior block release publication.

## What Changes

1. **Register `desktop-session-gnome` in the shared test platform registry and runner.**
   - Add an opt-in `linux/amd64` group for `desktop-session-gnome` in `backend/internal/lib/testplatform/groups.json` (outside `DEFAULT_SUITES` and `DISTRIBUTIONS`), update `backend/internal/lib/testplatform/groups_test.go`, and expose `desktop-session-gnome` in `scripts/test_plan.py`.
   - Route `desktop-session-gnome` through `run_interface` → `run_desktop_suites` in `scripts/run_tests.py` and `scripts/testing/desktop_runs.py`: consume `DATABASUS_DESKTOP_PACKAGES/deb-amd64` when set (failing in CI if unset), or build a single candidate `.deb` locally without baseline `0.0.1`; require `Verified gnome-session` in `execution.required_output` and clean up per-suite and root Docker labels.
   - Add selection, sentinel, missing-packages, and Docker cleanup regression tests in `scripts/testing/tests/test_plan_test.py` and `scripts/testing/tests/native_runner_selection_test.py`.
2. **Gate release CI on `test-desktop-session-gnome` and document usage.**
   - Add `test-desktop-session-gnome` (`needs: [build-desktop]`, `runs-on: namespace-profile-8vcpu-16ram-ubuntu-22-x64`, consuming `deb-amd64`) to `.github/workflows/ci-release.yml` and include it in `determine-version.needs`.
   - Update `scripts/release/tests/release_gate_test.py`, `scripts/ci/tests/frontend_ci_test.py`, and `docs/testing.md`.

Limitations and risks:
- Runs on `linux/amd64` only (`linux/arm64` runners lack `/dev/kvm`).
- Live Namespace CI verification requires pushing a temporary workflow branch after explicit user approval (tracked under `Workflow follow-up` in `tasks.md`).

Out of scope:
- Implementation of the KVM runner and guest GNOME verifier itself (owned by `desktop-session-gnome`).
- Adding `desktop-session-gnome` to default local `mise run test` suites.

## Capabilities

### New Capabilities

### Modified Capabilities
- `ci-pipeline`: require `test-desktop-session-gnome` on native `amd64` from the shared `build-desktop` `.deb` artifact before release version selection and publication.

## Impact

Change baseline: 8c85bafa0dff0c5d1d41b5e7b0d26640192a400f

Owned paths:
- backend/internal/lib/testplatform/groups.json
- backend/internal/lib/testplatform/groups_test.go
- scripts/test_plan.py
- scripts/run_tests.py
- scripts/testing/desktop_runs.py
- scripts/testing/tests/test_plan_test.py
- scripts/testing/tests/native_runner_selection_test.py
- scripts/release/tests/release_gate_test.py
- scripts/ci/tests/frontend_ci_test.py
- .github/workflows/ci-release.yml
- docs/testing.md

Answering module guides: root `AGENTS.md` and `backend/AGENTS.md` (for `backend/internal/lib/testplatform/`).

Estimated handwritten additions: ~156 lines across testplatform registry, shared runner dispatch, release CI workflow, tests, and documentation.

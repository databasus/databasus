# Tasks

## 1. Register the GNOME session suite

- [x] 1.1 Add the opt-in `linux/amd64` group for `desktop-session-gnome` in `backend/internal/lib/testplatform/groups.json`, update `backend/internal/lib/testplatform/groups_test.go`, expose `desktop-session-gnome` as an opt-in selector in `scripts/test_plan.py`, update selection tests in `scripts/testing/tests/test_plan_test.py` and `scripts/testing/tests/native_runner_selection_test.py`, refresh the generated platform table in `docs/testing.md`, and document `desktop-session-gnome` in `docs/testing.md`. Verify with `go -C backend test -count=1 ./internal/lib/testplatform`, `go -C backend run ./tools/testplatform -table check`, and `mise run test-group scripts`.

## 2. Wire shared runner dispatch, sentinel, and Docker cleanup

- [x] 2.1 Wire `desktop-session-gnome` dispatch, `Verified gnome-session` sentinel enforcement, candidate `.deb` consumption/building, and per-suite Docker cleanup into `scripts/run_tests.py` and `scripts/testing/desktop_runs.py`, with stubbed runner coverage in `scripts/testing/tests/native_runner_selection_test.py`. Verify with `mise run test-group scripts` and `mise run python:lint`.

## 3. Gate release CI on the GNOME session check

- [x] 3.1 Add `test-desktop-session-gnome` (`needs: [build-desktop]`, `runs-on: namespace-profile-8vcpu-16ram-ubuntu-22-x64`) to `.github/workflows/ci-release.yml`, add it to `determine-version.needs`, update `scripts/release/tests/release_gate_test.py` and `scripts/ci/tests/frontend_ci_test.py`, and document the CI job in `docs/testing.md`. Verify with `mise run lint-workflows`, `mise run test-group scripts`, `mise run python:lint`, and `mise run verify-deps`.

## Workflow follow-up

Deferred to a manual `ci-release.yml` run on `develop` (or a temporary `workflow_dispatch` branch if run beforehand): confirm `/dev/kvm`, Ubuntu 24.04 GNOME boot, AppArmor, autostart, and live tray checks pass on `namespace-profile-8vcpu-16ram-ubuntu-22-x64`.

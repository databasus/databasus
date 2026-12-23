# Design

## Context

Builds on `desktop-session-gnome` (`scripts/desktop_session_gnome.py` and `scripts/desktop/gnome_session_check.py`) to expose `desktop-session-gnome` through the shared test runner and enforce it in release CI.

## Goals / Non-Goals

**Goals:**
- Keep `desktop-session-gnome` opt-in on `linux/amd64` without adding it to `DEFAULT_SUITES` or the 21-row `test-desktop-linux` container matrix.
- Reuse `build-desktop`'s `deb-amd64` artifact in CI and gate `determine-version` on `test-desktop-session-gnome`.
- Require the explicit `Verified gnome-session` sentinel and clean up run-labeled Docker containers on failure or interruption.

**Non-Goals:**
- Changing the KVM runner or guest verification logic (owned by `desktop-session-gnome`).

## Decisions

### 1. Opt-in suite dispatched through `run_interface` → `run_desktop_suites`

Register `desktop-session-gnome` in `backend/internal/lib/testplatform/groups.json` with `"platforms": ["linux/amd64"]` and no `desktop-e2e-` prefix so `DISTRIBUTIONS` and `test-desktop-linux` remain untouched. Add it as an opt-in selector in `scripts/test_plan.py` and require `Verified gnome-session` in `scripts/run_tests.py`.

Dispatch via `run_interface` → `run_desktop_suites` in `scripts/testing/desktop_runs.py`:
- When `DATABASUS_DESKTOP_PACKAGES` is set, read `deb-amd64` without rebuilding Desktop.
- When unset locally, build a single candidate `.deb` via `scripts/desktop_session_gnome.py package` (without baseline `0.0.1`); in CI, fail immediately if `DATABASUS_DESKTOP_PACKAGES` is unset.
- Clean Docker containers for both per-suite `run_id` and root `execution.run_id`.

### 2. Release CI gate on Namespace `amd64`

Add `test-desktop-session-gnome` (`needs: [build-desktop]`, `runs-on: namespace-profile-8vcpu-16ram-ubuntu-22-x64`) in `.github/workflows/ci-release.yml` downloading `deb-amd64`, running `--prepare-job desktop-session-gnome` and `mise run test-group desktop-session-gnome`, and include it in `determine-version.needs`.

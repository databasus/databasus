# Proposal

## Why

`.github/workflows/ci-release.yml` grew incrementally as new test layers were added, leaving three structural problems that waste runner time and hurt readability:

1. **Duplicate full Docker builds.** `build-storage-image` and `build-image` both build the root `Dockerfile` from scratch on native `amd64` and `arm64`. `build-storage-image` (a leftover name from when only filesystem tests consumed it) exports the image for `test-e2e-browser`, `test-e2e-browser-lifecycle`, `test-filesystems` and `test-upgrade`, while `build-image` rebuilds the same commit separately just to run `scripts/check_image.sh` (including Trivy).
2. **`arm64` browser lifecycle tail on the critical path.** `test-e2e-browser-lifecycle` runs each group (`failures`, `interruption`, `isolation`) unsharded on its own runner per architecture (3 runners per architecture), executing each group's tests sequentially; on `arm64`, its timeout is 50 minutes even though `e2e/browser/lifecycle_suite.py` already supports `--shard INDEX/COUNT`.
3. **Scattered workflow layout.** Related lint, build, backend, Docker E2E, Desktop E2E and release jobs are interleaved across `.github/workflows/ci-release.yml`, making dependencies harder to follow than necessary.

## What Changes

This is change `02` of a two-part series (`01-unify-desktop-docker-e2e` -> `02-streamline-ci-workflow-and-critical-path`). It builds on change `01`, which already removed the synthetic `0.0.1` baseline rebuild from `build-desktop` and brought Docker image CLI checks into `scripts/check_image.sh`.

- **Consolidate Docker candidate builds.** **BREAKING** for job IDs `build-storage-image` and `build-image`: replace both with one native `build-docker-image` matrix (`amd64`, `arm64`) that builds the commit's image once and uploads the architecture artifact. Run `scripts/check_image.sh` (smoke, CLI check, client tools, Trivy) in a dedicated parallel consumer `e2e-docker-image` so `test-e2e-browser`, `test-e2e-browser-lifecycle`, `test-upgrade` and `test-filesystems` start immediately without waiting for Trivy.
- **Shard the `arm64` browser lifecycle tail.** Extend `scripts/run_tests.py`, `scripts/testing/test_selection.py` and `scripts/ci/ci_selection.py` to accept `lifecycle-<group>-<index>-of-<count>` (forwarding `--shard <index>/<count>` to `mise run e2e:lifecycle <group>`), and split `test-e2e-browser-lifecycle` on `arm64` into 2 shards per group (6 runners instead of 3, lowering the `arm64` timeout from 50 to 30 minutes). Keep fast non-critical-path suites such as `test-e2e-browser` unsharded.
- **Reorganize `.github/workflows/ci-release.yml` into clear layers without gratuitous renames.** Group jobs in reading order (lint/security -> builds -> unit/integration tests -> Docker E2E -> Desktop E2E -> release gate & publishing) with section comments, while keeping all other working job IDs (`test-backend`, `build-desktop`, `test-desktop-*`, `test-e2e-browser`, `test-e2e-browser-lifecycle`, `test-upgrade`, `test-filesystems`, `e2e-verification-agent-podman`, etc.) unchanged so branch-protection rules and timing history outside the merged Docker image jobs stay intact.

### Out of Scope

- Changing what Desktop or Docker E2E scenarios assert (owned by `01-unify-desktop-docker-e2e`).
- Splitting `build-desktop` or `build-desktop-release` by target: once `01` deletes `build_baseline`, a single 8-vCPU `build-desktop` job builds the frontend once and finishes well off the critical path, and `build-desktop-release` already finishes ahead of `push-image` and `push-verification-image`.
- Mass-renaming unrelated working job IDs across the workflow, or sharding fast suites (`test-e2e-browser`, `test-frontend`, `test-scripts`).
- Changing release triggers, version-bumping rules, security scan severity gates, or publishing targets.

## Capabilities

### New Capabilities

_(none)_

### Modified Capabilities

- `ci-pipeline`: Consolidate duplicate Docker image builds (`build-storage-image` and `build-image`) into one native `build-docker-image` feeding parallel `e2e-docker-image` and Docker E2E checks, and shard `arm64` browser lifecycle groups across two runners per group.

## Impact

- **Module guides answered to:** root `AGENTS.md` and `.agents/skills/ci-and-docker-security/SKILL.md` (edits GitHub Actions workflow, Python test runner/selection scripts, CI verification tests, and `docs/testing.md`).
- **Build and verification prerequisites:** `01-unify-desktop-docker-e2e` implemented first; `mise run doctor`, `mise run lint-workflows`, `mise run python:lint`, and `scripts/ci/tests` + `scripts/release/tests` + `scripts/testing/tests` passing locally.
- **Affected files:** `.github/workflows/ci-release.yml`, `scripts/run_tests.py`, `scripts/testing/test_selection.py`, `scripts/ci/ci_selection.py`, `scripts/release/tests/release_gate_test.py`, `scripts/release/tests/artifact_transfer_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/ci_events_test.py`, `scripts/ci/tests/build_inputs_test.py`, `scripts/testing/tests/test_group_test.py`, `scripts/testing/tests/native_runner_selection_test.py`, `docs/testing.md`.
- **Estimated handwritten additions:** ~160 lines (workflow consolidation and section ordering, lifecycle shard selection and preflight normalization in `scripts/run_tests.py` / `test_selection.py` / `ci_selection.py`, and updated workflow assertions).

Size rationale: Git counts 964 additions in the workflow, including jobs moved into the requested sections. We reused shared steps and removed duplicate shard tests. Leaving jobs in place would lose the requested grouping, and dropping the remaining runner tests would leave invalid shards and stale preflight plans unchecked.

Change baseline: 19984cb032463a69f64f7256b506ccca46001883
Owned paths:
- .github/workflows/ci-release.yml
- scripts/run_tests.py
- scripts/testing/test_selection.py
- scripts/ci/ci_selection.py
- scripts/release/tests/release_gate_test.py
- scripts/release/tests/artifact_transfer_test.py
- scripts/ci/tests/frontend_ci_test.py
- scripts/ci/tests/ci_events_test.py
- scripts/ci/tests/build_inputs_test.py
- scripts/testing/tests/test_group_test.py
- scripts/testing/tests/native_runner_selection_test.py
- docs/testing.md

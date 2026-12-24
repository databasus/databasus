# Design

## Context

See `proposal.md` for motivation and scope. Current state in `.github/workflows/ci-release.yml` and test runner scripts:

- `.github/workflows/ci-release.yml:1141-1221` (`build-storage-image`) builds `Dockerfile` on native `amd64` and `arm64`, exports `/tmp/databasus-storage-test-<arch>.tar.zst`, and uploads it for `test-e2e-browser` (`:859`), `test-e2e-browser-lifecycle` (`:949`), `test-filesystems` (`:1222`) and `test-upgrade` (`:1305`).
- `.github/workflows/ci-release.yml:1369-1415` (`build-image`) rebuilds the exact same `Dockerfile` on native `amd64` and `arm64` solely to run `scripts/check_image.sh`.
- `.github/workflows/ci-release.yml:537-600` (`build-desktop`) and `:1839-1884` (`build-desktop-release`) run on 8-vCPU runners. Once change `01` removes `build_baseline`, `build-desktop` compiles the frontend once and finishes well off the pipeline's critical path (`test-backend-windows` 55m, `test-backend` 45m, `test-e2e-browser-lifecycle` arm64 50m), and `build-desktop-release` finishes ahead of `push-image` and `push-verification-image`.
- `.github/workflows/ci-release.yml:949-1019` (`test-e2e-browser-lifecycle`) runs 3 unsharded groups (`failures`, `interruption`, `isolation`) per architecture with `timeout-minutes: 50` on `arm64`. `e2e/browser/lifecycle_suite.py:46-86` already supports `--shard INDEX/COUNT` via `--lifecycle-shard`, while `scripts/run_tests.py:206-207` only dispatches unsharded `lifecycle-failures`, `lifecycle-interruption` and `lifecycle-isolation`, and `scripts/ci/ci_selection.py:85` only strips shard suffixes for `browser-ui-`.
- Workflow structure and job IDs are verified locally by `scripts/release/tests/release_gate_test.py`, `scripts/release/tests/artifact_transfer_test.py`, `scripts/ci/tests/frontend_ci_test.py`, `scripts/ci/tests/ci_events_test.py` and `scripts/ci/tests/build_inputs_test.py`.

This design is constrained by root `AGENTS.md`, `.agents/skills/ci-and-docker-security/SKILL.md` (pinned SHA actions, top-level read-only permissions, no weakened security checks), `.agents/skills/code-shape/SKILL.md` and `docs/testing.md`. It assumes `01-unify-desktop-docker-e2e` is already applied.

## Goals / Non-Goals

**Goals:**
- Build each native Docker candidate image once per architecture and reuse it across smoke/CLI/Trivy checks and all Docker E2E suites.
- Cut the `arm64` browser lifecycle critical-path tail by sharding each `arm64` lifecycle group across two runners using the existing `--shard` mechanism and normalizing sharded lifecycle names in CI preflight validation.
- Group jobs cleanly by layer in `.github/workflows/ci-release.yml` without gratuitous renames of unrelated working jobs.

**Non-Goals:**
- Splitting `build-desktop` or `build-desktop-release` by target, or sharding fast suites (`test-e2e-browser`, `test-frontend`, `test-scripts`).
- Renaming working job IDs outside the merged Docker image build/check jobs.
- Modifying backend sharding weights or adding new test scenarios.

## Decisions

### 1. Single native `build-docker-image` feeding `e2e-docker-image` and all Docker E2E jobs in parallel

- **Decision:** Replace `build-storage-image` and `build-image` with:
  1. `build-docker-image` (`amd64` + `arm64` matrix): builds `Dockerfile` once per architecture, tags `databasus-candidate:${{ github.sha }}-${{ matrix.arch }}`, exports `databasus-candidate-${{ matrix.arch }}.tar.zst`, and uploads the artifact with the existing 3-attempt retry anchors.
  2. `e2e-docker-image` (`amd64` + `arm64` matrix, `needs: [build-docker-image]`): downloads the candidate archive, loads it, validates native architecture, and runs `scripts/check_image.sh` (health, UI, verification agent downloads, registered-admin CLI `--list-admins`/`--new-password`, bundled client tools, Trivy scan).
  All other Docker E2E jobs (`test-e2e-browser`, `test-e2e-browser-lifecycle`, `test-upgrade`, `test-filesystems`) also depend only on `build-docker-image` and start in parallel with `e2e-docker-image`.
- **Alternatives rejected:**
  - *Run `scripts/check_image.sh` inside `build-docker-image` before uploading the artifact:* Delays the start of all four downstream Docker E2E suites by the duration of container boot, CLI check and Trivy scan.
  - *Keep two separate builds (`build-image` and `build-storage-image`):* Wastes runner CPU and risks subtle build-arg drift between the Trivy-scanned image and the E2E-tested image.

### 2. Organize `.github/workflows/ci-release.yml` by layer without renaming unrelated working jobs

- **Decision:** Reorder jobs into clear commented sections in workflow reading order:
  1. Lint & static security (`lint-backend`, `lint-frontend`, `lint-python`, `lint-shell`, `lint-workflows`, `dockerfile-scan`, `code-scanning`, `dependency-review`)
  2. Builds (`build-docker-image`, `build-verification-image`, `build-desktop`)
  3. Unit / integration / script suites (`test-backend`, `test-backend-windows`, `test-frontend`, `test-frontend-browser-ui`, `test-verification-agent`, `test-scripts`)
  4. Docker E2E (`e2e-docker-image`, `test-e2e-browser`, `test-e2e-browser-lifecycle`, `test-upgrade`, `test-filesystems`, `e2e-verification-agent-podman`)
  5. Desktop E2E (`test-desktop-linux`, `test-desktop-session-gnome`, `test-desktop-windows`, `test-desktop-app-linux`, `test-desktop-app-windows`)
  6. Gate & release (`determine-version`, `build-desktop-release`, `push-image`, `merge-image-manifest`, `push-verification-image`, `merge-verification-image-manifest`, `release`, `publish-helm-chart`)
- **Alternatives rejected:**
  - *Mass-rename 12+ already-working job IDs:* Touches unrelated test suites and specs, resets CI timing history, and requires updating external GitHub branch-protection rules for every renamed job, with little gain over clear section grouping.
  - *Split `build-desktop` into separate Linux and Windows runners:* Once change `01` deletes `build_baseline`, a single 8-vCPU `build-desktop` job compiles the frontend once and completes well off the critical path; splitting it would triple `apt`/`mise`/frontend build work while `test-desktop-linux` still waits for both Linux architectures.

### 3. Support sharded lifecycle groups in `scripts/run_tests.py` and `scripts/ci/ci_selection.py`, and shard `arm64` lifecycle in CI

- **Decision:** Extend `scripts/testing/test_selection.py`, `scripts/ci/ci_selection.py` and `scripts/run_tests.py:206-207` (without changing `backend/internal/lib/testplatform/groups.json`, which already registers `lifecycle-failures`, `lifecycle-interruption` and `lifecycle-isolation`) so:
  - `test_selection.py` parses `lifecycle-<group>-<index>-of-<count>` (mirroring `browser-ui-<index>-of-3`), validating shard syntax and bounds and rejecting invalid shards before services start;
  - `ci_selection.py:85` normalizes `lifecycle-<group>-<index>-of-<count>` to `lifecycle-<group>` when validating the `--prepare-job` preflight file under `GITHUB_ACTIONS=true`;
  - `run_tests.py` enforces `DATABASUS_IMAGE` in CI for sharded lifecycle groups and dispatches `mise run e2e:lifecycle <group> --shard <index>/<count>`.
  In `.github/workflows/ci-release.yml`, keep `amd64` at 1 runner per group (3 legs) and split `arm64` into 2 shards per group (6 legs: `1-of-2` and `2-of-2` for `failures`, `interruption` and `isolation`), dropping the `arm64` timeout from 50 to 30 minutes.
- **Alternatives rejected:**
  - *Shard `test-e2e-browser` as well:* `test-e2e-browser` has a 20-minute ceiling and is not on the critical path; sharding it adds runner overhead (extra image download + compose boot per shard) without reducing total pipeline duration.
  - *Leave `arm64` lifecycle unsharded:* At 50 minutes timeout on `arm64`, it sits on the critical path alongside the slowest backend suites.

## Risks / Trade-offs

- **[GitHub branch protection rules referencing `build-image`]** -> Document the `build-image` -> `e2e-docker-image` replacement in the PR description so maintainers update that single required check if configured in branch protection.
- **[`e2e/browser/lifecycle_suite.py` crashed-run probes inside a shard]** -> Each CI shard runs on its own isolated runner VM with its own Docker daemon, so crashed-run probes on shard 1 cannot race with shard 2; every probe still executes in exactly one shard because `pytest_collection_modifyitems` (`e2e/browser/lifecycle_suite.py:75-85`) partitions deterministically by `position % count == index - 1`.
- **[Workflow inspection tests referencing `build-storage-image` and `build-image`]** -> Update all five affected test modules (`release_gate_test.py`, `artifact_transfer_test.py`, `frontend_ci_test.py`, `ci_events_test.py`, `build_inputs_test.py`) in the same commit and verify via `mise run test-change`.

## Migration Plan

1. Verify `01-unify-desktop-docker-e2e` is merged or applied first.
2. Apply the workflow, runner and test updates together so `mise run lint-workflows` and all script tests pass before commit.
3. After merging to `main`, update any GitHub branch protection check referencing `build-image` to `e2e-docker-image`.

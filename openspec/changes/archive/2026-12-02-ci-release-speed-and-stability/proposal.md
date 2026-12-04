# Proposal

## Why

A release from a merge into `main` takes about 38 minutes when every check passes the first time, and far longer when one does not. In the runs of CI and Release from November 7 to December 2, 26 of about 60 runs had at least one failed check, and each rerun adds 20 to 40 minutes. The Namespace Business plan runs at most 160 vCPUs at once, while a run asks for about 330 at its start. The longest arm64 backend shards therefore wait in the queue for 11 to 14 minutes and then finish last, so the run spends its second half nearly idle while it waits for them.

The time is lost in a few measurable places:

- The backend shards of one group differ from each other by two to four times on arm64. For example, the arm64 `physical` shards take 4.2, 17.2 and 12.0 minutes. Their weights are local timings, and many tests have none: 26 of the 45 tests of each `physical-api` shard have no recorded weight.
- Each of the six browser UI shards repeats the same self-checks of the browser test runner before its tests. They take about 4 of a shard's 10 minutes on arm64.
- On an overloaded runner, a CloudNativePG package keeps starting scenarios after the first one has already shown that k3s cannot start on that host. Each scenario then spends its own 10-minute startup limit and up to 10 more minutes on cleanup. On December 2 one shard needed 49 minutes to fail.
- A flaky test fails a whole release. The failures seen in this period are mostly on arm64.

## What Changes

- CI records the duration of every backend test and keeps it as a run artifact. The runner's CPU and memory pressure stays in the job logs, where every backend check already prints it before and after its tests.
- A repository command rewrites the shard weights from the recorded durations of one CI run, using arm64, the slower architecture. Every top-level test of a sharded group then receives a weight, and the weights stop being local timings.
- The longest checks are declared first in the workflow, in case runners take them first; the next runs show whether that helps.
- The self-checks of the browser UI runner run once per architecture, in the first UI shard, instead of in all three. A local run without shard selection still runs them.
- A CloudNativePG package run stops starting new disposable Kubernetes clusters after one k3s start exceeds its total startup limit, which on CI means an overloaded host. The remaining starts fail at once with that earlier failure named, and cleanup of the started clusters stays bounded.
- The time limit of each test check is derived from the check durations of recent runs rather than a flat 90 minutes for every backend shard.
- The flaky tests observed in this period are investigated one by one. A test that still fails is fixed at its cause. A test already fixed by a later commit is recorded as such with that commit.

Nothing here is **BREAKING**. Check names and shard counts stay as they are.

A follow-up change uses the first release run that keeps the new artifacts. It refreshes the weights, chooses each sharded group's shard count so that no arm64 shard runs its tests for more than about 12 minutes, and enlarges a runner only where the pressure and peak memory recorded in the job logs show its tests waiting for CPU or short of memory. This change cannot do that itself, because a change's tasks never depend on a CI run, and the data does not exist before one.

### Out of scope

- When CI runs: it still runs on a push to `main` and on a manual run, and pull requests gain no new checks.
- GitHub-hosted runners for checks that now run on Namespace.
- Removing, skipping or moving any test, suite or architecture out of the release run, including a smaller arm64 selection.
- Retrying failed tests or checks automatically.
- A Namespace plan change.
- The release tail after the tests: version selection, image publication, manifests, the release and the Helm chart.
- Sharing one production frontend build across the browser UI shards.
- The weight refresh itself, new shard counts and runner sizes, which belong to the follow-up change described above.

### Module rules

The change answers to the root `AGENTS.md`, `backend/AGENTS.md` for the test fixtures and the flaky backend tests and `frontend/AGENTS.md` for the browser test runner and the UI scenario fix.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ci-pipeline`: CI keeps backend test durations as artifacts; a repository command refreshes the shard weights from one CI run; the browser UI runner's self-checks run in one shard per architecture; a CloudNativePG check fails fast once its host cannot start k3s.

## Impact

- `.github/workflows/ci-release.yml`: job order, time limits and the artifacts of the backend checks.
- `scripts/go_test_report.py`, the header of `backend/test-shard-weights.txt` and a new task that rewrites the weights from a CI run.
- `frontend/tooling/runBrowser.ts` and the browser UI runner's self-checks.
- The k3s and CloudNativePG fixtures in `backend/internal/lib/testcontainers`.
- The flaky tests and the code under them, in `backend/internal/modules/backups/physicalapitests/walstreaming`, `backend/internal/engines/postgresql/physical`, `backend/internal/modules/backups/e2e/postgresqlphysical/cnpg`, `backend/internal/lib/shutdown`, `backend/internal/app/apptest`, `backend/internal/modules/notifiers/internal/providers/webhook`, `backend/internal/agent/e2e`, `e2e/browser` and `frontend/browser/scenarios/connectionSurfaces.spec.ts`.
- The repository script tests that pin the workflow: `scripts/test_group_test.py`, `scripts/backend_ci_execution_test.py`, `scripts/frontend_ci_test.py` and `scripts/workflow_jobs_test.py`.
- `docs/testing.md`, which says where the shard weights come from.

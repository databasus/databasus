# Design

## Context

See proposal.md for the measurements behind this change. The current mechanics it builds on:

- The backend matrix lists each shard per architecture by hand, `.github/workflows/ci-release.yml:611-737`. Every backend check has `timeout-minutes: 90`, `ci-release.yml:617`, and each `go test` call has `-timeout 40m`, `ci-release.yml:842-864`.
- `mise-tasks/backend/test-group-tests:40-46` assigns the top-level tests of a sharded group to the lightest shard by the weights in `backend/test-shard-weights.txt`. A test without a weight counts as one second. The file's header, `backend/test-shard-weights.txt:1-5`, says the weights are local timings.
- Each backend check already prints `/proc/pressure/{cpu,memory,io}` and cgroup counters, `memory.peak` included, before and after its tests, `ci-release.yml:827-836`. The output goes to the job log, which GitHub keeps with the run.
- `scripts/go_test_report.py` already turns a `go test -json` stream into the plain text that `go test` prints, and writes one line per finished test to a file. `mise-tasks/agent/e2e-podman:54` and `scripts/test.sh` use it. The backend CI checks do not.
- Every browser UI shard runs `verifyBrowserShardExecution.ts` and then `browserInside.ts`, `frontend/tooling/runBrowser.ts:177`. `browserInside.ts` builds the frontend, starts a preview and runs `verifyBrowserProbes()` before Playwright, `frontend/tooling/browserInside.ts:24-39`.
- A k3s start fails with `ErrK3sStartTimedOut` after its total limit, `backend/internal/lib/testcontainers/k3s.go:132-137`. The CloudNativePG pool starts a new k3s when its running ones are full, `backend/internal/lib/testcontainers/cnpg_pool.go:117`. Fixture tests start their own k3s, some in child processes, `backend/internal/modules/backups/e2e/postgresqlphysical/cnpg/fixture_child_test.go:106`. A cluster's cleanup deletes its namespace within `cnpgStartupLimit`, 10 minutes, `backend/internal/lib/testcontainers/cnpg_cluster.go:320-331`.

## Goals / Non-Goals

**Goals:**

- Collect what the follow-up change needs to rebalance the shards: per-test arm64 durations from every backend check, and a command that turns one run's durations into weights. The runner pressure it also needs is already in the job logs.
- Take the four minutes of repeated self-checks out of two of the three browser UI shards on each architecture.
- Fail a starved CloudNativePG shard in about one k3s startup limit instead of the whole package timeout.
- Leave no known flaky test from the November 7 to December 2 period without a fix or a recorded earlier fix.

**Non-Goals:**

- Separate shard assignments per architecture.
- A different sharding algorithm. The greedy lightest-shard assignment stays; only its inputs change.
- New shard counts and runner sizes. The follow-up change chooses them from the first run that keeps the new artifacts, with the rules recorded below so that it does not reopen them.
- Moving the browser UI build out of the shards.

## Decisions

### Durations come from `go test -json` through the existing report script

Every backend check runs `go test -json` piped through `scripts/go_test_report.py`, the way the Podman agent suite already does. The report script gains the elapsed seconds as a fourth column of its ran-tests file. The check uploads that file with `if: always()` as an artifact named `backend-durations-<arch>-<group>`, where `<group>` is the matrix `group` value with any shard suffix, such as `physical-1-of-3`.

The runner pressure readings stay where they are, in the job log. The follow-up change reads one run once, and `gh run view <run-id> --log` returns those readings without a second file in the artifact.

Alternatives:

- `go test -v` and parsing the `--- PASS` lines from the log. That multiplies the log size by the verbose output of every passing test, and parallel subtests interleave, which makes the parse fragile.
- A new tool such as `gotestsum`. It adds a dependency where a repository script already does the work.

### Weights are refreshed by a command from one CI run, on arm64 durations

A new task, `mise run backend:refresh-shard-weights <run-id>`, downloads the `backend-durations-arm64-*` artifacts of a finished run with `gh run download` and rewrites `backend/test-shard-weights.txt`. A top-level test's weight is the sum of its subtests' elapsed seconds when it has subtests, which keeps the existing rule for parallel subtests. Otherwise the weight is its own elapsed seconds. The task fails without writing when an arm64 shard of a sharded group has no artifact. A maintainer runs it and commits the result; CI never rewrites the file.

Alternatives:

- Separate weights per architecture. The two architectures would then place a test on different shards. A failure on one architecture would no longer point at the same shard on the other, and arm64 decides the run's length anyway.
- Rewriting weights automatically in CI. A release run would then push commits, and shard assignments would change from run to run.
- Keeping local timings. The local VM is amd64 with 24 CPUs. Its timings do not predict a 4-vCPU arm64 runner, which is the cause of the current two-to-four-times spread.

### Long checks are declared first

The `test-backend` job moves to the top of the jobs, its arm64 entries come before amd64 and its longest groups come first. GitHub does not document the order in which it offers queued jobs to runners, so this is a cheap attempt whose effect is measured in the next runs.

Alternative: a `needs` chain that holds short checks until the long ones start. It delays short checks by a whole queue wait and makes a failure in one check skip unrelated ones, which the spec forbids.

### The browser runner's self-checks run in the first shard

`runBrowser.ts` runs `verifyBrowserShardExecution.ts` and passes an instruction to run `verifyBrowserProbes()` only when there is no shard selection or the shard index is 1. The shard coverage check proves the runner's shard selection, so it does not depend on which shard runs it. Each architecture still runs it once, in its first shard.

Alternatives:

- A separate check for the self-checks. It costs a runner, a checkout and a Docker image build to save the same four minutes.
- Removing the self-checks from CI. The spec for screen tests requires harness verification that exercises real runner outcomes, and CI is where a changed runner would first meet them.
- Sharing one production build among the shards. The build takes about a minute of the ten, and passing it into the browser container would add an artifact transfer and a second way to start the suite.

### A k3s start that exceeds its limit marks the host for the rest of the package run

`StartK3s` cannot tell why its total limit expired. On CI an expired limit almost always means an overloaded host, which `ErrK3sStartTimedOut` already says, so the marker reacts to that error alone.

- `K3sSpec` and `CNPGPoolSpec` gain a `HostMarkerDirectory` field. When it is set, `StartK3s` first looks for a marker file there. If it finds one, it fails at once with `ErrK3sHostStarved`, formatted with the time and the error text recorded in the file. The original error value cannot cross into a child process, so the text is what travels.
- When a start in that directory fails with `ErrK3sStartTimedOut`, `StartK3s` writes the marker file with the time and the error text. Two concurrent failures write the same content, so the write needs no lock beyond an atomic rename.
- The library reads no environment variable, as `docs/architecture.md` requires for `internal/lib`. The cnpg package's `TestMain` creates the directory and puts its path into the package's own environment variable for child processes. The test package reads that variable, as `fixture_child_test.go` already does for its other child settings, and passes it through `K3sSpec` and `CNPGPoolSpec`.
- `K3s` exposes `GetCleanupLimit()`. It returns two minutes once the marker exists in its directory and `cnpgStartupLimit` otherwise. `CNPGCluster.delete` uses it instead of `cnpgStartupLimit`.
- `K3sSpec` gains `StartLimit`, zero meaning `k3sTotalStartLimit`. Only the test below sets it.

`TestCNPGFixtureHostStarvation` runs in a fixture child process with its own marker directory, so the package's shared marker stays unset for the other scenarios. The child starts one k3s normally, then starts a second with a one-second `StartLimit`, which times out and writes the marker. A third start in the child must fail at once with the recorded failure named. A grandchild started with the same directory must fail the same way, and the first k3s must report the two-minute cleanup limit.

Alternatives:

- A process-wide variable. The fixture child processes would not see it and would each spend their own startup limit.
- An environment variable read inside `internal/lib/testcontainers`. It would be a hidden global input to the library.
- A shorter `k3sTotalStartLimit`. On a healthy but busy arm64 runner a start can legitimately approach the current limit, and the shards would fail more often.
- Stopping the whole `go test` process. Running scenarios on healthy clusters would lose their results, and the report would show a crash instead of a named reason.

### Check time limits come from measured durations

Each test check's `timeout-minutes` becomes about twice its longest duration in the successful runs since November 20 plus its setup, rounded up to five minutes. Those durations are already available from the GitHub API, so this needs no new run. The backend `go test -timeout` stays below the check's limit, so a hang ends with Go's goroutine dump instead of a cancelled job. The comment at `ci-release.yml:259-261` gives the arm64 shard durations and the time a slow runner once needed for the runner's own checks. After the self-checks move to the first shard, the browser UI limit follows the same rule as the other checks, and that comment is updated with it.

Alternative: keep 90 minutes for every backend check. A hung shard then holds the release for up to 90 minutes before anyone can rerun it.

### Flaky tests are fixed at their cause, one at a time

Each test from the list in tasks.md is checked against the commits made after its last failure. A test already fixed is recorded in the task with the commit. A test that is not is reproduced locally under CPU limits, for example `docker run --cpus=4`, or with `-count` and `-race` until it fails, and fixed at the cause. A fix that the test plan cannot cover gets a regression test in the same package.

Alternative: automatic retries. The root `AGENTS.md` forbids hiding failures with retries.

### Rule for the follow-up: shard counts follow the measurements, and the matrix stays explicit

This change does not apply the rule. After the first refresh, each group's shard count is the smallest one whose greedy assignment predicts every arm64 shard within 12 minutes of tests. The prediction is the sum of the shard's weights divided by its package and scenario parallelism, checked against the measured shard durations of the same run. The workflow keeps one matrix entry per shard and architecture, because `scripts/workflow_jobs_test.py` and the release gate check name every required shard.

Alternatives:

- Many small shards. Each check spends one to four minutes on setup, and more shards raise the peak vCPU demand, which lengthens the queue.
- A generated matrix computed in a preparation job. Every backend check would then wait for that job, and the required-check lists could no longer be checked without a hosted run.

### Rule for the follow-up: runner sizes change only on recorded pressure and peak memory

The job logs carry `/proc/pressure/cpu`, `/proc/pressure/memory` and the cgroup's `memory.peak` at the end of the tests. A group moves to a larger runner only when, on arm64, its `some avg300` CPU pressure at the end is above 30% or its `memory.peak` is above 80% of the runner's memory. The 160 vCPU peak, recomputed from the new matrix, must stay at or below the current one. For `cnpg` the size also follows the main spec: it is chosen from measured duration and peak memory, within 16 vCPUs and 32 GB.

Alternative: enlarge every arm64 runner. If the tests wait on containers rather than CPU, that doubles the vCPU-minutes of a run and lengthens the queue under the 160 vCPU limit.

## Risks / Trade-offs

- [The order of jobs in the workflow does not change which job GitHub starts first] → The decision costs nothing to keep. The run timings after the change show whether the long arm64 shards still wait longest, and the follow-up rebalancing brings most of the gain on its own.
- [Weights from one CI run carry that run's noise] → The refresh fails without an artifact for every arm64 shard, and a maintainer can refresh again from another run. Weights only move tests between shards; they never drop one.
- [This change alone barely shortens the release run] → Its direct savings are the browser self-checks, which are off the critical path, and the fail-fast and time limits, which matter only when something goes wrong. The run gets shorter with the follow-up change, which this one makes possible.
- [The k3s marker fails a scenario that would have started after the load passed] → The marker holds only within one package run. A rerun of the failed shard gets a fresh runner.
- [`go test -json` hides output of passing tests that the plain log printed] → `go test` without `-v` already drops passing tests' output; the report script keeps the same rule.
- [The first shard of each architecture becomes about four minutes longer than the others] → UI shards are not on the run's critical path; the longest backend shard is.

## Migration Plan

1. This change adds the duration artifacts, the refresh task, the job order, the time limits, the browser runner change, the k3s marker and the flaky test fixes. None of them depends on a new run.
2. The first release with this change keeps a full set of artifacts.
3. The follow-up change refreshes the weights from that run and applies the two rules above to the shard counts and runner sizes.

Rollback is a revert of the commit; no state outside the repository changes.

## Open Questions

- The exact shard count of each group and the runner sizes. The follow-up change takes them from the first complete run's artifacts by the rules above.

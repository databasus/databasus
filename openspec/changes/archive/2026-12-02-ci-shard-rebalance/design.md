# Design

## Context

See proposal.md - Why.

- `mise-tasks/backend/test-group-tests` deals a group's top-level tests, heaviest first, to the least-loaded shard by the weights in `backend/test-shard-weights.txt`. A test without a weight counts as one second.
- `scripts/shard_weights.py:96` reads the arm64 shards from the current workflow and fails when one of them has no artifact in the run. The run's shards are those of the workflow as it stands now.
- The `test-backend` matrix lists every shard of both architectures by name, `.github/workflows/ci-release.yml:43-64` on arm64 and `:109-130` on amd64 for the two groups that change. `physical-api` and `patroni` both take the default branch, `-p=8 -parallel="$TEST_PARALLELISM"` with `TEST_PARALLELISM` of two (`:274`, `:322`). `physical-api` spans five packages and `patroni` one, so their nominal parallelism is ten and two scenarios.
- The archived design `openspec/changes/archive/2026-12-02-ci-release-speed-and-stability/design.md:100-113` records the two rules this change applies.

The trial run 46927890736 gave these arm64 test-step durations, in minutes per shard:

| Group | Shards now | Measured |
|---|---|---|
| `physical-api` | 3 | 18.0, 10.7, 15.7 |
| `physical` | 3 | 2.2, 22.1, 7.6 |
| `patroni` | 5 | 9.4, 10.8, 12.4, 8.4, 20.3 |
| `cnpg` | 5 | 8.6, 14.0, 10.2, 7.7, 12.1 |
| `other` | 3 | 12.9, 11.8, 9.1 |

The constraints come from the root `AGENTS.md`: the change keeps every test and both architectures, and it adds no backward-compatibility layer for the old shard names. `backend/AGENTS.md` adds nothing here, because no Go code changes.

## Goals / Non-Goals

**Goals:**

- Every arm64 shard of a sharded group is predicted to finish its tests within 12 minutes.
- The weights come from one CI run and can be refreshed again the same way.

**Non-Goals:**

- Measuring the result. The next run of the workflow shows it, and no task waits for that run.
- Changing how the shard task assigns tests or how weights are computed.

## Decisions

### Refresh the weights before the matrix changes

The refresh command takes the required shards from the workflow it reads, so it must run while the workflow still holds the shards of run 46927890736. After the matrix gains `physical-api-4-of-4`, the same command would fail on a shard that the run never had.

Alternative: change the matrix first and pass the old shard list to the command. That would add an option used once and leave a second source of shard names.

### Predict a shard's duration from its weights and its group's measured parallelism

This replaces the formula of the archived rule, which divided a shard's weights by its package and scenario parallelism. A weight is the sum of a test's subtest durations, so it counts the time of each parallel subtest. The nominal parallelism of the `go test` flags is only an upper bound: `physical-api` may run ten scenarios at once but averaged 4.39, because packages and scenarios finish unevenly. For each group, the prediction divides the summed weights of the trial run's arm64 shards by their measured test-step minutes. That gives the group's effective parallelism:

| Group | Effective parallelism |
|---|---|
| `physical-api` | 4.39 |
| `physical` | 2.41 |
| `patroni` | 1.75 |
| `cnpg` | 3.02 |
| `other` | 8.89 |

The longest greedy shard of a candidate count, divided by that factor, is its predicted duration. The smallest count whose prediction is at or below 12 minutes gives:

| Group | Count | Predicted longest arm64 shard |
|---|---|---|
| `physical-api` | 4 | 11.1 min (14.8 with 3) |
| `physical` | 3 | 10.9 min |
| `patroni` | 6 | 10.7 min (13.3 with 5) |
| `cnpg` | 5 | 11.1 min |
| `other` | 3 | 11.6 min |

These numbers fix the counts. The apply recomputes them from the refreshed weights only to confirm that each group still meets the rule.

Alternatives:

- Use the test-step duration of each shard directly. That measures the old assignment and cannot predict a new one.
- Divide by the nominal package and scenario parallelism, as the archived rule wrote it. For `physical-api` that is ten against a measured 4.39, which would predict 3 shards at about 6.5 minutes while the trial run's 3 shards took up to 18 minutes.

### Same counts on both architectures

amd64 finishes the same shards in roughly half the time, so it would meet the rule with fewer shards. The matrix still keeps one count per group, because the workflow tests and the main spec name one set of shards for both architectures. The two extra amd64 checks cost 8 vCPUs of demand at the start, and they are off the critical path.

Alternative: keep the old counts on amd64. That saves 8 vCPUs of demand and adds a special case to the matrix, its tests and the spec.

### Keep every runner size

On arm64, `physical-api-1-of-3`, `physical-api-2-of-3`, `physical-2-of-3`, `cnpg-2-of-5`, `other-1-of-3` and `other-3-of-3` ended with CPU pressure `some avg300` between 33% and 52%. No shard's `memory.peak` passed 75% of its runner's memory. The rule allows a larger runner only when the run's vCPU demand does not grow. This change applies that comparison to runner sizes against the new matrix: the 16 vCPUs the new shards add are the cost of the shard-count rule, which has no demand limit, and any larger runner would add more on top. The run already wants 370 vCPUs in its first two minutes against a 160 vCPU limit. At about 3,050 vCPU-minutes, it cannot end sooner than about 19 minutes. More vCPU-minutes would lengthen the queue that every other check waits in.

The `cnpg` runner stays at 8 vCPUs and 16 GB, within the main spec's limit of 16 vCPUs and 32 GB. Its shards peaked at 22% to 30% of memory and ended at 23% to 34% CPU pressure.

Alternative: move the six pressured arm64 shards to 8 vCPUs. That doubles their vCPU-minutes for a speedup the pressure readings cannot promise.

## Risks / Trade-offs

- [One run's durations carry that run's noise; one group's shards ranged from 4.2 to 6.5 in effective parallelism] → The 12-minute target leaves room under the 45-minute check limit. Refreshing from a later run takes one command.
- [A new shard of four vCPUs adds setup time and demand] → Four checks add 16 vCPUs at the start and about 20 vCPU-minutes. The longest shard drops from 22 to about 11 minutes.
- [The image pulls of the first arm64 runners, 3.4 to 4.9 minutes, stay on the critical path] → They are out of scope, and the next run shows how much they weigh after the rebalance.
- [Six `patroni` shards may leave one without a backup scenario, which the main spec forbids] → The cluster suite shard test in `scripts/test_group_test.py` checks that every shard gets one, and it runs with the new count.

## Migration Plan

1. Refresh the weights from run 46927890736 while the workflow still holds the old shards.
2. Rename and add the matrix entries, update the workflow tests and the documented example, and check the shard selections.

Rollback is a revert of the commit.

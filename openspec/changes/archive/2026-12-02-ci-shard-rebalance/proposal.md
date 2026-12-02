# Proposal

## Why

The trial run 46927890736, a manual run of the release workflow on a temporary branch that released nothing, took 28.5 minutes. One arm64 shard set that time. `physical-2-of-3` spent 22.1 minutes in its tests, while `physical-1-of-3` spent 2.2. The shard weights were measured locally and no longer match CI.

That run is the first to keep the per-test durations that the archived change `2026-12-02-ci-release-speed-and-stability` added. That change also recorded how its follow-up picks shard counts and runner sizes. This change applies those rules to the run.

## What Changes

- Refresh the backend shard weights from the arm64 durations of run 46927890736 with the existing refresh command.
- Give each sharded backend group the smallest shard count whose predicted longest arm64 shard runs its tests within 12 minutes:
  - `physical-api` grows from three shards to four;
  - `patroni` grows from five shards to six;
  - `physical`, `cnpg` and `other` keep three, five and three.
- Both architectures get the same counts.
- Keep every runner size. Six arm64 shards exceed 30% CPU pressure, but none comes near 80% memory. Any larger runner raises the vCPU demand of a run, which the recorded rule forbids. At about 3,050 vCPU-minutes, the 160 vCPU limit already holds a run to at least 19 minutes.
- Update the workflow tests and the shard example in `docs/testing.md` for the new shard names. The release gate waits for the whole backend matrix, so it needs no change of its own.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ci-pipeline`: the requirement for whole and sharded backend groups names four `physical-api` shards and six `patroni` shards. Its per-architecture check list and the Patroni spreading scenario change with it.

## Impact

- `.github/workflows/ci-release.yml`: the `test-backend` matrix gains `physical-api-4-of-4` and `patroni-6-of-6` on both architectures, and the existing entries of those groups are renamed to their new counts.
- `backend/test-shard-weights.txt`: rewritten by `mise run backend:refresh-shard-weights 46927890736`.
- The workflow tests under `scripts/` that name the shards of these groups.
- `docs/testing.md`: the shard repetition example names a `patroni` shard of six.
- A run demands 16 more vCPUs at its start, from four new 4-vCPU checks, and spends roughly 20 more vCPU-minutes on their setup.
- The change answers to the root `AGENTS.md` and `backend/AGENTS.md`. It changes no application code.

## Out of scope

- The 3.4 to 4.9 minutes that the first arm64 backend runners spend pulling test images.
- The CodeQL severity gate, which fails a manual run on a branch other than `main` because it finds no release analysis for the commit.
- When the workflow runs, GitHub-hosted runners and the Namespace plan.
- Runner sizes, scenario parallelism and the browser UI shards.
- Dropping a test, an architecture or a group, and retries.

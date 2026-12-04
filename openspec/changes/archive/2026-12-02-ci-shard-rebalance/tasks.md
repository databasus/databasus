# Tasks

## 1. Weights from the trial run

- [x] 1.1 Before changing the workflow, run `mise run backend:refresh-shard-weights 46927890736`, confirm that `backend/test-shard-weights.txt` keeps its header and has a weight for every top-level test of the sharded groups, and verify with `python3 -m unittest discover -s scripts -p 'test_group_test.py'` and `python3 -m unittest discover -s scripts -p 'shard_weights_test.py'`. Done: the header is unchanged, and every top-level test of the five sharded groups has a weight except `TestServerBinary` and `TestSleep`, which are Go sources inside string fixtures of `backend/tools/archlint/lint_config_test.go` that the shard task's source scan also finds; they run as no test and keep the default weight of one second. Both test files passed.

## 2. Shard counts

- [x] 2.1 Recompute each sharded group's predicted longest arm64 shard from the refreshed weights and the effective parallelism in design.md, confirm the counts it gives (`physical-api` 4, `physical` 3, `patroni` 6, `cnpg` 5, `other` 3) and record the predictions in this task's note; verify by summing the refreshed weights of the tests that `mise run backend:test-group-tests <group>-<shard>-of-<count>` selects for every shard of every group at its new count, so the prediction uses the same assignment CI will run. Predicted arm64 shards, in minutes: `physical-api` 11.2 for each of 4 (14.9 with 3); `physical` 10.5, 10.9, 10.6; `patroni` 10.7, 9.6, 10.2, 10.3, 10.5, 10.2 (up to 13.4 with 5); `cnpg` 10.2, 10.8, 10.3, 11.1, 10.3; `other` 11.8 for each of 3. The counts stand.
- [x] 2.2 In `.github/workflows/ci-release.yml`, rename the `physical-api` entries to `-of-4` and add `physical-api-4-of-4`, rename the `patroni` entries to `-of-6` and add `patroni-6-of-6`, on both architectures with the runners their groups use now, keeping arm64 first and the longest groups first; update the shard lists and the cluster suite shard count in `scripts/native_release_test.py`, `scripts/release_gate_test.py`, `scripts/backend_ci_execution_test.py` and `scripts/test_group_test.py`; verify with `python3 -m unittest discover -s scripts -p '*_test.py'` and `mise run lint` Done: 354 script tests and `mise run lint` passed. The cluster suite shard test now takes each suite's own shard count.
- [x] 2.3 Change the `patroni-2-of-5` example in `docs/testing.md` to a shard of six, search the repository for other mentions of the old `physical-api` and `patroni` shard names and verify that `git ls-files | grep -v '^openspec/changes/' | xargs grep -nE 'physical-api-[0-9]-of-3|patroni-[0-9]-of-5'` finds none Done: the search found none. It reads tracked files only, because `rg` over the working tree did not finish within two minutes.

## Workflow follow-up

- After the first release run with this change, compare its arm64 shard durations with the predictions recorded in task 2.1.

# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `backend/test-shard-weights.txt` | `suite scripts` | The shard task reads the weights, and the cluster suite tests require a weight for every Patroni and CloudNativePG test and a backup scenario in every shard. |
| The `test-backend` matrix in `.github/workflows/ci-release.yml` and the workflow tests under `scripts/` | `suite scripts` | The workflow tests pin every group and shard name, the job order and the shard counts of the cluster suites. |

## Not selected

- Backend Go tests: no Go code changes. The new weights and counts only move tests between CI shards, and every test still runs in exactly one shard, which `suite scripts` checks.
- `docs/testing.md`: documentation runs no test.
- The frontend, browser and end-to-end suites: nothing they run changes.

## Selection

```tests
suite scripts
```

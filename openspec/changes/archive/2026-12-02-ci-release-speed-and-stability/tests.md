# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `scripts/go_test_report.py`, the new weight refresh task and the workflow tests under `scripts/` | `suite scripts` | The report script feeds `scripts/test.sh` and the Podman agent task, and the workflow tests pin the backend commands, artifacts, job order and time limits that change. |
| `StartK3s`, the new host marker, `StartLimit` and the cluster cleanup limit in `backend/internal/lib/testcontainers`, and the marker wiring in the cnpg package's `TestMain`, fixture child and `startK3s` helper | The fixture tests of `./internal/modules/backups/e2e/postgresqlphysical/cnpg` and the new `TestCNPGFixtureHostStarvation` | They start k3s in the test binary and in child processes, clean up after killed and failed starts, label child resources and lease pooled k3s, all through the changed start, cleanup and child environment. |
| `frontend/tooling/runBrowser.ts` and `frontend/tooling/browserInside.ts`, the self-check selection | `suite browser-ui` | An unsharded local run must still run the self-checks and the whole UI suite. |

## Not selected

- `frontend/tooling/runBrowser.test.ts`: selectors reach only `src/` under the frontend, so task 4.1 runs it directly with `vitest`.
- `./internal/lib/testcontainers` tests: none of them starts k3s or a CloudNativePG cluster, so the changed start and cleanup do not run there.
- The other CloudNativePG scenarios, such as routing outages, access, slots, recovery and independent recovery: they reach k3s only through the pool, which the fixture tests cover, and a healthy host never sets the marker, so their cleanup limit stays the same. Task 6.7 changed no code and ran the routing outage tests directly.
- The flaky tests of group 6 outside the cnpg package: each was already fixed by an earlier commit, so no code under them changed; each task ran its verification command directly.
- The workflow YAML itself: it runs only in CI, and `suite scripts` holds the tests that pin it.
- `docs/testing.md`: documentation runs no test. `backend/test-shard-weights.txt` gains a rewritten header, which the shard task skips, and a weight for the new test, which `suite scripts` checks.
- `suite e2e-browser`, `suite e2e-unit`, `suite upgrade`, `suite lifecycle` and `suite lifecycle-interruption-checks`: no application code, image, lifecycle command or end-to-end suite code changes.

## Selection

```tests
suite scripts
suite browser-ui
backend ./internal/modules/backups/e2e/postgresqlphysical/cnpg -run '^(TestCNPGFixtureHostStarvation|TestCNPGFixtureLifecycle|TestCNPGFixturePool|TestCNPGFixtureChild|TestCNPGFixtureCleanup|TestCNPGFixtureStartupCleanup|TestCNPGFixtureKilledCleanup|TestCNPGFixtureRunLabels|TestCNPGFixturePrerequisites)$'
```

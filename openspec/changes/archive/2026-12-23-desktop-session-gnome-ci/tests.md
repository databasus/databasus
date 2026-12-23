# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `backend/internal/lib/testplatform/groups.json`, `groups_test.go` | `backend ./internal/lib/testplatform`, `suite scripts` | Adding the opt-in `desktop-session-gnome` suite affects platform group parsing, platform-table checks, and runner suite selection. |
| `scripts/test_plan.py`, `scripts/run_tests.py`, `scripts/testing/desktop_runs.py` | `suite scripts`, `suite desktop-session-gnome` | Suite parsing, opt-in exclusion from `mise run test`, `required_output` enforcement, and desktop suite dispatch can break existing runner and plan tests. |
| `.github/workflows/ci-release.yml`, `scripts/release/tests/release_gate_test.py`, `scripts/ci/tests/frontend_ci_test.py` | `suite scripts` | Adding `test-desktop-session-gnome` and gating `determine-version` must satisfy release-gate, frontend-CI gate, workflow-lint, and pin checks without altering existing Linux/Windows Desktop jobs. |
| `docs/testing.md` | `go -C backend run ./tools/testplatform -table check` (covered by `suite scripts`) | Platform table generation and documented commands must match `groups.json`. |

## Not selected

- Backend application packages outside `./internal/lib/testplatform`: no Go production code, API contract, database engine, or storage provider changes.
- `suite frontend`, `suite browser-ui`, `suite e2e-browser`, `suite e2e-unit`, `suite lifecycle`, `suite upgrade`, `suite desktop`, `suite desktop-e2e-*`: no frontend, server, Electron app, or container e2e harness changes.

## Selection

```tests
backend ./internal/lib/testplatform
suite scripts
suite desktop-session-gnome
```

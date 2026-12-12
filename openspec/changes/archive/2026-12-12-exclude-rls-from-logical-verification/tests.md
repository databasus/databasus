# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared PostgreSQL restore arguments | `internal/engines/postgresql/logical/pgrestore` and `logical.TestRestore` | Check explicit comment exclusion and flag order. Ordinary stream and file restores must keep their arguments, even when a user restore supplies a list. |
| Agent archive preparation and logical restore | `internal/agent/restore` | A single listing drives owner discovery and filtering. Check the derived list path and that the two restore options apply together only for filtered archives. |
| Agent runner and its internal restore contract | `internal/agent/runner` | The selection flag must stay local to each job. Cover concurrent jobs, TimescaleDB sequencing, the unfiltered verdict after a nonzero listing and setup failures during launch or staging. |
| Agent verification scenarios | `internal/agent/e2e/...` | Check rows directly, limit report estimates to a small fixture with statistics and confirm genuine data failures still surface. Check comment exclusion with RLS and comment preservation without it. Inspect the policies and row security flag on each affected table in the PUBLIC-policy and activation-only cases. Restore the same archive normally on PostgreSQL 17 to verify that policies and comments remain intact. |
| Logical verification limit in `docs/architecture.md` | Agent end-to-end scenarios above | The tests distinguish what verification omits from what the archive still restores for a user. The prose has no executable behavior. |

## Not selected

- The existing agent suite covers PostgreSQL 12 through 19. Run the new RLS verification regression on 12 and 19 as the supported endpoints and on 17 for the reported failure. Versions 13 through 16 and 18 use the same selection logic. Run the additional comment, activation and error cases on 17 because they exercise the same agent decisions across versions.
- Limit the new ordinary restore check to PostgreSQL 17. It proves the stored archive remains intact. Repeating that check on 12 and 19 would exercise unchanged user restore code.
- No additional engine or server module suites. The shared builder has no version branches. Its tests and the ordinary restore argument checks cover the new option and its default. Source access validation, physical restore policy and the server contract stay unchanged. The agent suite exercises the real backend.
- No browser, upgrade or image build suites. The change touches no interface, release image recipe, persisted schema or update protocol. The separate Podman run is outside this Docker plan. The agent continues using the same container execution API.

## Selection

```tests
backend ./internal/engines/postgresql/logical/pgrestore -run ^TestBuildArgs$
backend ./internal/engines/postgresql/logical -run ^TestRestore$
backend ./internal/agent/restore
backend ./internal/agent/runner
backend ./internal/agent/e2e/...
```

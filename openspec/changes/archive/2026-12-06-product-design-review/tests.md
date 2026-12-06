# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `.agent-hooks/review_gate.py` and the new `.agent-hooks/interface.py`: the `interface` gate, `is_interface_path`, the conditional interface role, the `interface` category, `get_checked_test_plan_selectors` running `list`, `MAX_PARALLEL_REVIEWERS`, the manual review quick gates | `suite review-hooks` | `review_gate_test.py` and the new `interface_gate_test.py` drive every gate, both full reviews and `mise run review` through stub reviewers and counts the reviewers each one starts |
| `.agent-hooks/interface-prompt.md`, `.agent-hooks/proposal-prompt.md`, `.agent-hooks/implementation-prompt.md`, `.agent-hooks/implementation-result.schema.json` | `suite review-hooks` | The prompt tests read the role sections, and a test requires each schema to allow exactly the categories of its full review |
| `.claude/settings.json` and `.codex/hooks.json` gain the `interface` Stop hook | `suite review-hooks` | A hook test fails when the gates or timeouts of a finished turn differ between the two configurations; the Codex hook tests read `.codex/hooks.json` |
| The `product-design` skill, the links in the `frontend-design` skill and `frontend/AGENTS.md`, the `design` rule in `openspec/config.yaml`, the glossary entry | `suite review-hooks` | `documentation_gate_test.py` decides which paths count as documentation, including repository skills; no other test reads these files |

## Not selected

- **`scripts/test_plan.py` and `suite scripts`.** The hook calls the existing `list` subcommand. Only the script's docstring changes, to name the review hooks as a caller of `list`, so no behavior its tests pin changes.
- **Frontend tests and `suite browser-ui`.** No frontend application file changes; `frontend/AGENTS.md` and the skills are read by agents only.
- **Backend packages, the website and the end-to-end suites.** The change touches none of their code or fixtures.

## Selection

```tests
suite review-hooks
```

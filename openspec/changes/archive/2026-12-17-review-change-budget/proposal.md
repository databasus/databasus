# Proposal

## Why

Splitting 10,000 unnecessary lines into twenty changes leaves all 10,000 to maintain.

## What Changes

- Follow `review-test-guidance` in the numbered review series. Find the smallest solution to the original request before planning any parts. Stop if existing behavior suffices.
- Estimate only the remaining work. Above 300 lines, simplify and measure again before justifying any remaining excess. Split by independently verifiable outcome and name each part’s prerequisites.
- Record the Git base and owned paths in the change. Check advance refactor consent in conversation. Exclude the user API contract from the budget as well as review input.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `agent-workflow` — Planning and measurement.
- `implementation-review` — Include necessary tests in totals while protecting their evidence.

## Impact

Both contracts govern the same limit. Estimate 135 implementation, 65 test and 30 guidance lines. Follow root `AGENTS.md`.

Change baseline: 53d03fd9db44430141e655c811edf62ebd122756

Owned paths:
- AI-review-simplification.md
- testing.md
- AGENTS.md
- docs/glossary.md
- openspec/config.yaml
- .agent-hooks/change_budget.py
- .agent-hooks/review_gate.py
- .agent-hooks/review_gate_test.py

**Out of scope** — New services, CLI changes and renaming existing proposals.

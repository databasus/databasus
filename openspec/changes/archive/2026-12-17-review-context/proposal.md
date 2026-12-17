# Proposal

## Why

A wording correction hid a pack request from review. A final change’s size can likewise hide what the whole series delivered.

## What Changes

- Preserve the original request and edits through clarifications. Respect later restrictions.
- Compare the finished series with its starting point in the final summary.
- Follow `review-artifacts` in the numbered review series.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `review-hook-launch` — Keep the initiating request visible to reviewers.
- `agent-workflow` — Account for the complete series against the agreed scope.

## Impact

Both contracts govern the same handoff. Reviewers need the request that defines the scope, and the user needs evidence for that scope. Estimate 55 hook lines, 95 test lines and 10 lines of guidance. Root `AGENTS.md` applies.

**Out of scope** — Changes to consent, per-change budgets, reviewer roles or clients. No transcript collection or new reporting service.

Change baseline: 2dd9c1ac74f1d29c495bc3ad54204d90b1471d78
Owned paths:
- AGENTS.md
- AI-review-simplification.md
- .agent-hooks/review_gate.py
- .agent-hooks/review_gate_test.py
- .agent-hooks/review_state.py
- .agent-hooks/common-prompt.md

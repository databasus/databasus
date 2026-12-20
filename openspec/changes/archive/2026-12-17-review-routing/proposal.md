# Proposal

## Why

An unrelated edit can restart review of a completed change. Concurrent quick and full reviews can ask for the same fix several times.

## What Changes

- Scope automatic and manual implementation reviews to each change. Consolidate assignments across both stages, enforce category boundaries and keep mandatory code shape.
- Keep repair details in the reply for repeat review. Report the final state to the user after acceptance.
- Follow `review-hook-tests` in the numbered review series.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `agent-workflow` — Interface and HTTP contract review for completed and unfinished work.
- `agent-instructions` — Ownership of instruction checks when a change reaches full review.
- `implementation-review` — Eligibility, scoped evidence and non-overlapping decisions.
- `proposal-review` — Single ownership of planning decisions under the same dispatcher.

## Impact

Change baseline: c1bf773a6ca0ee999146cde08a1298229d0b1cf7
Owned paths:
- .agent-hooks/added_comments.py
- .agent-hooks/architecture-prompt.md
- .agent-hooks/change_budget.py
- .agent-hooks/code-shape-prompt.md
- .agent-hooks/diff-prompt.md
- .agent-hooks/documentation-prompt.md
- .agent-hooks/implementation-prompt.md
- .agent-hooks/proposal-prompt.md
- .agent-hooks/quick-prompt.md
- .agent-hooks/review_gate.py
- .agent-hooks/review_gate_test.py
- .agent-hooks/review_profile_test.py
- .agent-hooks/review_state.py
- .agent-hooks/test-review-cases.md
- .agent-hooks/test-simplification-prompt.md
- docs/glossary.md
- mise.toml
- openspec/config.yaml
- openspec/changes/07-review-routing/specs/implementation-review/spec.md
- openspec/changes/07-review-routing/specs/agent-workflow/spec.md
- openspec/changes/07-review-routing/tests.md
- openspec/changes/07-review-routing/proposal.md
- openspec/changes/07-review-routing/tasks.md
- openspec/changes/07-review-routing/design.md

Size rationale: Removed the workspace fingerprint, per-delta dispatch, comment extractor and separate manual executor. Shared the test savings criteria and combined routing scenarios in the existing fixture. Further cuts would drop evidence for cross-request isolation, committed changes or recovery after invalid verdicts. Both entry points need the same selection and retry rules.

Both stages share job construction, validation and retries. The workflow and instruction rules must move with dispatch so the same edit never requires two owners. Estimate 185 launcher, 70 test and 40 prompt lines. Reuse the size check’s change scope. Follow root `AGENTS.md`.

**Out of scope** — New clients, extra reviewers, product changes and weakening the review of unfinished work.

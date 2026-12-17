# Proposal

## Why

Tests that match English instructions or hard-code reviewer totals fail on equivalent rewrites. Running every shared path for each client hides which behavior needs the second run.

## What Changes

- Remove wording checks and repeated matrices. Keep observable routing, refusal, isolation and failure checks in the existing hook suite.
- Follow `review-outcomes` in the numbered review series.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
None.

## Impact

Change baseline: 19b9e7fcf7a99e2b1bb977d5af138eadf8ee0ad1

Owned paths:
- .agent-hooks/codex_hooks_test.py
- .agent-hooks/codex_reviewer_test.py
- .agent-hooks/review_launch_test.py
- .agent-hooks/review_gate_test.py
- .agent-hooks/review_profile_test.py
- .agent-hooks/interface_gate_test.py
- .agent-hooks/documentation_gate_test.py

Hook tests and their private fixtures only. Follow root `AGENTS.md`.

Behavior-preserving refactor: yes

Aim for 2,000–2,500 lines across the hook tests and private helpers combined. Consolidate the existing entry-point tests without changing hook behavior or removing distinct safety checks.

**Out of scope** — Changing review behavior, reducing client protections or replacing the manual judgment exercises.

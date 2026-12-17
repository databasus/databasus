# Design

## Context

At .agent-hooks/review_gate_test.py:1618–1669 six tests launch the same shape check to match wording. Lines 3139–3194 prescribe worker totals and supply a simulated model judgment. Lines 3556–3592 expand shared cases across clients.

## Goals / Non-Goals

Shrink maintenance while retaining real command boundaries. Avoid a new test harness or a replacement set of prompt snapshots.

## Decisions

- Reuse HookRepository and the shared proposal, implementation and retry journeys. Verify the decision, attributed finding and changed paths. Keep one representative shared flow per outcome and client-specific end-to-end entry checks. Keep configuration parity and concurrency checks independent of literal worker totals.
- Consolidate path selection across documentation, interface and shape. Preserve relevant distinctions such as staged edits, earlier edits, deletion, generated files and browser fixtures. Keep separate cases for different authorization or failure consequences.
- Leave grammar permutations with scripts/testing/tests/test_plan_test.py. Keep invalid plan refusal before dispatch and evidence that review never executes selected commands. Use the existing manual exercises for model judgment. Deleting all hook tests would lose evidence of client isolation and safe failure.

## Risks / Trade-offs

A generic fixture can grow larger than what it replaces. Prefer deletion, measure remaining lines and keep client trust, restricted execution, recursion, profile isolation, private results, deadlines and partial failures exercised.

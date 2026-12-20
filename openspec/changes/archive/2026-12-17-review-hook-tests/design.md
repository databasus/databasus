# Design

## Context

The baseline suite repeated shared checks for both clients and launched six code shape reviews to check prompt wording.

## Goals / Non-Goals

Shrink maintenance while retaining real command boundaries. Avoid a new test harness or a replacement set of prompt snapshots.

## Decisions

- Reuse HookRepository and the shared proposal, implementation and retry journeys. Verify the decision, attributed finding and changed paths. Keep one representative shared flow per outcome and client-specific end-to-end entry checks. Keep configuration parity and concurrency checks independent of literal worker totals.
- Consolidate path selection across documentation, interface and shape. Preserve relevant distinctions such as staged edits, earlier edits, deletion, generated files and browser fixtures. Keep separate cases for different authorization or failure consequences.
- Leave grammar permutations with scripts/testing/tests/test_plan_test.py. Keep invalid plan refusal before dispatch and evidence that review never executes selected commands. Use the existing manual exercises for model judgment. Deleting all hook tests would lose evidence of client isolation and safe failure.

## Risks / Trade-offs

The suite no longer checks empty input, exact doctor output, minor-only proposal notifications or how a previous scope finding appears in a later summary separately. It checks representative blocking categories, malformed replies and launcher failures. A regression specific to an omitted category, client and error combination or summary instruction could escape. Both clients still exercise real entry points, with separate checks for trust, restricted execution, recursion, profile isolation and private results.

The full review retry test includes a reviewer outage. It no longer isolates the case where unchanged findings alone reach the repeat limit.

## Verification

Hook tests and private helpers total 2,225 lines, down from 5,079 at the change baseline and 4,987 in the audit. `mise run test-change 06-review-hook-tests` passed 49 tests. `python3 -m unittest discover -s scripts -p 'test_plan_test.py'` passed 28. `mise run python:lint` passed.

The automatic concurrency test checks the delta roles for two completed changes selecting `suite review-hooks`. Both must pass review without running the selected suite, which contains a deliberately failing test.

The remaining tests caught forced quick acceptance, a missing Git exclusion and reduced concurrency in proposal, implementation and manual reviews on disposable copies.

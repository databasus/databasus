# Proposal

## Why

A test can cover the right scenario and still fail when an equivalent implementation changes a query, internal format or call order. Full review also lacks a dedicated check for code and test infrastructure that became redundant during implementation.

## What Changes

- Give full proposal review a separate tests reviewer. Check how a caller could demonstrate each planned behavior and challenge unnecessary access to internals before it becomes a task.
- Extend the existing implementation tests reviewer to check both directions. A regression must break the test and a refactor preserving the contract should leave it passing. Trace setup and assertions through helpers.
- Add a separate simplification reviewer to full implementation review. Look across the change for substantial reductions in production code and tests that preserve behavior, coverage and agreed constraints.
- Block on supported `test_design` findings at both stages and on supported `simplify` findings after implementation. Keep preferences optional and changes in guarantees for the user to decide.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `proposal-review` gains independent test design review and blocking feedback on concrete problems in the proposed approach.
- `implementation-review` checks test design and simplification in automatic and manual full reviews.

## Impact

The root `AGENTS.md` governs the review hooks, their tests and the testing skill. No module-specific agent instructions govern these files. Each initial full review gains one read-only model call under the existing client and budget. Automatic and manual reviews start all eligible reviewers concurrently. Large changes can use more processes and model capacity at once. The hook result schemas gain category values. Existing values and client configuration remain valid.

Out of scope are new hook registrations, quick reviews of ordinary turns, changes to test selection syntax, automatic rewrites by reviewers, an audit of existing tests, and changes to application behavior or dependencies.

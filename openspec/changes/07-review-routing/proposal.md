# Proposal

## Why

An unrelated edit can restart review of a completed change. Concurrent quick and full reviews can ask for the same fix several times.

## What Changes

- Scope automatic and manual implementation reviews to each change. Consolidate assignments across both stages, enforce category boundaries and keep mandatory code shape.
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

Both stages share job construction, validation and retries. The workflow and instruction rules must move with dispatch so the same edit never requires two owners. Estimate 185 launcher, 70 test and 40 prompt lines. Reuse the size check’s change scope. Follow root `AGENTS.md`.

**Out of scope** — New clients, extra reviewers, product changes and weakening the review of unfinished work.

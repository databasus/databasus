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

Hook tests and their private fixtures only. Estimate 90 test lines with larger deletions. Follow root `AGENTS.md`.

**Out of scope** — Changing review behavior, reducing client protections or replacing the manual judgment exercises.

# Proposal

## Why

Current contracts specify worker counts and prompt contents. Equivalent review designs require editing several specs and their tests.

## What Changes

- Define review outcomes independently of worker counts. Keep coverage and simplification independent.
- Judge a proposed series against the original request and check deltas against each other.
- Credit existing tests that reproduce a bug. Classify unrelated old layout defects as advisory unless a rule requires repair on this edit.
- Follow `review-change-budget` in the numbered review series.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `proposal-review` — Planning outcomes and review responsibilities.
- `implementation-review` — Implementation outcomes, interface decisions and deadlines.

## Impact

Both phases need consistent review criteria before tests change. Category effects stay unchanged. Spec text only, zero counted lines. Follow root `AGENTS.md`.

**Out of scope** — Changing running hooks, model selection, deadlines or user authority.

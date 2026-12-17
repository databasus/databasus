# Proposal

## Why

Current contracts specify worker counts and prompt contents. Equivalent review designs require editing several specs and their tests.

## What Changes

- Define review outcomes independently of worker counts. Keep coverage and simplification independent.
- Consolidate repeated examples around distinct review decisions. Use the existing test plan rules in both phases.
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

Change baseline: f0a768c2138af8fd129709cab0563e3e63e5e174

Owned paths:
- openspec/changes/05-review-outcomes/proposal.md
- openspec/changes/05-review-outcomes/design.md
- openspec/changes/05-review-outcomes/tests.md
- openspec/changes/05-review-outcomes/specs/proposal-review/spec.md
- openspec/changes/05-review-outcomes/specs/implementation-review/spec.md
- openspec/changes/05-review-outcomes/tasks.md

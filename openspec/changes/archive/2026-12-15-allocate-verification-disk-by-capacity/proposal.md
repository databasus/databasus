# Proposal

## Why

In [#967](https://github.com/databasus/databasus/issues/967), a physical restore hit the same 5937 MiB limit after the operator raised the single-job agent's disk capacity from 10 to 24 GiB. Both physical and logical verification use an estimate as the stop threshold, so a modest underestimate can abort a restore while the agent has space to spare.

## What Changes

- Keep the existing size estimates for deciding which verifications fit and how many parallel jobs a logical restore can use.
- Give each admitted verification the larger of its estimate and an equal share of configured disk per concurrent verification, capped at the unreserved capacity. A single verification on a one-job agent can use all available capacity.
- Reserve exactly the budget the agent receives. Account for physical and logical verifications together, including overlapping claims by the same agent. Larger reservations may make another verification wait.
- Keep the whole remaining capacity for physical restores with incomplete size information. Preserve the one-job estimate for logical backups missing size or index data.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-verification` defines the shared disk allocation and reservation rules and applies them to logical restore plans.
- `physical-backup-verification` uses the physical restore estimate for admission and the shared rule for the assigned limit.

## Impact

The server's verification module changes under `backend/AGENTS.md` and the root `AGENTS.md`. Update the agent contract descriptions, regenerate bindings and clarify the glossary. Existing agents already enforce the assigned limit. The request and response shapes, database schema, flags and dependencies stay unchanged. Running assignments keep their original budgets.

### Out of scope

- Changing backup measurements, restore scripts, logical parallelism rules or the agent's disk monitor.
- Changing retries, failure classification, settings or the user interface.
- Probing host free space, reallocating running reservations or guaranteeing that every restore fits.
